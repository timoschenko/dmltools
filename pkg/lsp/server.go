// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package lsp

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"go.lsp.dev/jsonrpc2"
	"go.lsp.dev/protocol"
	"go.lsp.dev/uri"
)

// ServerState represents the lifecycle state of the LSP server.
type ServerState int

const (
	StateUninitialized ServerState = iota
	StateInitialized
	StateShutDown
)

var (
	ErrNotInitialized     = errors.New("server not initialized")
	ErrAlreadyInitialized = errors.New("server already initialized")
	ErrServerShuttingDown = errors.New("server is shutting down")

	errRequestFailed = jsonrpc2.NewError(
		jsonrpc2.Code(protocol.LSPErrorCodesRequestFailed),
		"request failed",
	)
)

const formattingRegistrationID = "dmlsp-formatting"

// Server implements the protocol.Server interface for DML.
type Server struct {
	protocol.UnimplementedServer

	mu                              sync.Mutex
	state                           ServerState
	logger                          *slog.Logger
	onExit                          func()
	exitCh                          chan struct{}
	exitOnce                        sync.Once
	fsCache                         *FsCache
	client                          protocol.Client
	debounceDur                     time.Duration
	diagMu                          sync.Mutex
	diagTimers                      map[string]*time.Timer
	workspaceRoot                   string
	version                         string
	config                          *Config
	clientSupportsConfig            bool
	clientSupportsDynamicFormatting bool
	clientSupportsPullDiagnostics   bool
	initializedReceived             bool
	formattingRegMu                 sync.Mutex
	formattingRegistered            bool
	hasInitialConfig                bool
	initConfigErr                   error
}

// Option configures a Server instance.
type Option func(*Server)

// WithLogger sets the structured logger for the server.
func WithLogger(logger *slog.Logger) Option {
	return func(s *Server) {
		if logger != nil {
			s.logger = logger
		}
	}
}

// WithOnExit sets a callback to be invoked when the client sends an exit notification.
func WithOnExit(onExit func()) Option {
	return func(s *Server) {
		s.onExit = onExit
	}
}

// WithFsCache sets the in-memory file overlay cache.
func WithFsCache(cache *FsCache) Option {
	return func(s *Server) {
		if cache != nil {
			s.fsCache = cache
		}
	}
}

// WithClient sets the LSP client dispatcher.
func WithClient(client protocol.Client) Option {
	return func(s *Server) {
		s.client = client
	}
}

// WithDiagnosticsDebounce sets the debounce duration for change diagnostics.
func WithDiagnosticsDebounce(d time.Duration) Option {
	return func(s *Server) {
		s.debounceDur = d
	}
}

// WithWorkspaceRoot sets the workspace root directory or URI.
func WithWorkspaceRoot(root string) Option {
	return func(s *Server) {
		s.workspaceRoot = root
	}
}

// WithVersion sets the server version reported during initialize.
func WithVersion(version string) Option {
	return func(s *Server) {
		if version != "" && version != "dev" {
			s.version = version
		}
	}
}

// WithConfig sets the initial LSP configuration for the server.
func WithConfig(cfg *Config) Option {
	return func(s *Server) {
		if cfg != nil {
			s.config = cfg
			s.hasInitialConfig = true
		}
	}
}

// NewServer creates a new DML LSP server instance.
func NewServer(opts ...Option) *Server {
	s := &Server{
		state:       StateUninitialized,
		logger:      slog.Default(),
		exitCh:      make(chan struct{}),
		fsCache:     NewFsCache(),
		debounceDur: 150 * time.Millisecond,
		diagTimers:  make(map[string]*time.Timer),
		version:     "0.1.0",
	}
	for _, opt := range opts {
		opt(s)
	}
	return s
}

// State returns the current lifecycle state of the server.
func (s *Server) State() ServerState {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.state
}

// FsCache returns the server's in-memory file overlay cache.
func (s *Server) FsCache() *FsCache {
	return s.fsCache
}

// Client returns the client dispatcher if set.
func (s *Server) Client() protocol.Client {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.client
}

// WorkspaceRoot returns the configured workspace root URI or path.
func (s *Server) WorkspaceRoot() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.workspaceRoot
}

// Config returns the active server configuration snapshot.
func (s *Server) Config() *Config {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.config
}

// SetConfig replaces the active server configuration. Passing nil resets to an
// empty configuration.
func (s *Server) SetConfig(cfg *Config) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.config = cfg
	s.hasInitialConfig = cfg != nil
}

// ExitCode returns 0 if the server cleanly received a shutdown request before exit,
// or 1 if exit was invoked without a prior shutdown.
func (s *Server) ExitCode() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.state == StateShutDown {
		return 0
	}
	return 1
}

// Initialize handles the "initialize" request from the client.
func (s *Server) Initialize(
	ctx context.Context,
	params *protocol.InitializeParams,
) (*protocol.InitializeResult, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.state != StateUninitialized {
		return nil, ErrAlreadyInitialized
	}

	clientName := params.ClientInfo.Name
	if clientName == "" {
		clientName = "unknown"
	}

	rootURI := ""
	if folders, ok := params.WorkspaceFolders.Get(); ok && len(folders) > 0 {
		rootURI = string(folders[0].URI)
	} else if uri := params.RootURI; uri != nil { //nolint:staticcheck
		rootURI = string(*uri)
	}

	if s.workspaceRoot == "" && rootURI != "" {
		s.workspaceRoot = rootURI
	}

	if params.Capabilities.Workspace != nil &&
		params.Capabilities.Workspace.Configuration != nil &&
		*params.Capabilities.Workspace.Configuration {
		s.clientSupportsConfig = true
	}

	if params.Capabilities.TextDocument != nil &&
		params.Capabilities.TextDocument.Formatting != nil &&
		params.Capabilities.TextDocument.Formatting.DynamicRegistration != nil &&
		*params.Capabilities.TextDocument.Formatting.DynamicRegistration {
		s.clientSupportsDynamicFormatting = true
	}

	if params.Capabilities.TextDocument != nil &&
		params.Capabilities.TextDocument.Diagnostic != nil {
		s.clientSupportsPullDiagnostics = true
	}

	if len(params.InitializationOptions) > 0 {
		cfg, present, err := ParseSettings(
			[]byte(params.InitializationOptions),
		)
		if err != nil {
			s.logger.Error(
				"invalid initializationOptions configuration",
				slog.Any("error", err),
			)
			s.initConfigErr = err
		} else if present {
			s.config = cfg
			s.hasInitialConfig = true
		}
	}

	s.logger.Info("LSP server initializing",
		slog.String("client", clientName),
		slog.String("rootURI", rootURI),
	)

	s.state = StateInitialized

	openClose := true
	changeKind := protocol.TextDocumentSyncKindIncremental
	syncOptions := &protocol.TextDocumentSyncOptions{
		OpenClose: &openClose,
		Change:    &changeKind,
		Save:      &protocol.SaveOptions{},
	}

	caps := protocol.ServerCapabilities{
		PositionEncoding:       protocol.PositionEncodingKindUTF16,
		TextDocumentSync:       syncOptions,
		DeclarationProvider:    protocol.Boolean(true),
		DefinitionProvider:     protocol.Boolean(true),
		TypeDefinitionProvider: protocol.Boolean(true),
		ImplementationProvider: protocol.Boolean(true),
		ReferencesProvider:     protocol.Boolean(true),
		DocumentSymbolProvider: protocol.Boolean(true),
		CompletionProvider: &protocol.CompletionOptions{
			TriggerCharacters: []string{".", ">", `"`, "/"},
		},
		SemanticTokensProvider: &protocol.SemanticTokensOptions{
			Legend: SemanticTokensLegend(),
			Full:   protocol.Boolean(true),
			Range:  protocol.Boolean(true),
		},
		DiagnosticProvider: &protocol.DiagnosticOptions{
			InterFileDependencies: false,
			WorkspaceDiagnostics:  false,
		},
	}
	if !s.clientSupportsDynamicFormatting {
		caps.DocumentFormattingProvider = protocol.Boolean(true)
	}

	return &protocol.InitializeResult{
		Capabilities: caps,
		ServerInfo: protocol.ServerInfo{
			Name:    "dmlsp",
			Version: protocol.NewOptional(s.version),
		},
	}, nil
}

// Initialized handles the "initialized" notification from the client.
func (s *Server) Initialized(
	ctx context.Context,
	params *protocol.InitializedParams,
) error {
	s.mu.Lock()
	if s.state != StateInitialized {
		s.logger.Warn(
			"received initialized notification while not in initialized state",
			slog.Int("state", int(s.state)),
		)
		s.mu.Unlock()
		return nil
	}

	s.initializedReceived = true
	initErr := s.initConfigErr
	s.initConfigErr = nil
	shouldPull := initErr == nil && s.clientSupportsConfig &&
		!s.hasInitialConfig
	s.logger.Info("LSP server successfully initialized")
	s.mu.Unlock()

	if initErr != nil {
		s.reportConfigError(ctx, initErr)
	}
	if shouldPull {
		s.pullConfiguration(ctx)
	} else {
		s.syncFormattingRegistration(ctx)
	}
	return nil
}

// DidChangeConfiguration handles the "workspace/didChangeConfiguration"
// notification from the client.
func (s *Server) DidChangeConfiguration(
	ctx context.Context,
	params *protocol.DidChangeConfigurationParams,
) error {
	s.mu.Lock()
	canPull := s.clientSupportsConfig
	s.mu.Unlock()

	var raw []byte
	if params != nil {
		raw = bytes.TrimSpace([]byte(params.Settings))
	}

	if len(raw) == 0 || bytes.Equal(raw, []byte("null")) {
		if canPull {
			s.pullConfiguration(ctx)
		}
		return nil
	}

	cfg, present, isEmptyObj, err := parseSettings(raw)
	if err != nil {
		s.logger.Error(
			"invalid workspace/didChangeConfiguration settings",
			slog.Any("error", err),
		)
		s.reportConfigError(ctx, err)
		return nil
	}
	if canPull && isEmptyObj {
		s.pullConfiguration(ctx)
		return nil
	}
	if !present {
		return nil
	}

	s.mu.Lock()
	s.config = cfg
	s.hasInitialConfig = true
	s.mu.Unlock()

	s.logger.Info("updated dmlsp configuration")
	s.syncFormattingRegistration(ctx)
	return nil
}

func (s *Server) getClient(ctx context.Context) protocol.Client {
	s.mu.Lock()
	client := s.client
	if client == nil {
		if c, ok := protocol.ClientFromContext(ctx); ok {
			s.client = c
			client = c
		}
	}
	s.mu.Unlock()
	return client
}

func (s *Server) pullConfiguration(ctx context.Context) {
	client := s.getClient(ctx)
	if client == nil {
		return
	}

	section := "dmlsp"
	items, err := client.Configuration(ctx, &protocol.ConfigurationParams{
		Items: []protocol.ConfigurationItem{{Section: &section}},
	})
	if err != nil {
		s.logger.Warn(
			"failed to pull workspace configuration",
			slog.Any("error", err),
		)
		return
	}
	if len(items) == 0 {
		return
	}

	cfg, err := ParseSection([]byte(items[0]))
	if err != nil {
		s.logger.Error(
			"invalid pulled workspace configuration",
			slog.Any("error", err),
		)
		s.reportConfigError(ctx, err)
		return
	}

	s.mu.Lock()
	s.config = cfg
	s.hasInitialConfig = true
	s.mu.Unlock()

	s.logger.Info("applied pulled dmlsp configuration")
	s.syncFormattingRegistration(ctx)
}

func (s *Server) syncFormattingRegistration(ctx context.Context) {
	s.formattingRegMu.Lock()
	defer s.formattingRegMu.Unlock()

	s.mu.Lock()
	initialized := s.initializedReceived
	supportsDyn := s.clientSupportsDynamicFormatting
	wantEnabled := s.config.Format().Enable
	s.mu.Unlock()

	if !initialized || !supportsDyn {
		return
	}

	client := s.getClient(ctx)
	if client == nil {
		return
	}

	if wantEnabled && !s.formattingRegistered {
		regOpts, marshalErr := json.Marshal(
			protocol.DocumentFormattingRegistrationOptions{},
		)
		if marshalErr != nil {
			s.logger.Warn(
				"failed to marshal formatting registration options",
				slog.Any("error", marshalErr),
			)
			return
		}
		err := client.RegisterCapability(ctx, &protocol.RegistrationParams{
			Registrations: []protocol.Registration{
				{
					ID:              formattingRegistrationID,
					Method:          protocol.MethodTextDocumentFormatting,
					RegisterOptions: protocol.LSPAny(regOpts),
				},
			},
		})
		if err != nil {
			s.logger.Warn(
				"failed to register textDocument/formatting capability",
				slog.Any("error", err),
			)
			return
		}
		s.formattingRegistered = true
	} else if !wantEnabled && s.formattingRegistered {
		err := client.UnregisterCapability(
			ctx,
			&protocol.UnregistrationParams{
				Unregisterations: []protocol.Unregistration{
					{
						ID:     formattingRegistrationID,
						Method: protocol.MethodTextDocumentFormatting,
					},
				},
			},
		)
		if err != nil {
			s.logger.Warn(
				"failed to unregister textDocument/formatting capability",
				slog.Any("error", err),
			)
			return
		}
		s.formattingRegistered = false
	}
}

func (s *Server) reportConfigError(ctx context.Context, err error) {
	client := s.getClient(ctx)
	if client == nil || err == nil {
		return
	}
	msgErr := client.ShowMessage(ctx, &protocol.ShowMessageParams{
		Type:    protocol.MessageTypeError,
		Message: fmt.Sprintf("dmlsp: invalid configuration: %v", err),
	})
	if msgErr != nil {
		s.logger.Warn(
			"failed to send configuration error message",
			slog.Any("error", msgErr),
		)
	}
}

// Shutdown handles the "shutdown" request from the client.
func (s *Server) Shutdown(ctx context.Context) error {
	s.mu.Lock()
	if s.state == StateShutDown {
		s.mu.Unlock()
		return ErrServerShuttingDown
	}
	if s.state != StateInitialized {
		s.mu.Unlock()
		return ErrNotInitialized
	}

	s.logger.Info("LSP server shutting down")
	s.state = StateShutDown
	s.mu.Unlock()

	s.cancelAllDiagnosticsTimers()
	return nil
}

// Exit handles the "exit" notification from the client.
func (s *Server) Exit(ctx context.Context) error {
	s.cancelAllDiagnosticsTimers()

	s.mu.Lock()
	defer s.mu.Unlock()

	s.logger.Info("LSP server exit requested")

	s.exitOnce.Do(func() {
		close(s.exitCh)
		if s.onExit != nil {
			s.onExit()
		}
	})

	return nil
}

func (s *Server) pullDiagnosticsEnabled() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.clientSupportsPullDiagnostics
}

func (s *Server) publishDiagnostics(
	ctx context.Context,
	uriStr string,
	version int32,
) {
	entry, ok := s.fsCache.Get(uriStr)
	if !ok || entry.Buffer == nil {
		return
	}
	targetHash := entry.Buffer.Hash()
	if entry.Version != 0 {
		version = entry.Version
	}

	diags, ok := s.fsCache.getOrComputeOverlayDiagnostics(uriStr, targetHash)
	if !ok {
		return
	}

	client := s.getClient(ctx)

	if client == nil {
		s.logger.Warn(
			"client is nil, skipping diagnostics",
			slog.String("uri", uriStr),
		)
		return
	}

	docURI, err := uri.Parse(uriStr)
	if err != nil {
		docURI = uri.URI(uriStr)
	}

	params := &protocol.PublishDiagnosticsParams{
		URI:         docURI,
		Version:     protocol.NewOptional(version),
		Diagnostics: diags,
	}

	if err := client.PublishDiagnostics(ctx, params); err != nil {
		s.logger.Warn("failed to publish diagnostics",
			slog.String("uri", uriStr),
			slog.Any("error", err),
		)
	}
}

func (s *Server) clearDiagnostics(ctx context.Context, uriStr string) {
	client := s.getClient(ctx)

	if client == nil {
		return
	}

	docURI, err := uri.Parse(uriStr)
	if err != nil {
		docURI = uri.URI(uriStr)
	}

	params := &protocol.PublishDiagnosticsParams{
		URI:         docURI,
		Diagnostics: []protocol.Diagnostic{},
	}

	if err := client.PublishDiagnostics(ctx, params); err != nil {
		s.logger.Warn("failed to clear diagnostics",
			slog.String("uri", uriStr),
			slog.Any("error", err),
		)
	}
}

func diagTimerKey(uriStr string) string {
	if canon, err := CanonicalPath(uriStr); err == nil {
		return canon
	}
	return uriStr
}

func (s *Server) cancelAllDiagnosticsTimers() {
	s.diagMu.Lock()
	defer s.diagMu.Unlock()

	for key, timer := range s.diagTimers {
		timer.Stop()
		delete(s.diagTimers, key)
	}
}

func (s *Server) cancelDiagnosticsTimer(uriStr string) {
	key := diagTimerKey(uriStr)
	s.diagMu.Lock()
	defer s.diagMu.Unlock()

	if timer, ok := s.diagTimers[key]; ok {
		timer.Stop()
		delete(s.diagTimers, key)
	}
}

func (s *Server) scheduleDiagnostics(
	ctx context.Context,
	uriStr string,
	version int32,
) {
	if s.debounceDur <= 0 {
		s.publishDiagnostics(ctx, uriStr, version)
		return
	}

	key := diagTimerKey(uriStr)
	s.diagMu.Lock()
	defer s.diagMu.Unlock()

	if timer, ok := s.diagTimers[key]; ok {
		timer.Stop()
	}

	var timer *time.Timer
	timer = time.AfterFunc(s.debounceDur, func() {
		s.diagMu.Lock()
		if cur, ok := s.diagTimers[key]; ok && cur == timer {
			delete(s.diagTimers, key)
		}
		s.diagMu.Unlock()

		s.publishDiagnostics(context.Background(), uriStr, version)
	})
	s.diagTimers[key] = timer
}

type locationResolver func(
	ctx context.Context,
	fsCache *FsCache,
	uriStr string,
	workspaceRoot string,
	cfg *Config,
	pos protocol.Position,
) (protocol.LocationSlice, error)

func (s *Server) resolveLocations(
	ctx context.Context,
	method string,
	uriStr string,
	pos protocol.Position,
	fn locationResolver,
) (protocol.LocationSlice, error) {
	s.logger.Debug(method,
		slog.String("uri", uriStr),
		slog.Int("line", int(pos.Line)),
		slog.Int("character", int(pos.Character)),
	)

	s.mu.Lock()
	wsRoot := s.workspaceRoot
	cfg := s.config
	s.mu.Unlock()

	locs, err := fn(ctx, s.fsCache, uriStr, wsRoot, cfg, pos)
	if err != nil {
		s.logger.Error("navigation request failed",
			slog.String("method", method),
			slog.String("uri", uriStr),
			slog.Any("error", err),
		)
		return nil, err
	}

	if len(locs) == 0 {
		return nil, nil
	}

	return locs, nil
}

// Declaration handles the "textDocument/declaration" request from the client.
func (s *Server) Declaration(
	ctx context.Context,
	params *protocol.DeclarationParams,
) (protocol.DeclarationResult, error) {
	locs, err := s.resolveLocations(
		ctx,
		"textDocument/declaration",
		string(params.TextDocument.URI),
		params.Position,
		resolveDeclaration,
	)
	if err != nil || len(locs) == 0 {
		return nil, err
	}
	return locs, nil
}

// Definition handles the "textDocument/definition" request from the client.
func (s *Server) Definition(
	ctx context.Context,
	params *protocol.DefinitionParams,
) (protocol.DefinitionResult, error) {
	locs, err := s.resolveLocations(
		ctx,
		"textDocument/definition",
		string(params.TextDocument.URI),
		params.Position,
		resolveDefinition,
	)
	if err != nil || len(locs) == 0 {
		return nil, err
	}
	return locs, nil
}

// TypeDefinition handles the "textDocument/typeDefinition" request from the
// client.
func (s *Server) TypeDefinition(
	ctx context.Context,
	params *protocol.TypeDefinitionParams,
) (protocol.DefinitionResult, error) {
	locs, err := s.resolveLocations(
		ctx,
		"textDocument/typeDefinition",
		string(params.TextDocument.URI),
		params.Position,
		resolveTypeDefinition,
	)
	if err != nil || len(locs) == 0 {
		return nil, err
	}
	return locs, nil
}

// Implementation handles the "textDocument/implementation" request from the
// client.
func (s *Server) Implementation(
	ctx context.Context,
	params *protocol.ImplementationParams,
) (protocol.DefinitionResult, error) {
	locs, err := s.resolveLocations(
		ctx,
		"textDocument/implementation",
		string(params.TextDocument.URI),
		params.Position,
		resolveImplementation,
	)
	if err != nil || len(locs) == 0 {
		return nil, err
	}
	return locs, nil
}

// References handles the "textDocument/references" request from the client.
func (s *Server) References(
	ctx context.Context,
	params *protocol.ReferenceParams,
) ([]protocol.Location, error) {
	locs, err := s.resolveLocations(
		ctx,
		"textDocument/references",
		string(params.TextDocument.URI),
		params.Position,
		func(
			ctx context.Context,
			fsCache *FsCache,
			uriStr string,
			workspaceRoot string,
			cfg *Config,
			pos protocol.Position,
		) (protocol.LocationSlice, error) {
			return findReferences(
				ctx,
				fsCache,
				uriStr,
				workspaceRoot,
				cfg,
				pos,
				params.Context.IncludeDeclaration,
			)
		},
	)
	if err != nil || len(locs) == 0 {
		return nil, err
	}
	return locs, nil
}

// DocumentSymbol handles the "textDocument/documentSymbol" request from the client.
func (s *Server) DocumentSymbol(
	ctx context.Context,
	params *protocol.DocumentSymbolParams,
) (protocol.DocumentSymbolResult, error) {
	uriStr := string(params.TextDocument.URI)
	s.logger.Debug("textDocument/documentSymbol",
		slog.String("uri", uriStr),
	)

	res, err := ComputeDocumentSymbols(ctx, s.fsCache, uriStr)
	if err != nil {
		s.logger.Error("failed to compute document symbols",
			slog.String("uri", uriStr),
			slog.Any("error", err),
		)
		return nil, err
	}

	return res, nil
}

// SemanticTokensFull handles "textDocument/semanticTokens/full" requests.
func (s *Server) SemanticTokensFull(
	ctx context.Context,
	params *protocol.SemanticTokensParams,
) (*protocol.SemanticTokens, error) {
	uriStr := string(params.TextDocument.URI)
	s.logger.Debug("textDocument/semanticTokens/full",
		slog.String("uri", uriStr),
	)

	res, err := ComputeSemanticTokens(ctx, s.fsCache, uriStr)
	if err != nil {
		s.logger.Error("failed to compute semantic tokens",
			slog.String("uri", uriStr),
			slog.Any("error", err),
		)
		return nil, err
	}

	return res, nil
}

// SemanticTokensRange handles "textDocument/semanticTokens/range" requests.
func (s *Server) SemanticTokensRange(
	ctx context.Context,
	params *protocol.SemanticTokensRangeParams,
) (*protocol.SemanticTokens, error) {
	uriStr := string(params.TextDocument.URI)
	s.logger.Debug("textDocument/semanticTokens/range",
		slog.String("uri", uriStr),
		slog.Int("startLine", int(params.Range.Start.Line)),
		slog.Int("endLine", int(params.Range.End.Line)),
	)

	res, err := ComputeSemanticTokensRange(
		ctx,
		s.fsCache,
		uriStr,
		params.Range,
	)
	if err != nil {
		s.logger.Error("failed to compute semantic tokens range",
			slog.String("uri", uriStr),
			slog.Any("error", err),
		)
		return nil, err
	}

	return res, nil
}

// Formatting handles the "textDocument/formatting" request from the client.
func (s *Server) Formatting(
	ctx context.Context,
	params *protocol.DocumentFormattingParams,
) ([]protocol.TextEdit, error) {
	uriStr := string(params.TextDocument.URI)
	s.logger.Debug("textDocument/formatting",
		slog.String("uri", uriStr),
		slog.Uint64("tabSize", uint64(params.Options.TabSize)),
		slog.Bool("insertSpaces", params.Options.InsertSpaces),
	)

	cfg := s.Config().Format()
	if !cfg.Enable {
		return nil, nil
	}

	edits, err := FormatDocument(
		ctx,
		s.fsCache,
		uriStr,
		cfg,
		params.Options,
	)
	if err != nil {
		if errors.Is(err, context.Canceled) ||
			errors.Is(err, context.DeadlineExceeded) {
			s.logger.Debug("formatting request canceled",
				slog.String("uri", uriStr),
				slog.Any("error", err),
			)
		} else {
			s.logger.Error("failed to format document",
				slog.String("uri", uriStr),
				slog.Any("error", err),
			)
		}
		return nil, err
	}

	return edits, nil
}

// Completion handles the "textDocument/completion" request from the client.
func (s *Server) Completion(
	ctx context.Context,
	params *protocol.CompletionParams,
) (protocol.CompletionResult, error) {
	uriStr := string(params.TextDocument.URI)
	s.logger.Debug("textDocument/completion",
		slog.String("uri", uriStr),
		slog.Int("line", int(params.Position.Line)),
		slog.Int("character", int(params.Position.Character)),
		slog.Int("triggerKind", int(params.Context.TriggerKind)),
	)

	s.mu.Lock()
	wsRoot := s.workspaceRoot
	cfg := s.config
	s.mu.Unlock()

	res, err := completeAt(
		ctx,
		s.fsCache,
		uriStr,
		wsRoot,
		cfg,
		params.Position,
		params.Context,
	)
	if err != nil {
		if errors.Is(err, context.Canceled) ||
			errors.Is(err, context.DeadlineExceeded) {
			s.logger.Debug("completion request canceled",
				slog.String("uri", uriStr),
				slog.Any("error", err),
			)
		} else {
			s.logger.Error("completion request failed",
				slog.String("uri", uriStr),
				slog.Any("error", err),
			)
		}
		return nil, err
	}

	return res, nil
}

// Diagnostic handles the "textDocument/diagnostic" pull request from the client.
func (s *Server) Diagnostic(
	ctx context.Context,
	params *protocol.DocumentDiagnosticParams,
) (protocol.DocumentDiagnosticReport, error) {
	uriStr := string(params.TextDocument.URI)
	prevID := ""
	if params.PreviousResultID != nil {
		prevID = *params.PreviousResultID
	}
	s.logger.Debug("textDocument/diagnostic",
		slog.String("uri", uriStr),
		slog.String("previousResultId", prevID),
	)

	res, err := ComputeDocumentDiagnostics(ctx, s.fsCache, uriStr, prevID)
	if err != nil {
		if errors.Is(err, context.Canceled) ||
			errors.Is(err, context.DeadlineExceeded) {
			s.logger.Debug("diagnostic request canceled",
				slog.String("uri", uriStr),
				slog.Any("error", err),
			)
			return nil, fmt.Errorf("%w: %w", protocol.ErrRequestCancelled, err)
		}
		s.logger.Error("failed to compute document diagnostics",
			slog.String("uri", uriStr),
			slog.Any("error", err),
		)
		if _, ok := errors.AsType[*jsonrpc2.Error](err); !ok {
			return nil, fmt.Errorf("%w: %w", errRequestFailed, err)
		}
		return nil, err
	}

	return res, nil
}

// DidOpen handles the "textDocument/didOpen" notification.
func (s *Server) DidOpen(
	ctx context.Context,
	params *protocol.DidOpenTextDocumentParams,
) error {
	uriStr := string(params.TextDocument.URI)
	s.logger.Debug("textDocument/didOpen",
		slog.String("uri", uriStr),
		slog.Int("version", int(params.TextDocument.Version)),
	)

	err := s.fsCache.Open(
		uriStr,
		params.TextDocument.Version,
		params.TextDocument.Text,
	)
	if err != nil {
		return err
	}

	if !s.pullDiagnosticsEnabled() {
		s.publishDiagnostics(ctx, uriStr, params.TextDocument.Version)
	}
	return nil
}

// DidChange handles the "textDocument/didChange" notification.
func (s *Server) DidChange(
	ctx context.Context,
	params *protocol.DidChangeTextDocumentParams,
) error {
	uriStr := string(params.TextDocument.URI)
	version := params.TextDocument.Version

	s.logger.Debug("textDocument/didChange",
		slog.String("uri", uriStr),
		slog.Int("version", int(version)),
		slog.Int("changes", len(params.ContentChanges)),
	)

	for _, change := range params.ContentChanges {
		if err := s.fsCache.ApplyChange(uriStr, version, change); err != nil {
			s.logger.Error("failed to apply content change",
				slog.String("uri", uriStr),
				slog.Int("version", int(version)),
				slog.Any("error", err),
			)
			return err
		}
	}

	if !s.pullDiagnosticsEnabled() {
		s.scheduleDiagnostics(ctx, uriStr, version)
	}
	return nil
}

// DidSave handles the "textDocument/didSave" notification.
func (s *Server) DidSave(
	ctx context.Context,
	params *protocol.DidSaveTextDocumentParams,
) error {
	uriStr := string(params.TextDocument.URI)
	s.logger.Debug("textDocument/didSave", slog.String("uri", uriStr))

	var version int32
	if entry, ok := s.fsCache.Get(uriStr); ok {
		version = entry.Version
	}

	if params.Text != nil {
		if err := s.fsCache.ApplyFull(
			uriStr,
			version,
			*params.Text,
		); err != nil {
			s.logger.Warn("failed to update buffer on save",
				slog.String("uri", uriStr),
				slog.Any("error", err),
			)
		}
	}

	s.cancelDiagnosticsTimer(uriStr)
	if !s.pullDiagnosticsEnabled() {
		s.publishDiagnostics(ctx, uriStr, version)
	}
	return nil
}

// DidClose handles the "textDocument/didClose" notification.
func (s *Server) DidClose(
	ctx context.Context,
	params *protocol.DidCloseTextDocumentParams,
) error {
	uriStr := string(params.TextDocument.URI)
	s.logger.Debug("textDocument/didClose", slog.String("uri", uriStr))

	s.cancelDiagnosticsTimer(uriStr)
	if !s.pullDiagnosticsEnabled() {
		s.clearDiagnostics(ctx, uriStr)
	}

	return s.fsCache.Close(uriStr)
}

// Serve wraps stream with protocol.NewServer and blocks until connection teardown.
func (s *Server) Serve(ctx context.Context, stream jsonrpc2.Stream) error {
	serverCtx, conn, client := protocol.NewServer(ctx, s, stream)

	s.mu.Lock()
	if s.client == nil {
		s.client = client
	}
	s.mu.Unlock()

	select {
	case <-conn.Done():
	case <-s.exitCh:
		_ = conn.Close()
	case <-serverCtx.Done():
		_ = conn.Close()
	}

	return conn.Err()
}
