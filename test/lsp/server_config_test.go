// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package lsp_test

import (
	"context"
	"encoding/json"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/timoschenko/dmltools/pkg/lsp"
	"go.lsp.dev/protocol"
	"go.lsp.dev/uri"
)

type configTestClient struct {
	protocol.UnimplementedClient
	mu           sync.Mutex
	pullSections []protocol.LSPAny
	pullErr      error
	pullCalls    int
	messages     []protocol.ShowMessageParams
	msgCh        chan protocol.ShowMessageParams
}

func newConfigTestClient() *configTestClient {
	return &configTestClient{
		msgCh: make(chan protocol.ShowMessageParams, 16),
	}
}

func (c *configTestClient) setPullResponse(
	sections []protocol.LSPAny,
	err error,
) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.pullSections = sections
	c.pullErr = err
}

func (c *configTestClient) Configuration(
	ctx context.Context,
	params *protocol.ConfigurationParams,
) ([]protocol.LSPAny, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.pullCalls++
	if c.pullErr != nil {
		return nil, c.pullErr
	}
	out := make([]protocol.LSPAny, len(c.pullSections))
	copy(out, c.pullSections)
	return out, nil
}

func (c *configTestClient) ShowMessage(
	ctx context.Context,
	params *protocol.ShowMessageParams,
) error {
	c.mu.Lock()
	if params != nil {
		c.messages = append(c.messages, *params)
	}
	c.mu.Unlock()
	if params != nil {
		select {
		case c.msgCh <- *params:
		default:
		}
	}
	return nil
}

func (c *configTestClient) waitMessage(
	t *testing.T,
	timeout time.Duration,
) protocol.ShowMessageParams {
	t.Helper()
	select {
	case msg := <-c.msgCh:
		return msg
	case <-time.After(timeout):
		t.Fatal("timed out waiting for window/showMessage")
		return protocol.ShowMessageParams{}
	}
}

func (c *configTestClient) getPullCalls() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.pullCalls
}

func (c *configTestClient) getMessages() []protocol.ShowMessageParams {
	c.mu.Lock()
	defer c.mu.Unlock()
	out := make([]protocol.ShowMessageParams, len(c.messages))
	copy(out, c.messages)
	return out
}

type configHarness struct {
	server *lsp.Server
	client protocol.Server
	mock   *configTestClient
}

func setupConfigHarness(
	t *testing.T,
	opts ...lsp.Option,
) *configHarness {
	t.Helper()
	mock := newConfigTestClient()
	h := setupLSPHarness(t, mock, opts...)
	return &configHarness{
		server: h.server,
		client: h.client,
		mock:   mock,
	}
}

func TestConfig_LSPInitializationAndNavigation(t *testing.T) {
	ws := t.TempDir()
	extGlobal := t.TempDir()
	extCommon := t.TempDir()

	// External include 1.4/ layout + direct layout.
	globalLib := filepath.Join(extGlobal, "1.4", "ext-builtins.dml")
	writeTestFile(t, globalLib, `dml 1.4;
template ext_base {
    shared method ext_ping();
}
`)

	commonLib := filepath.Join(extCommon, "common_api.dml")
	writeTestFile(t, commonLib, `dml 1.4;
typedef struct {
    uint32 val;
} common_info_t;

template common_tmpl is ext_base {
    method ext_ping() {}
}
`)

	mainFile := filepath.Join(ws, "common", "dev.dml")
	writeTestFile(t, mainFile, `dml 1.4;
device my_dev;
import "ext-builtins.dml";
import "common_api.dml";

bank regs is common_tmpl {
    session common_info_t info;
    method run() {
        ext_ping();
    }
}
`)

	// Sibling outside common/ should NOT see common/* includes.
	otherFile := filepath.Join(ws, "other", "dev2.dml")
	writeTestFile(t, otherFile, `dml 1.4;
device other_dev;
import "ext-builtins.dml";
import "common_api.dml";
`)

	h := setupConfigHarness(t)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	initOpts, err := json.Marshal(map[string]any{
		"dmlsp": map[string]any{
			"include": map[string]any{
				"*":        []string{extGlobal},
				"common/*": []string{extCommon},
			},
		},
	})
	if err != nil {
		t.Fatalf("json.Marshal: %v", err)
	}

	_, err = h.client.Initialize(ctx, &protocol.InitializeParams{
		WorkspaceFolders: protocol.NewNullable([]protocol.WorkspaceFolder{
			{URI: uri.File(ws), Name: "ws"},
		}),
		InitializationOptions: protocol.LSPAny(initOpts),
	})
	if err != nil {
		t.Fatalf("Initialize failed: %v", err)
	}
	if err := h.client.Initialized(
		ctx,
		&protocol.InitializedParams{},
	); err != nil {
		t.Fatalf("Initialized failed: %v", err)
	}

	mainURI := uri.File(mainFile)
	otherURI := uri.File(otherFile)

	// 1. Definition on import "ext-builtins.dml"; (line 2, col 10)
	defRes, err := h.client.Definition(ctx, &protocol.DefinitionParams{
		TextDocument: protocol.TextDocumentIdentifier{URI: mainURI},
		Position:     protocol.Position{Line: 2, Character: 10},
	})
	if err != nil {
		t.Fatalf("Definition(ext-builtins) failed: %v", err)
	}
	locs := asLocations(t, defRes)
	if len(locs) != 1 || locs[0].URI != uri.File(globalLib) {
		t.Fatalf("Definition(ext-builtins) = %+v, want %s", locs, globalLib)
	}

	// 2. Definition on import "common_api.dml"; (line 3, col 10) in common/dev.dml
	defRes, err = h.client.Definition(ctx, &protocol.DefinitionParams{
		TextDocument: protocol.TextDocumentIdentifier{URI: mainURI},
		Position:     protocol.Position{Line: 3, Character: 10},
	})
	if err != nil {
		t.Fatalf("Definition(common_api) failed: %v", err)
	}
	locs = asLocations(t, defRes)
	if len(locs) != 1 || locs[0].URI != uri.File(commonLib) {
		t.Fatalf("Definition(common_api) = %+v, want %s", locs, commonLib)
	}

	// 3. Per-file wildcard scoping: other/dev2.dml cannot resolve common_api.dml
	defRes, err = h.client.Definition(ctx, &protocol.DefinitionParams{
		TextDocument: protocol.TextDocumentIdentifier{URI: otherURI},
		Position:     protocol.Position{Line: 3, Character: 10},
	})
	if err != nil {
		t.Fatalf("Definition(other common_api) failed: %v", err)
	}
	locs = asLocations(t, defRes)
	if len(locs) != 0 {
		t.Fatalf(
			"expected common_api not to resolve for %s, got %+v",
			otherFile,
			locs,
		)
	}

	// 4. Declaration on ext_ping() call (line 8, col 9) -> ext-builtins.dml
	declRes, err := h.client.Declaration(ctx, &protocol.DeclarationParams{
		TextDocument: protocol.TextDocumentIdentifier{URI: mainURI},
		Position:     protocol.Position{Line: 8, Character: 9},
	})
	if err != nil {
		t.Fatalf("Declaration(ext_ping) failed: %v", err)
	}
	locs = asLocations(t, declRes)
	if len(locs) != 1 || locs[0].URI != uri.File(globalLib) {
		t.Fatalf("Declaration(ext_ping) = %+v, want %s", locs, globalLib)
	}

	// 5. TypeDefinition on info (line 6, col 27) -> common_info_t in commonLib
	defRes, err = h.client.TypeDefinition(ctx, &protocol.TypeDefinitionParams{
		TextDocument: protocol.TextDocumentIdentifier{URI: mainURI},
		Position:     protocol.Position{Line: 6, Character: 27},
	})
	if err != nil {
		t.Fatalf("TypeDefinition(info) failed: %v", err)
	}
	locs = asLocations(t, defRes)
	if len(locs) != 1 || locs[0].URI != uri.File(commonLib) {
		t.Fatalf("TypeDefinition(info) = %+v, want %s", locs, commonLib)
	}

	// 6. Implementation on ext_ping in globalLib -> common_tmpl.ext_ping in commonLib
	implRes, err := h.client.Implementation(ctx, &protocol.ImplementationParams{
		TextDocument: protocol.TextDocumentIdentifier{
			URI: uri.File(globalLib),
		},
		Position: protocol.Position{Line: 2, Character: 19},
	})
	if err != nil {
		t.Fatalf("Implementation(ext_ping) failed: %v", err)
	}
	locs = asLocations(t, implRes)
	if len(locs) != 1 || locs[0].URI != uri.File(commonLib) {
		t.Fatalf("Implementation(ext_ping) = %+v, want %s", locs, commonLib)
	}

	// 7. References on import "ext-builtins.dml"; finds both main.dml and other/dev2.dml
	refs, err := h.client.References(ctx, &protocol.ReferenceParams{
		TextDocument: protocol.TextDocumentIdentifier{URI: mainURI},
		Position:     protocol.Position{Line: 2, Character: 10},
	})
	if err != nil {
		t.Fatalf("References(ext-builtins) failed: %v", err)
	}
	if len(refs) != 2 {
		t.Fatalf("expected 2 references to ext-builtins.dml, got %+v", refs)
	}
}

func TestConfig_SearchPrecedenceAndNoTransitiveLeak(t *testing.T) {
	ws := t.TempDir()
	incDir := t.TempDir()

	// Place shared.dml in local dir, incDir, and workspaceRoot.
	localShared := filepath.Join(ws, "sub", "shared.dml")
	incShared := filepath.Join(incDir, "shared.dml")
	wsShared := filepath.Join(ws, "shared.dml")

	writeTestFile(t, localShared, "dml 1.4;\n")
	writeTestFile(t, incShared, "dml 1.4;\n")
	writeTestFile(t, wsShared, "dml 1.4;\n")

	// Also place only_in_inc_or_ws.dml in both incDir and ws to verify incDir > ws.
	incPreferred := filepath.Join(incDir, "inc_vs_ws.dml")
	wsFallback := filepath.Join(ws, "inc_vs_ws.dml")
	writeTestFile(t, incPreferred, "dml 1.4;\n")
	writeTestFile(t, wsFallback, "dml 1.4;\n")

	// Also verify transitive import does NOT inherit importer's includes.
	onlyInAInc := filepath.Join(t.TempDir(), "only_a.dml")
	writeTestFile(t, onlyInAInc, "dml 1.4;\n")
	aIncDir := filepath.Dir(onlyInAInc)

	importerA := filepath.Join(ws, "sub", "a.dml")
	writeTestFile(t, importerA, `dml 1.4;
device a;
import "shared.dml";
import "inc_vs_ws.dml";
import "b.dml";
`)
	// b.dml is at root (ws/b.dml) and does NOT match "sub/*".
	importedB := filepath.Join(ws, "b.dml")
	writeTestFile(t, importedB, `dml 1.4;
import "only_a.dml";
`)

	h := setupConfigHarness(t)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	initOpts, _ := json.Marshal(map[string]any{
		"dmlsp": map[string]any{
			"include": map[string]any{
				"sub/*": []string{incDir, aIncDir},
			},
		},
	})

	_, err := h.client.Initialize(ctx, &protocol.InitializeParams{
		WorkspaceFolders: protocol.NewNullable([]protocol.WorkspaceFolder{
			{URI: uri.File(ws), Name: "ws"},
		}),
		InitializationOptions: protocol.LSPAny(initOpts),
	})
	if err != nil {
		t.Fatalf("Initialize failed: %v", err)
	}
	_ = h.client.Initialized(ctx, &protocol.InitializedParams{})

	aURI := uri.File(importerA)

	// Importing file's dir beats configured include dir.
	defRes, err := h.client.Definition(ctx, &protocol.DefinitionParams{
		TextDocument: protocol.TextDocumentIdentifier{URI: aURI},
		Position:     protocol.Position{Line: 2, Character: 10},
	})
	if err != nil {
		t.Fatalf("Definition(shared) failed: %v", err)
	}
	locs := asLocations(t, defRes)
	if len(locs) != 1 || locs[0].URI != uri.File(localShared) {
		t.Fatalf("expected local %s to win, got %+v", localShared, locs)
	}

	// Configured include dir beats workspaceRoot.
	defRes, err = h.client.Definition(ctx, &protocol.DefinitionParams{
		TextDocument: protocol.TextDocumentIdentifier{URI: aURI},
		Position:     protocol.Position{Line: 3, Character: 10},
	})
	if err != nil {
		t.Fatalf("Definition(inc_vs_ws) failed: %v", err)
	}
	locs = asLocations(t, defRes)
	if len(locs) != 1 || locs[0].URI != uri.File(incPreferred) {
		t.Fatalf(
			"expected include %s to win over ws, got %+v",
			incPreferred,
			locs,
		)
	}

	// b.dml does not inherit a.dml's "sub/*" include dir.
	defRes, err = h.client.Definition(ctx, &protocol.DefinitionParams{
		TextDocument: protocol.TextDocumentIdentifier{URI: uri.File(importedB)},
		Position:     protocol.Position{Line: 1, Character: 10},
	})
	if err != nil {
		t.Fatalf("Definition(b -> only_a) failed: %v", err)
	}
	locs = asLocations(t, defRes)
	if len(locs) != 0 {
		t.Fatalf(
			"expected b.dml not to inherit a.dml's includes, got %+v",
			locs,
		)
	}
}

func TestConfig_DidChangeConfigurationAndAtomicRejection(t *testing.T) {
	ws := t.TempDir()
	extDir := t.TempDir()
	targetLib := filepath.Join(extDir, "dyn.dml")
	writeTestFile(t, targetLib, "dml 1.4;\n")

	devFile := filepath.Join(ws, "dev.dml")
	writeTestFile(t, devFile, `dml 1.4;
device d;
import "dyn.dml";
`)

	h := setupConfigHarness(t)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	_, err := h.client.Initialize(ctx, &protocol.InitializeParams{
		WorkspaceFolders: protocol.NewNullable([]protocol.WorkspaceFolder{
			{URI: uri.File(ws), Name: "ws"},
		}),
	})
	if err != nil {
		t.Fatalf("Initialize failed: %v", err)
	}
	_ = h.client.Initialized(ctx, &protocol.InitializedParams{})

	devURI := uri.File(devFile)

	// Initially unresolved.
	defRes, err := h.client.Definition(ctx, &protocol.DefinitionParams{
		TextDocument: protocol.TextDocumentIdentifier{URI: devURI},
		Position:     protocol.Position{Line: 2, Character: 10},
	})
	if err != nil {
		t.Fatalf("Definition failed: %v", err)
	}
	locs := asLocations(t, defRes)
	if len(locs) != 0 {
		t.Fatalf("expected unresolved import initially, got %+v", locs)
	}

	// Push valid configuration via workspace/didChangeConfiguration.
	validSettings, _ := json.Marshal(map[string]any{
		"dmlsp": map[string]any{
			"include": map[string]any{
				"*": []string{extDir},
			},
		},
	})
	if err := h.client.DidChangeConfiguration(
		ctx,
		&protocol.DidChangeConfigurationParams{
			Settings: protocol.LSPAny(validSettings),
		},
	); err != nil {
		t.Fatalf("DidChangeConfiguration(valid) failed: %v", err)
	}

	waitFor(t, 2*time.Second, func() bool {
		return len(h.server.Config().IncludesForFile(devFile, ws)) > 0
	})

	defRes, err = h.client.Definition(ctx, &protocol.DefinitionParams{
		TextDocument: protocol.TextDocumentIdentifier{URI: devURI},
		Position:     protocol.Position{Line: 2, Character: 10},
	})
	if err != nil {
		t.Fatalf("Definition after update failed: %v", err)
	}
	locs = asLocations(t, defRes)
	if len(locs) != 1 || locs[0].URI != uri.File(targetLib) {
		t.Fatalf("expected %s after config update, got %+v", targetLib, locs)
	}

	// Push invalid configuration (typo "incude"): must reject atomically,
	// keep previous config, and send window/showMessage Error.
	invalidSettings := protocol.LSPAny(
		[]byte(`{"dmlsp":{"incude":{"*":["/nonexistent"]}}}`),
	)
	if err := h.client.DidChangeConfiguration(
		ctx,
		&protocol.DidChangeConfigurationParams{
			Settings: invalidSettings,
		},
	); err != nil {
		t.Fatalf("DidChangeConfiguration(invalid) failed: %v", err)
	}

	msg := h.mock.waitMessage(t, 2*time.Second)
	if msg.Type != protocol.MessageTypeError ||
		!strings.Contains(msg.Message, "invalid configuration") {
		t.Fatalf("unexpected ShowMessage: %+v", msg)
	}

	// Previous valid config must remain active!
	defRes, err = h.client.Definition(ctx, &protocol.DefinitionParams{
		TextDocument: protocol.TextDocumentIdentifier{URI: devURI},
		Position:     protocol.Position{Line: 2, Character: 10},
	})
	if err != nil {
		t.Fatalf("Definition after rejected update failed: %v", err)
	}
	locs = asLocations(t, defRes)
	if len(locs) != 1 || locs[0].URI != uri.File(targetLib) {
		t.Fatalf(
			"expected previous config preserved (%s), got %+v",
			targetLib,
			locs,
		)
	}
}

func TestConfig_PullWorkspaceConfiguration(t *testing.T) {
	ws := t.TempDir()
	ext1 := t.TempDir()
	ext2 := t.TempDir()

	lib1 := filepath.Join(ext1, "pulled1.dml")
	lib2 := filepath.Join(ext2, "pulled2.dml")
	writeTestFile(t, lib1, "dml 1.4;\n")
	writeTestFile(t, lib2, "dml 1.4;\n")

	devFile := filepath.Join(ws, "dev.dml")
	writeTestFile(t, devFile, `dml 1.4;
device d;
import "pulled1.dml";
import "pulled2.dml";
`)

	h := setupConfigHarness(t)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// Set initial pull response for section "dmlsp".
	sec1, _ := json.Marshal(map[string]any{
		"include": map[string]any{
			"*": []string{ext1},
		},
	})
	h.mock.setPullResponse([]protocol.LSPAny{protocol.LSPAny(sec1)}, nil)

	supportsCfg := true
	_, err := h.client.Initialize(ctx, &protocol.InitializeParams{
		WorkspaceFolders: protocol.NewNullable([]protocol.WorkspaceFolder{
			{URI: uri.File(ws), Name: "ws"},
		}),
		Capabilities: protocol.ClientCapabilities{
			Workspace: &protocol.WorkspaceClientCapabilities{
				Configuration: &supportsCfg,
			},
		},
	})
	if err != nil {
		t.Fatalf("Initialize failed: %v", err)
	}
	if err := h.client.Initialized(
		ctx,
		&protocol.InitializedParams{},
	); err != nil {
		t.Fatalf("Initialized failed: %v", err)
	}

	waitFor(t, 2*time.Second, func() bool {
		return h.mock.getPullCalls() >= 1 &&
			len(h.server.Config().IncludesForFile(devFile, ws)) > 0
	})

	devURI := uri.File(devFile)

	// Definition uses pulled configuration (pulled1.dml resolves).
	defRes, err := h.client.Definition(ctx, &protocol.DefinitionParams{
		TextDocument: protocol.TextDocumentIdentifier{URI: devURI},
		Position:     protocol.Position{Line: 2, Character: 10},
	})
	if err != nil {
		t.Fatalf("Definition(pulled1) failed: %v", err)
	}
	locs := asLocations(t, defRes)
	if len(locs) != 1 || locs[0].URI != uri.File(lib1) {
		t.Fatalf("expected %s from pulled config, got %+v", lib1, locs)
	}
	if calls := h.mock.getPullCalls(); calls != 1 {
		t.Fatalf("expected 1 Configuration pull call, got %d", calls)
	}

	// Now update pull response and send empty {} didChangeConfiguration trigger.
	sec2, _ := json.Marshal(map[string]any{
		"include": map[string]any{
			"*": []string{ext2},
		},
	})
	h.mock.setPullResponse([]protocol.LSPAny{protocol.LSPAny(sec2)}, nil)

	if err := h.client.DidChangeConfiguration(
		ctx,
		&protocol.DidChangeConfigurationParams{
			Settings: protocol.LSPAny([]byte(`{}`)),
		},
	); err != nil {
		t.Fatalf("DidChangeConfiguration({}) failed: %v", err)
	}

	canonExt2, _ := lsp.CanonicalPath(ext2)
	waitFor(t, 2*time.Second, func() bool {
		incs := h.server.Config().IncludesForFile(devFile, ws)
		return h.mock.getPullCalls() >= 2 &&
			slices.Equal(incs, []string{canonExt2})
	})

	defRes, err = h.client.Definition(ctx, &protocol.DefinitionParams{
		TextDocument: protocol.TextDocumentIdentifier{URI: devURI},
		Position:     protocol.Position{Line: 3, Character: 10},
	})
	if err != nil {
		t.Fatalf("Definition(pulled2) failed: %v", err)
	}
	locs = asLocations(t, defRes)
	if len(locs) != 1 || locs[0].URI != uri.File(lib2) {
		t.Fatalf("expected %s after re-pull, got %+v", lib2, locs)
	}
	if calls := h.mock.getPullCalls(); calls != 2 {
		t.Fatalf("expected 2 Configuration pull calls, got %d", calls)
	}
}

func TestConfig_InvalidInitOptionsNotifiesError(t *testing.T) {
	ws := t.TempDir()
	h := setupConfigHarness(t)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	_, err := h.client.Initialize(ctx, &protocol.InitializeParams{
		WorkspaceFolders: protocol.NewNullable([]protocol.WorkspaceFolder{
			{URI: uri.File(ws), Name: "ws"},
		}),
		InitializationOptions: protocol.LSPAny(
			[]byte(`{"dmlsp":{"badfield":true}}`),
		),
	})
	if err != nil {
		t.Fatalf("Initialize should not fail on invalid config: %v", err)
	}
	if err := h.client.Initialized(
		ctx,
		&protocol.InitializedParams{},
	); err != nil {
		t.Fatalf("Initialized failed: %v", err)
	}

	msg := h.mock.waitMessage(t, 2*time.Second)
	if msg.Type != protocol.MessageTypeError ||
		!strings.Contains(msg.Message, "invalid configuration") {
		t.Fatalf("unexpected ShowMessage: %+v", msg)
	}
	if len(h.mock.getMessages()) != 1 {
		t.Fatalf("expected 1 ShowMessage, got %d", len(h.mock.getMessages()))
	}
}

func TestConfig_ProgrammaticWithConfigAndSetConfig(t *testing.T) {
	ws := t.TempDir()
	ext1 := t.TempDir()
	ext2 := t.TempDir()

	lib1 := filepath.Join(ext1, "lib1.dml")
	lib2 := filepath.Join(ext2, "lib2.dml")
	writeTestFile(t, lib1, "dml 1.4;\n")
	writeTestFile(t, lib2, "dml 1.4;\n")

	devFile := filepath.Join(ws, "dev.dml")
	writeTestFile(t, devFile, `dml 1.4;
device d;
import "lib1.dml";
import "lib2.dml";
`)

	cfg1, err := lsp.NewConfig(lsp.RawConfig{
		Include: map[string][]string{"*": {ext1}},
	})
	if err != nil {
		t.Fatalf("NewConfig(cfg1): %v", err)
	}
	cfg2, err := lsp.NewConfig(lsp.RawConfig{
		Include: map[string][]string{"*": {ext2}},
	})
	if err != nil {
		t.Fatalf("NewConfig(cfg2): %v", err)
	}

	h := setupConfigHarness(t, lsp.WithConfig(cfg1))
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	supportsCfg := true
	_, err = h.client.Initialize(ctx, &protocol.InitializeParams{
		WorkspaceFolders: protocol.NewNullable([]protocol.WorkspaceFolder{
			{URI: uri.File(ws), Name: "ws"},
		}),
		Capabilities: protocol.ClientCapabilities{
			Workspace: &protocol.WorkspaceClientCapabilities{
				Configuration: &supportsCfg,
			},
		},
	})
	if err != nil {
		t.Fatalf("Initialize failed: %v", err)
	}
	_ = h.client.Initialized(ctx, &protocol.InitializedParams{})

	devURI := uri.File(devFile)
	defRes, err := h.client.Definition(ctx, &protocol.DefinitionParams{
		TextDocument: protocol.TextDocumentIdentifier{URI: devURI},
		Position:     protocol.Position{Line: 2, Character: 10},
	})
	if err != nil {
		t.Fatalf("Definition(lib1) failed: %v", err)
	}
	if locs := asLocations(t, defRes); len(locs) != 1 ||
		locs[0].URI != uri.File(lib1) {
		t.Fatalf("expected %s from WithConfig, got %+v", lib1, locs)
	}
	// WithConfig already set initial config, so Initialized must not overwrite it.
	if h.mock.getPullCalls() != 0 {
		t.Fatalf(
			"expected 0 pull calls when WithConfig set, got %d",
			h.mock.getPullCalls(),
		)
	}

	h.server.SetConfig(cfg2)
	if h.server.Config() != cfg2 {
		t.Fatalf("expected Server.Config() to equal cfg2")
	}

	defRes, err = h.client.Definition(ctx, &protocol.DefinitionParams{
		TextDocument: protocol.TextDocumentIdentifier{URI: devURI},
		Position:     protocol.Position{Line: 3, Character: 10},
	})
	if err != nil {
		t.Fatalf("Definition(lib2) failed: %v", err)
	}
	if locs := asLocations(t, defRes); len(locs) != 1 ||
		locs[0].URI != uri.File(lib2) {
		t.Fatalf("expected %s after SetConfig, got %+v", lib2, locs)
	}
}
