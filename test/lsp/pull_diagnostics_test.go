// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package lsp_test

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/timoschenko/dmltools/pkg/fs/lookup"
	"github.com/timoschenko/dmltools/pkg/lsp"
	"go.lsp.dev/jsonrpc2"
	"go.lsp.dev/protocol"
	"go.lsp.dev/uri"
)

func initPullHarness(
	t *testing.T,
	dir string,
	pullCap bool,
	opts ...lsp.Option,
) (*lspTestHarness, *diagCollector, *protocol.InitializeResult) {
	t.Helper()
	collector := newDiagCollector()
	h := setupLSPHarness(t, collector, opts...)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	initParams := &protocol.InitializeParams{
		WorkspaceFolders: protocol.NewNullable([]protocol.WorkspaceFolder{
			{URI: uri.File(dir), Name: "ws"},
		}),
	}
	if pullCap {
		initParams.Capabilities = protocol.ClientCapabilities{
			TextDocument: &protocol.TextDocumentClientCapabilities{
				Diagnostic: &protocol.DiagnosticClientCapabilities{},
			},
		}
	}

	res, err := h.client.Initialize(ctx, initParams)
	if err != nil {
		t.Fatalf("Initialize failed: %v", err)
	}
	if err := h.client.Initialized(
		ctx,
		&protocol.InitializedParams{},
	); err != nil {
		t.Fatalf("Initialized failed: %v", err)
	}
	return h, collector, res
}

func openOverlayWait(
	t *testing.T,
	ctx context.Context,
	h *lspTestHarness,
	docURI uri.URI,
	version int32,
	text string,
) {
	t.Helper()
	if err := h.client.DidOpen(ctx, &protocol.DidOpenTextDocumentParams{
		TextDocument: protocol.TextDocumentItem{
			URI:        docURI,
			LanguageID: "dml",
			Version:    version,
			Text:       text,
		},
	}); err != nil {
		t.Fatalf("DidOpen failed: %v", err)
	}
	waitFor(t, 2*time.Second, func() bool {
		entry, ok := h.server.FsCache().Get(string(docURI))
		return ok && entry.Version == version && entry.Content == text
	})
}

func TestPullDiagnostics_InitializeCapability(t *testing.T) {
	dir := t.TempDir()
	_, _, res := initPullHarness(t, dir, true)

	diagOpts, ok := res.Capabilities.DiagnosticProvider.(*protocol.DiagnosticOptions)
	if !ok || diagOpts == nil {
		t.Fatalf(
			"expected *protocol.DiagnosticOptions, got %T",
			res.Capabilities.DiagnosticProvider,
		)
	}
	if diagOpts.InterFileDependencies {
		t.Error("expected InterFileDependencies to be false")
	}
	if diagOpts.WorkspaceDiagnostics {
		t.Error("expected WorkspaceDiagnostics to be false")
	}
}

func TestPullDiagnostics_FullUnchangedAndEditLifecycle(t *testing.T) {
	dir := t.TempDir()
	h, _, _ := initPullHarness(t, dir, true)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	docURI := uri.File(filepath.Join(dir, "life.dml"))
	openOverlayWait(t, ctx, h, docURI, 1, "dml 1.4;\ndevice;\n")

	rep1, err := h.client.Diagnostic(ctx, &protocol.DocumentDiagnosticParams{
		TextDocument: protocol.TextDocumentIdentifier{URI: docURI},
	})
	if err != nil {
		t.Fatalf("first Diagnostic pull failed: %v", err)
	}
	full1 := requireFullReport(t, rep1)
	if len(full1.Items) == 0 ||
		full1.Items[0].Severity != protocol.DiagnosticSeverityError {
		t.Fatalf("expected error diagnostic, got %+v", full1.Items)
	}

	// Re-pull with previousResultId returns unchanged.
	rep2, err := h.client.Diagnostic(ctx, &protocol.DocumentDiagnosticParams{
		TextDocument:     protocol.TextDocumentIdentifier{URI: docURI},
		PreviousResultID: full1.ResultID,
	})
	if err != nil {
		t.Fatalf("second Diagnostic pull failed: %v", err)
	}
	unchanged := requireUnchangedReport(t, rep2)
	if unchanged.ResultID != *full1.ResultID {
		t.Fatalf(
			"expected unchanged ResultID %q, got %q",
			*full1.ResultID,
			unchanged.ResultID,
		)
	}

	// Fix syntax error via DidChange.
	if err := h.client.DidChange(ctx, &protocol.DidChangeTextDocumentParams{
		TextDocument: protocol.VersionedTextDocumentIdentifier{
			TextDocumentIdentifier: protocol.TextDocumentIdentifier{
				URI: docURI,
			},
			Version: 2,
		},
		ContentChanges: []protocol.TextDocumentContentChangeEvent{
			&protocol.TextDocumentContentChangeWholeDocument{
				Text: "dml 1.4;\ndevice fixed_dev;\n",
			},
		},
	}); err != nil {
		t.Fatalf("DidChange failed: %v", err)
	}
	waitFor(t, 2*time.Second, func() bool {
		entry, ok := h.server.FsCache().Get(string(docURI))
		return ok && entry.Version == 2
	})

	rep3, err := h.client.Diagnostic(ctx, &protocol.DocumentDiagnosticParams{
		TextDocument:     protocol.TextDocumentIdentifier{URI: docURI},
		PreviousResultID: full1.ResultID,
	})
	if err != nil {
		t.Fatalf("third Diagnostic pull failed: %v", err)
	}
	full3 := requireFullReport(t, rep3)
	if *full3.ResultID == *full1.ResultID {
		t.Fatal("expected ResultID to change after DidChange")
	}
	if len(full3.Items) != 0 {
		t.Fatalf("expected 0 items after fix, got %+v", full3.Items)
	}

	rep4, err := h.client.Diagnostic(ctx, &protocol.DocumentDiagnosticParams{
		TextDocument:     protocol.TextDocumentIdentifier{URI: docURI},
		PreviousResultID: full3.ResultID,
	})
	if err != nil {
		t.Fatalf("fourth Diagnostic pull failed: %v", err)
	}
	requireUnchangedReport(t, rep4)

	// Verify DML 1.2 warning and UTF-16 surrogate ranges over JSON-RPC.
	dml12URI := uri.File(filepath.Join(dir, "dml12.dml"))
	openOverlayWait(t, ctx, h, dml12URI, 1, "dml 1.2;\ndevice dev;\n")
	dml12Rep, err := h.client.Diagnostic(
		ctx,
		&protocol.DocumentDiagnosticParams{
			TextDocument: protocol.TextDocumentIdentifier{URI: dml12URI},
		},
	)
	if err != nil {
		t.Fatalf("dml12 Diagnostic pull failed: %v", err)
	}
	dml12Full := requireFullReport(t, dml12Rep)
	if len(dml12Full.Items) != 1 ||
		dml12Full.Items[0].Severity != protocol.DiagnosticSeverityWarning ||
		dml12Full.Items[0].Code != protocol.String("EUNIMPL") {
		t.Fatalf("expected EUNIMPL warning, got %+v", dml12Full.Items)
	}

	utf16URI := uri.File(filepath.Join(dir, "utf16.dml"))
	openOverlayWait(
		t,
		ctx,
		h,
		utf16URI,
		1,
		"dml 1.4;\n/* 🔥🔥 */ \"😀\";\n",
	)
	utf16Rep, err := h.client.Diagnostic(
		ctx,
		&protocol.DocumentDiagnosticParams{
			TextDocument: protocol.TextDocumentIdentifier{URI: utf16URI},
		},
	)
	if err != nil {
		t.Fatalf("utf16 Diagnostic pull failed: %v", err)
	}
	utf16Full := requireFullReport(t, utf16Rep)
	if len(utf16Full.Items) == 0 {
		t.Fatal("expected error diagnostic for UTF-16 buffer")
	}
	rng := utf16Full.Items[0].Range
	if rng.Start.Line != 1 ||
		rng.Start.Character != 11 ||
		rng.End.Character != 15 {
		t.Fatalf("expected UTF-16 range [11, 15) on line 1, got %+v", rng)
	}
}

func TestPullDiagnostics_DiskFallbackOverlayAndMissingFile(t *testing.T) {
	dir := t.TempDir()
	h, _, _ := initPullHarness(t, dir, true)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	diskPath := filepath.Join(dir, "on_disk.dml")
	if err := os.WriteFile(
		diskPath,
		[]byte("dml 1.4;\ndevice;\n"),
		0o600,
	); err != nil {
		t.Fatalf("WriteFile failed: %v", err)
	}
	diskURI := uri.File(diskPath)

	// Pull unopened file from disk.
	repDisk, err := h.client.Diagnostic(ctx, &protocol.DocumentDiagnosticParams{
		TextDocument: protocol.TextDocumentIdentifier{URI: diskURI},
	})
	if err != nil {
		t.Fatalf("unopened disk Diagnostic pull failed: %v", err)
	}
	fullDisk := requireFullReport(t, repDisk)
	if len(fullDisk.Items) == 0 {
		t.Fatal("expected syntax error for unopened disk file")
	}

	// Open clean overlay overriding disk content.
	openOverlayWait(t, ctx, h, diskURI, 1, "dml 1.4;\ndevice clean_dev;\n")
	repOverlay, err := h.client.Diagnostic(
		ctx,
		&protocol.DocumentDiagnosticParams{
			TextDocument:     protocol.TextDocumentIdentifier{URI: diskURI},
			PreviousResultID: fullDisk.ResultID,
		},
	)
	if err != nil {
		t.Fatalf("overlay Diagnostic pull failed: %v", err)
	}
	fullOverlay := requireFullReport(t, repOverlay)
	if len(fullOverlay.Items) != 0 {
		t.Fatalf("expected 0 overlay diagnostics, got %+v", fullOverlay.Items)
	}

	// Close overlay -> next pull falls back to disk.
	if err := h.client.DidClose(ctx, &protocol.DidCloseTextDocumentParams{
		TextDocument: protocol.TextDocumentIdentifier{URI: diskURI},
	}); err != nil {
		t.Fatalf("DidClose failed: %v", err)
	}
	waitFor(t, 2*time.Second, func() bool {
		return !h.server.FsCache().HasOverlay(string(diskURI))
	})
	repClosed, err := h.client.Diagnostic(
		ctx,
		&protocol.DocumentDiagnosticParams{
			TextDocument:     protocol.TextDocumentIdentifier{URI: diskURI},
			PreviousResultID: fullOverlay.ResultID,
		},
	)
	if err != nil {
		t.Fatalf("post-close Diagnostic pull failed: %v", err)
	}
	fullClosed := requireFullReport(t, repClosed)
	if len(fullClosed.Items) == 0 {
		t.Fatal("expected disk diagnostics after DidClose")
	}

	// Missing unopened file returns a JSON-RPC RequestFailed error.
	missingURI := uri.File(filepath.Join(dir, "does_not_exist.dml"))
	_, err = h.client.Diagnostic(ctx, &protocol.DocumentDiagnosticParams{
		TextDocument: protocol.TextDocumentIdentifier{URI: missingURI},
	})
	if err == nil {
		t.Fatal("expected error for missing unopened file")
	}
	var wireErr *jsonrpc2.Error
	if !errors.As(err, &wireErr) {
		t.Fatalf(
			"expected *jsonrpc2.Error for missing file, got %T (%v)",
			err,
			err,
		)
	}
	if wireErr.Code != jsonrpc2.Code(protocol.LSPErrorCodesRequestFailed) {
		t.Fatalf(
			"expected RequestFailed code (%d), got %d",
			protocol.LSPErrorCodesRequestFailed,
			wireErr.Code,
		)
	}
}

func TestPullDiagnostics_SuppressesPushWhenClientSupportsPull(t *testing.T) {
	dir := t.TempDir()
	h, collector, _ := initPullHarness(
		t,
		dir,
		true,
		lsp.WithDiagnosticsDebounce(10*time.Millisecond),
	)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	docURI := uri.File(filepath.Join(dir, "pull_only.dml"))
	openOverlayWait(t, ctx, h, docURI, 1, "dml 1.4;\ndevice;\n")

	if err := h.client.DidChange(ctx, &protocol.DidChangeTextDocumentParams{
		TextDocument: protocol.VersionedTextDocumentIdentifier{
			TextDocumentIdentifier: protocol.TextDocumentIdentifier{
				URI: docURI,
			},
			Version: 2,
		},
		ContentChanges: []protocol.TextDocumentContentChangeEvent{
			&protocol.TextDocumentContentChangeWholeDocument{
				Text: "dml 1.4;\ndevice still_broken\n",
			},
		},
	}); err != nil {
		t.Fatalf("DidChange failed: %v", err)
	}
	waitFor(t, 2*time.Second, func() bool {
		entry, ok := h.server.FsCache().Get(string(docURI))
		return ok && entry.Version == 2
	})

	saved := "dml 1.4;\ndevice;\n"
	if err := h.client.DidSave(ctx, &protocol.DidSaveTextDocumentParams{
		TextDocument: protocol.TextDocumentIdentifier{URI: docURI},
		Text:         &saved,
	}); err != nil {
		t.Fatalf("DidSave failed: %v", err)
	}
	waitFor(t, 2*time.Second, func() bool {
		entry, ok := h.server.FsCache().Get(string(docURI))
		return ok && entry.Content == saved
	})

	// Pull works accurately while push notifications are suppressed.
	rep, err := h.client.Diagnostic(ctx, &protocol.DocumentDiagnosticParams{
		TextDocument: protocol.TextDocumentIdentifier{URI: docURI},
	})
	if err != nil {
		t.Fatalf("Diagnostic pull failed: %v", err)
	}
	full := requireFullReport(t, rep)
	if len(full.Items) == 0 {
		t.Fatal("expected error diagnostic from pull")
	}

	if err := h.client.DidClose(ctx, &protocol.DidCloseTextDocumentParams{
		TextDocument: protocol.TextDocumentIdentifier{URI: docURI},
	}); err != nil {
		t.Fatalf("DidClose failed: %v", err)
	}
	waitFor(t, 2*time.Second, func() bool {
		return !h.server.FsCache().HasOverlay(string(docURI))
	})

	time.Sleep(40 * time.Millisecond)
	if count := collector.getPublishCount(string(docURI)); count != 0 {
		t.Fatalf(
			"expected 0 publishDiagnostics pushes for pull client, got %d",
			count,
		)
	}
}

func TestPullDiagnostics_LegacyClientRetainsPushAndSupportsPull(
	t *testing.T,
) {
	dir := t.TempDir()
	h, collector, _ := initPullHarness(
		t,
		dir,
		false,
		lsp.WithDiagnosticsDebounce(0),
	)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	docURI := uri.File(filepath.Join(dir, "legacy_push.dml"))
	if err := h.client.DidOpen(ctx, &protocol.DidOpenTextDocumentParams{
		TextDocument: protocol.TextDocumentItem{
			URI:        docURI,
			LanguageID: "dml",
			Version:    1,
			Text:       "dml 1.4;\ndevice;\n",
		},
	}); err != nil {
		t.Fatalf("DidOpen failed: %v", err)
	}

	waitFor(t, 2*time.Second, func() bool {
		return collector.getPublishCount(string(docURI)) == 1
	})
	pushed, _ := collector.getDiagnostics(string(docURI))
	if len(pushed) == 0 {
		t.Fatal("expected pushed error diagnostics for non-pull client")
	}

	// Explicit pull request still works even when client didn't advertise pull.
	rep, err := h.client.Diagnostic(ctx, &protocol.DocumentDiagnosticParams{
		TextDocument: protocol.TextDocumentIdentifier{URI: docURI},
	})
	if err != nil {
		t.Fatalf("Diagnostic pull failed: %v", err)
	}
	full := requireFullReport(t, rep)
	if len(full.Items) != len(pushed) {
		t.Fatalf(
			"expected pull items (%d) to match pushed items (%d)",
			len(full.Items),
			len(pushed),
		)
	}
}

func TestPullDiagnostics_CanceledContextLogsDebugNotError(t *testing.T) {
	var logBuf lockedLogBuffer
	logger := slog.New(slog.NewTextHandler(
		&logBuf,
		&slog.HandlerOptions{Level: slog.LevelWarn},
	))
	srv := lsp.NewServer(lsp.WithLogger(logger))

	docURI := uri.File(filepath.Join(t.TempDir(), "cancel.dml"))
	if err := srv.FsCache().Open(
		string(docURI),
		1,
		"dml 1.4;\ndevice dev;\n",
	); err != nil {
		t.Fatalf("FsCache.Open failed: %v", err)
	}

	canceledCtx, cancel := context.WithCancel(context.Background())
	cancel()

	rep, err := srv.Diagnostic(canceledCtx, &protocol.DocumentDiagnosticParams{
		TextDocument: protocol.TextDocumentIdentifier{URI: docURI},
	})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got (%+v, %v)", rep, err)
	}
	if !errors.Is(err, protocol.ErrRequestCancelled) {
		t.Fatalf(
			"expected protocol.ErrRequestCancelled, got (%+v, %v)",
			rep,
			err,
		)
	}
	if got := logBuf.String(); got != "" {
		t.Fatalf(
			"expected no Warn/Error logs for canceled context, got %q",
			got,
		)
	}
}

type blockingReadFS struct {
	lookup.FileSystem
	targetPath  string
	readStarted chan struct{}
	unblockRead chan struct{}
	startOnce   sync.Once
	unblockOnce sync.Once
}

func newBlockingReadFS(targetPath string) *blockingReadFS {
	return &blockingReadFS{
		FileSystem:  lookup.NewOSFileSystem(),
		targetPath:  targetPath,
		readStarted: make(chan struct{}),
		unblockRead: make(chan struct{}),
	}
}

func (f *blockingReadFS) unblock() {
	f.unblockOnce.Do(func() {
		close(f.unblockRead)
	})
}

func (f *blockingReadFS) ReadFile(path string) ([]byte, error) {
	if path == f.targetPath {
		f.startOnce.Do(func() {
			close(f.readStarted)
		})
		<-f.unblockRead
		return []byte("dml 1.4;\ndevice dev;\n"), nil
	}
	return f.FileSystem.ReadFile(path)
}

func mustMarshalRaw(t *testing.T, v any) jsonrpc2.RawMessage {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatalf("json.Marshal(%T) failed: %v", v, err)
	}
	return jsonrpc2.RawMessage(b)
}

func readJSONRPCResponse(
	t *testing.T,
	ctx context.Context,
	stream jsonrpc2.Stream,
) *jsonrpc2.Response {
	t.Helper()
	msg, _, err := stream.Read(ctx)
	if err != nil {
		t.Fatalf("stream.Read failed: %v", err)
	}
	resp, ok := msg.(*jsonrpc2.Response)
	if !ok {
		t.Fatalf("expected *jsonrpc2.Response, got %T", msg)
	}
	return resp
}

func TestPullDiagnostics_MidFlightCancelWireErrorCode(t *testing.T) {
	dir := t.TempDir()
	blockedPath := filepath.Join(dir, "blocked.dml")
	canonicalBlocked, err := lsp.CanonicalPath(blockedPath)
	if err != nil {
		t.Fatalf("CanonicalPath failed: %v", err)
	}
	bfs := newBlockingReadFS(canonicalBlocked)
	cache := lsp.NewFsCache(lsp.WithBaseFS(bfs))

	clientPipe, serverPipe := net.Pipe()
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	srv := lsp.NewServer(
		lsp.WithLogger(logger),
		lsp.WithFsCache(cache),
	)

	srvCtx, srvCancel := context.WithCancel(context.Background())
	exited := make(chan struct{})
	go func() {
		defer close(exited)
		_ = srv.Serve(srvCtx, jsonrpc2.NewStream(serverPipe))
	}()

	clientStream := jsonrpc2.NewStream(clientPipe)
	t.Cleanup(func() {
		bfs.unblock()
		_ = clientStream.Close()
		srvCancel()
		_ = serverPipe.Close()
		<-exited
	})

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// Initialize server with pull capability.
	initReq := mustMarshalRaw(t, &protocol.InitializeParams{
		Capabilities: protocol.ClientCapabilities{
			TextDocument: &protocol.TextDocumentClientCapabilities{
				Diagnostic: &protocol.DiagnosticClientCapabilities{},
			},
		},
	})
	if _, err := clientStream.Write(
		ctx,
		jsonrpc2.NewCall(
			jsonrpc2.NewNumberID(1),
			protocol.MethodInitialize,
			initReq,
		),
	); err != nil {
		t.Fatalf("write initialize failed: %v", err)
	}
	initResp := readJSONRPCResponse(t, ctx, clientStream)
	if initResp.Err() != nil {
		t.Fatalf("initialize error: %v", initResp.Err())
	}
	if _, err := clientStream.Write(
		ctx,
		jsonrpc2.NewNotification(
			protocol.MethodInitialized,
			mustMarshalRaw(t, &protocol.InitializedParams{}),
		),
	); err != nil {
		t.Fatalf("write initialized failed: %v", err)
	}

	// Open a fast overlay buffer to synchronize cancel delivery without sleeps.
	barrierURI := uri.File(filepath.Join(dir, "barrier.dml"))
	if err := cache.Open(
		string(barrierURI),
		1,
		"dml 1.4;\ndevice ok;\n",
	); err != nil {
		t.Fatalf("cache.Open failed: %v", err)
	}

	// Send pull request #2 which blocks mid-flight inside ReadFile.
	blockedURI := uri.File(blockedPath)
	diagParams := mustMarshalRaw(t, &protocol.DocumentDiagnosticParams{
		TextDocument: protocol.TextDocumentIdentifier{URI: blockedURI},
	})
	if _, err := clientStream.Write(
		ctx,
		jsonrpc2.NewCall(
			jsonrpc2.NewNumberID(2),
			protocol.MethodTextDocumentDiagnostic,
			diagParams,
		),
	); err != nil {
		t.Fatalf("write diagnostic #2 failed: %v", err)
	}

	select {
	case <-bfs.readStarted:
	case <-ctx.Done():
		t.Fatalf("timed out waiting for ReadFile to start: %v", ctx.Err())
	}

	// Cancel #2, then send barrier #3 to ensure CancelHandler processed $/cancelRequest.
	if _, err := clientStream.Write(
		ctx,
		jsonrpc2.NewNotification(
			protocol.MethodCancelRequest,
			jsonrpc2.RawMessage(`{"id":2}`),
		),
	); err != nil {
		t.Fatalf("write $/cancelRequest failed: %v", err)
	}
	barrierParams := mustMarshalRaw(t, &protocol.DocumentDiagnosticParams{
		TextDocument: protocol.TextDocumentIdentifier{URI: barrierURI},
	})
	if _, err := clientStream.Write(
		ctx,
		jsonrpc2.NewCall(
			jsonrpc2.NewNumberID(3),
			protocol.MethodTextDocumentDiagnostic,
			barrierParams,
		),
	); err != nil {
		t.Fatalf("write diagnostic #3 failed: %v", err)
	}

	barrierResp := readJSONRPCResponse(t, ctx, clientStream)
	if barrierResp.ID() != jsonrpc2.NewNumberID(3) {
		t.Fatalf("expected response id 3 first, got %v", barrierResp.ID())
	}
	if barrierResp.Err() != nil {
		t.Fatalf("unexpected barrier error: %v", barrierResp.Err())
	}

	// Unblock #2 now that its context is canceled and verify wire code -32800.
	bfs.unblock()
	canceledResp := readJSONRPCResponse(t, ctx, clientStream)
	if canceledResp.ID() != jsonrpc2.NewNumberID(2) {
		t.Fatalf("expected response id 2, got %v", canceledResp.ID())
	}
	if canceledResp.Err() == nil {
		t.Fatal("expected error for canceled diagnostic request")
	}
	if !errors.Is(canceledResp.Err(), protocol.ErrRequestCancelled) {
		t.Fatalf(
			"expected errors.Is(ErrRequestCancelled), got %v",
			canceledResp.Err(),
		)
	}
	var wireErr *jsonrpc2.Error
	if !errors.As(canceledResp.Err(), &wireErr) {
		t.Fatalf("expected *jsonrpc2.Error, got %T", canceledResp.Err())
	}
	if wireErr.Code != protocol.CodeRequestCancelled {
		t.Fatalf(
			"expected JSON-RPC error code %d, got %d",
			protocol.CodeRequestCancelled,
			wireErr.Code,
		)
	}
}
