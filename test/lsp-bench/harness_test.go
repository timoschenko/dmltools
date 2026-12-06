// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package lspbench_test

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/timoschenko/dmltools/pkg/dmlast"
	"github.com/timoschenko/dmltools/pkg/lsp"
	"go.lsp.dev/jsonrpc2"
	"go.lsp.dev/protocol"
	"go.lsp.dev/uri"
)

type benchHarness struct {
	vfs    *embedVFS
	server *lsp.Server
	client protocol.Server
}

func newBenchHarness(t *testing.T) *benchHarness {
	t.Helper()

	vfs := newEmbedVFS(t)
	wsPath := mustCanonPath(t, virtualWorkspaceRoot)
	wsURI := uri.File(wsPath)

	logOut := io.Discard
	if testing.Verbose() {
		logOut = os.Stderr
	}
	logger := slog.New(
		slog.NewTextHandler(
			logOut,
			&slog.HandlerOptions{Level: slog.LevelDebug},
		),
	)

	fsCache := lsp.NewFsCache(lsp.WithBaseFS(vfs))
	server := lsp.NewServer(
		lsp.WithLogger(logger),
		lsp.WithFsCache(fsCache),
		lsp.WithWorkspaceRoot(string(wsURI)),
	)

	clientPipe, serverPipe := net.Pipe()
	ctx, cancel := context.WithCancel(context.Background())

	done := make(chan error, 1)
	go func() {
		done <- server.Serve(ctx, jsonrpc2.NewStream(serverPipe))
	}()

	_, _, client := protocol.NewClient(
		ctx,
		protocol.UnimplementedClient{},
		jsonrpc2.NewStream(clientPipe),
	)

	initOpts, err := json.Marshal(map[string]any{
		"dmlsp": map[string]any{
			"include": map[string][]string{
				"*": {
					mustCanonPath(t, virtualSimicsDMLRoot),
					mustCanonPath(t, virtualSharedRoot),
				},
				"devices/**": {
					mustCanonPath(t, virtualLibsRoot),
				},
			},
		},
	})
	if err != nil {
		cancel()
		t.Fatalf("marshal initializationOptions: %v", err)
	}

	initCtx, initCancel := context.WithTimeout(ctx, 5*time.Second)
	defer initCancel()

	_, err = client.Initialize(initCtx, &protocol.InitializeParams{
		ClientInfo: protocol.ClientInfo{
			Name:    "lsp-bench",
			Version: protocol.NewOptional("1.0.0"),
		},
		WorkspaceFolders: protocol.NewNullable([]protocol.WorkspaceFolder{
			{URI: wsURI, Name: "workspace"},
		}),
		InitializationOptions: json.RawMessage(initOpts),
	})
	if err != nil {
		cancel()
		t.Fatalf("Initialize failed: %v", err)
	}
	if err := client.Initialized(
		initCtx,
		&protocol.InitializedParams{},
	); err != nil {
		cancel()
		t.Fatalf("Initialized failed: %v", err)
	}

	h := &benchHarness{
		vfs:    vfs,
		server: server,
		client: client,
	}

	t.Cleanup(func() {
		shutCtx, shutCancel := context.WithTimeout(
			context.Background(),
			2*time.Second,
		)
		defer shutCancel()
		_ = client.Shutdown(shutCtx)
		_ = client.Exit(shutCtx)
		_ = clientPipe.Close()
		select {
		case serveErr := <-done:
			cancel()
			_ = serverPipe.Close()
			if serveErr != nil && !errors.Is(serveErr, io.EOF) &&
				!errors.Is(serveErr, context.Canceled) {
				t.Errorf("server exited with error: %v", serveErr)
			}
		case <-time.After(2 * time.Second):
			cancel()
			_ = serverPipe.Close()
			t.Error("timed out waiting for server exit")
		}
	})

	return h
}

func (h *benchHarness) uriFor(t *testing.T, virtPath string) uri.URI {
	t.Helper()
	return uri.File(mustCanonPath(t, virtPath))
}

func (h *benchHarness) openVirtualFile(
	t *testing.T,
	ctx context.Context,
	virtPath string,
) uri.URI {
	t.Helper()
	docURI := h.uriFor(t, virtPath)
	content := h.vfs.contentFor(t, virtPath)
	err := h.client.DidOpen(ctx, &protocol.DidOpenTextDocumentParams{
		TextDocument: protocol.TextDocumentItem{
			URI:        docURI,
			LanguageID: "dml",
			Version:    1,
			Text:       content,
		},
	})
	if err != nil {
		t.Fatalf("DidOpen(%s) failed: %v", virtPath, err)
	}

	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if h.server.FsCache().HasOverlay(string(docURI)) {
			return docURI
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatalf("timed out waiting for overlay %s", virtPath)
	return docURI
}

func posAt(
	t *testing.T,
	content string,
	lineAnchor string,
	token string,
) protocol.Position {
	t.Helper()
	lines := strings.Split(content, "\n")
	matchedIdx := -1
	for i, line := range lines {
		if strings.Contains(line, lineAnchor) {
			if matchedIdx >= 0 {
				t.Fatalf(
					"anchor %q matched multiple lines (%d and %d)",
					lineAnchor,
					matchedIdx,
					i,
				)
			}
			matchedIdx = i
		}
	}
	if matchedIdx < 0 {
		t.Fatalf("anchor %q not found", lineAnchor)
	}

	line := lines[matchedIdx]
	byteCol := strings.Index(line, token)
	if byteCol < 0 {
		t.Fatalf("token %q not found on anchor line %q", token, line)
	}
	return protocol.Position{
		Line:      uint32(matchedIdx),
		Character: dmlast.UTF16Len(line[:byteCol]),
	}
}

func (h *benchHarness) posInVirtualFile(
	t *testing.T,
	virtPath string,
	lineAnchor string,
	token string,
) protocol.Position {
	t.Helper()
	return posAt(t, h.vfs.contentFor(t, virtPath), lineAnchor, token)
}

func (h *benchHarness) assertLocationAt(
	t *testing.T,
	locs protocol.LocationSlice,
	virtPath string,
	lineAnchor string,
	token string,
) {
	t.Helper()
	wantURI := h.uriFor(t, virtPath)
	wantPos := h.posInVirtualFile(t, virtPath, lineAnchor, token)
	for _, loc := range locs {
		if loc.URI == wantURI && loc.Range.Start == wantPos {
			return
		}
	}
	t.Fatalf(
		"expected location %s@%d:%d (anchor %q, token %q), got %+v",
		wantURI,
		wantPos.Line,
		wantPos.Character,
		lineAnchor,
		token,
		locs,
	)
}

func (h *benchHarness) definitionAtPos(
	t *testing.T,
	ctx context.Context,
	virtPath string,
	pos protocol.Position,
) protocol.LocationSlice {
	t.Helper()
	res, err := h.client.Definition(ctx, &protocol.DefinitionParams{
		TextDocument: protocol.TextDocumentIdentifier{
			URI: h.uriFor(t, virtPath),
		},
		Position: pos,
	})
	if err != nil {
		t.Fatalf("Definition(%s@%d:%d) failed: %v",
			virtPath, pos.Line, pos.Character, err)
	}
	locs, ok := res.(protocol.LocationSlice)
	if !ok {
		t.Fatalf("expected protocol.LocationSlice, got %T (%+v)", res, res)
	}
	return locs
}

func (h *benchHarness) definitionAt(
	t *testing.T,
	ctx context.Context,
	virtPath string,
	lineAnchor string,
	token string,
) protocol.LocationSlice {
	t.Helper()
	pos := h.posInVirtualFile(t, virtPath, lineAnchor, token)
	return h.definitionAtPos(t, ctx, virtPath, pos)
}
