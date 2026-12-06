// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package lsp_test

import (
	"context"
	"io"
	"log/slog"
	"net"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/timoschenko/dmltools/pkg/lsp"
	"go.lsp.dev/jsonrpc2"
	"go.lsp.dev/protocol"
)

type lspTestHarness struct {
	server *lsp.Server
	client protocol.Server
	done   chan error
}

func setupLSPHarness(
	t *testing.T,
	clientHandler protocol.Client,
	opts ...lsp.Option,
) *lspTestHarness {
	t.Helper()

	clientPipe, serverPipe := net.Pipe()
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
	allOpts := append([]lsp.Option{lsp.WithLogger(logger)}, opts...)
	server := lsp.NewServer(allOpts...)

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	exited := make(chan struct{})
	go func() {
		defer close(exited)
		done <- server.Serve(ctx, jsonrpc2.NewStream(serverPipe))
	}()

	if clientHandler == nil {
		clientHandler = protocol.UnimplementedClient{}
	}
	_, _, clientDispatcher := protocol.NewClient(
		ctx,
		clientHandler,
		jsonrpc2.NewStream(clientPipe),
	)

	t.Cleanup(func() {
		shutCtx, shutCancel := context.WithTimeout(
			context.Background(),
			2*time.Second,
		)
		defer shutCancel()
		_ = clientDispatcher.Shutdown(shutCtx)
		_ = clientDispatcher.Exit(shutCtx)
		_ = clientPipe.Close()
		select {
		case <-exited:
			cancel()
			_ = serverPipe.Close()
		case <-time.After(2 * time.Second):
			cancel()
			_ = serverPipe.Close()
			<-exited
		}
	})

	return &lspTestHarness{
		server: server,
		client: clientDispatcher,
		done:   done,
	}
}

func asLocations(t *testing.T, res any) protocol.LocationSlice {
	t.Helper()
	if res == nil {
		return nil
	}
	locs, ok := res.(protocol.LocationSlice)
	if !ok {
		t.Fatalf("unexpected location result type %T (%+v)", res, res)
		return nil
	}
	return locs
}

func writeTestFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		t.Fatalf("MkdirAll(%q): %v", path, err)
	}
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatalf("WriteFile(%q): %v", path, err)
	}
}
