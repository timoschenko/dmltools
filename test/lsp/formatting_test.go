// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package lsp_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/timoschenko/dmltools/pkg/lsp"
	"github.com/timoschenko/dmltools/pkg/printer"
	"go.lsp.dev/protocol"
	"go.lsp.dev/uri"
)

type formattingTestClient struct {
	protocol.UnimplementedClient
	mu              sync.Mutex
	pullSections    []protocol.LSPAny
	pullErr         error
	registrations   []protocol.RegistrationParams
	unregistrations []protocol.UnregistrationParams
	regCh           chan string
	messages        []protocol.ShowMessageParams
}

func newFormattingTestClient() *formattingTestClient {
	return &formattingTestClient{
		regCh: make(chan string, 16),
	}
}

func (c *formattingTestClient) setPullResponse(
	sections []protocol.LSPAny,
	err error,
) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.pullSections = sections
	c.pullErr = err
}

func (c *formattingTestClient) Configuration(
	_ context.Context,
	_ *protocol.ConfigurationParams,
) ([]protocol.LSPAny, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.pullErr != nil {
		return nil, c.pullErr
	}
	out := make([]protocol.LSPAny, len(c.pullSections))
	copy(out, c.pullSections)
	return out, nil
}

func (c *formattingTestClient) ShowMessage(
	_ context.Context,
	params *protocol.ShowMessageParams,
) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if params != nil {
		c.messages = append(c.messages, *params)
	}
	return nil
}

func (c *formattingTestClient) RegisterCapability(
	_ context.Context,
	params *protocol.RegistrationParams,
) error {
	c.mu.Lock()
	if params != nil {
		c.registrations = append(c.registrations, *params)
	}
	c.mu.Unlock()
	select {
	case c.regCh <- "register":
	default:
	}
	return nil
}

func (c *formattingTestClient) UnregisterCapability(
	_ context.Context,
	params *protocol.UnregistrationParams,
) error {
	c.mu.Lock()
	if params != nil {
		c.unregistrations = append(c.unregistrations, *params)
	}
	c.mu.Unlock()
	select {
	case c.regCh <- "unregister":
	default:
	}
	return nil
}

func (c *formattingTestClient) counts() (regCount, unregCount int) {
	c.mu.Lock()
	defer c.mu.Unlock()
	return len(c.registrations), len(c.unregistrations)
}

func (c *formattingTestClient) lastRegistration() protocol.RegistrationParams {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.registrations[len(c.registrations)-1]
}

func (c *formattingTestClient) lastUnregistration() protocol.UnregistrationParams {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.unregistrations[len(c.unregistrations)-1]
}

func (c *formattingTestClient) waitRegEvent(
	t *testing.T,
	want string,
) {
	t.Helper()
	select {
	case got := <-c.regCh:
		if got != want {
			t.Fatalf("got registration event %q, want %q", got, want)
		}
	case <-time.After(2 * time.Second):
		t.Fatalf("timed out waiting for %q event", want)
	}
}

func (c *formattingTestClient) waitMessageCount(
	t *testing.T,
	want int,
) {
	t.Helper()
	waitFor(t, 2*time.Second, func() bool {
		c.mu.Lock()
		defer c.mu.Unlock()
		return len(c.messages) >= want
	})
}

func posLessOrEqual(a, b protocol.Position) bool {
	if a.Line != b.Line {
		return a.Line < b.Line
	}
	return a.Character <= b.Character
}

func applyEditsToEntry(
	t *testing.T,
	content string,
	edits []protocol.TextEdit,
) string {
	t.Helper()
	for i := 1; i < len(edits); i++ {
		if !posLessOrEqual(edits[i-1].Range.End, edits[i].Range.Start) {
			t.Fatalf(
				"edits must be sorted and non-overlapping: edit[%d].End=%+v > edit[%d].Start=%+v",
				i-1,
				edits[i-1].Range.End,
				i,
				edits[i].Range.Start,
			)
		}
	}

	entry := &lsp.FileEntry{Path: "test.dml"}
	entry.SetContent(content)
	for _, edit := range slices.Backward(edits) {
		if err := entry.ApplyEdit(edit.Range, edit.NewText); err != nil {
			t.Fatalf("ApplyEdit(%+v) failed: %v", edit.Range, err)
		}
	}
	return entry.Content
}

func initFormattingHarness(
	t *testing.T,
	dynamicReg bool,
	supportConfigPull bool,
	initOpts any,
	pullSections []protocol.LSPAny,
) (*lspTestHarness, *formattingTestClient, *protocol.InitializeResult) {
	t.Helper()

	mock := newFormattingTestClient()
	if len(pullSections) > 0 {
		mock.setPullResponse(pullSections, nil)
	}

	h := setupLSPHarness(t, mock)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	var rawInitOpts protocol.LSPAny
	if initOpts != nil {
		b, err := json.Marshal(initOpts)
		if err != nil {
			t.Fatalf("json.Marshal(initOpts): %v", err)
		}
		rawInitOpts = protocol.LSPAny(b)
	}

	ws := t.TempDir()
	params := &protocol.InitializeParams{
		WorkspaceFolders: protocol.NewNullable([]protocol.WorkspaceFolder{
			{URI: uri.File(ws), Name: "ws"},
		}),
		InitializationOptions: rawInitOpts,
		Capabilities: protocol.ClientCapabilities{
			TextDocument: &protocol.TextDocumentClientCapabilities{
				Formatting: &protocol.DocumentFormattingClientCapabilities{
					DynamicRegistration: &dynamicReg,
				},
			},
			Workspace: &protocol.WorkspaceClientCapabilities{
				Configuration: &supportConfigPull,
			},
		},
	}

	res, err := h.client.Initialize(ctx, params)
	if err != nil {
		t.Fatalf("Initialize failed: %v", err)
	}
	if err := h.client.Initialized(
		ctx,
		&protocol.InitializedParams{},
	); err != nil {
		t.Fatalf("Initialized failed: %v", err)
	}

	return h, mock, res
}

func sendFormatSettings(
	t *testing.T,
	client protocol.Server,
	settings any,
) {
	t.Helper()
	raw, err := json.Marshal(settings)
	if err != nil {
		t.Fatalf("json.Marshal: %v", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := client.DidChangeConfiguration(
		ctx,
		&protocol.DidChangeConfigurationParams{
			Settings: protocol.LSPAny(raw),
		},
	); err != nil {
		t.Fatalf("DidChangeConfiguration failed: %v", err)
	}
}

func defaultFmtOpts() protocol.FormattingOptions {
	return protocol.FormattingOptions{
		TabSize:      4,
		InsertSpaces: true,
	}
}

func TestFormatting_StaticFallbackAndEnableGuard(t *testing.T) {
	h, mock, res := initFormattingHarness(t, false, false, nil, nil)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	b, ok := res.Capabilities.DocumentFormattingProvider.(protocol.Boolean)
	if !ok || !bool(b) {
		t.Fatalf(
			"expected static DocumentFormattingProvider=true, got %#v",
			res.Capabilities.DocumentFormattingProvider,
		)
	}
	regCount, unregCount := mock.counts()
	if regCount != 0 || unregCount != 0 {
		t.Fatalf(
			"expected no dynamic registrations, got reg=%d unreg=%d",
			regCount,
			unregCount,
		)
	}

	docURI := uri.File(filepath.Join(t.TempDir(), "dev.dml"))
	unformatted := "dml   1.4;\ndevice   dev;\n"
	if err := h.client.DidOpen(ctx, &protocol.DidOpenTextDocumentParams{
		TextDocument: protocol.TextDocumentItem{
			URI:        docURI,
			LanguageID: "dml",
			Version:    1,
			Text:       unformatted,
		},
	}); err != nil {
		t.Fatalf("DidOpen failed: %v", err)
	}
	waitFor(t, 2*time.Second, func() bool {
		_, ok := h.server.FsCache().Get(string(docURI))
		return ok
	})

	// Disabled by default -> returns nil.
	edits, err := h.client.Formatting(ctx, &protocol.DocumentFormattingParams{
		TextDocument: protocol.TextDocumentIdentifier{URI: docURI},
		Options:      defaultFmtOpts(),
	})
	if err != nil {
		t.Fatalf("Formatting while disabled failed: %v", err)
	}
	if len(edits) != 0 {
		t.Fatalf("expected no edits while disabled, got %+v", edits)
	}

	// Enable formatting via DidChangeConfiguration.
	sendFormatSettings(t, h.client, map[string]any{
		"dmlsp": map[string]any{
			"format": map[string]any{"enable": true},
		},
	})
	waitFor(t, 2*time.Second, func() bool {
		return h.server.Config().Format().Enable
	})

	edits, err = h.client.Formatting(ctx, &protocol.DocumentFormattingParams{
		TextDocument: protocol.TextDocumentIdentifier{URI: docURI},
		Options:      defaultFmtOpts(),
	})
	if err != nil {
		t.Fatalf("Formatting while enabled failed: %v", err)
	}
	if len(edits) != 1 {
		t.Fatalf("expected 1 TextEdit, got %d (%+v)", len(edits), edits)
	}
	got := applyEditsToEntry(t, unformatted, edits)
	want := "dml 1.4;\ndevice dev;\n"
	if got != want {
		t.Fatalf("formatted content = %q, want %q", got, want)
	}
}

func TestFormatting_DynamicRegistrationLifecycle(t *testing.T) {
	t.Run(
		"DefaultDisabled_ThenToggleViaDidChangeConfiguration",
		func(t *testing.T) {
			h, mock, res := initFormattingHarness(t, true, false, nil, nil)
			if res.Capabilities.DocumentFormattingProvider != nil {
				t.Fatalf(
					"expected nil static DocumentFormattingProvider, got %#v",
					res.Capabilities.DocumentFormattingProvider,
				)
			}

			// false -> true: registers once.
			sendFormatSettings(t, h.client, map[string]any{
				"dmlsp": map[string]any{
					"format": map[string]any{"enable": true},
				},
			})
			mock.waitRegEvent(t, "register")
			reg, unreg := mock.counts()
			if reg != 1 || unreg != 0 {
				t.Fatalf(
					"after enable: got reg=%d unreg=%d, want 1/0",
					reg,
					unreg,
				)
			}
			lastReg := mock.lastRegistration()
			if len(lastReg.Registrations) != 1 ||
				lastReg.Registrations[0].ID != "dmlsp-formatting" ||
				lastReg.Registrations[0].Method !=
					protocol.MethodTextDocumentFormatting {
				t.Fatalf("unexpected registration payload: %+v", lastReg)
			}
			var regOpts protocol.DocumentFormattingRegistrationOptions
			if err := json.Unmarshal(
				lastReg.Registrations[0].RegisterOptions,
				&regOpts,
			); err != nil {
				t.Fatalf(
					"RegisterOptions unmarshal failed (%q): %v",
					string(lastReg.Registrations[0].RegisterOptions),
					err,
				)
			}
			if string(
				lastReg.Registrations[0].RegisterOptions,
			) != `{"documentSelector":null}` ||
				regOpts.DocumentSelector != nil {
				t.Fatalf(
					"unexpected RegisterOptions: %s",
					string(lastReg.Registrations[0].RegisterOptions),
				)
			}

			// true -> true (changing lineLength): no duplicate register.
			sendFormatSettings(t, h.client, map[string]any{
				"dmlsp": map[string]any{
					"format": map[string]any{
						"enable":     true,
						"lineLength": 80,
					},
				},
			})
			waitFor(t, 2*time.Second, func() bool {
				return h.server.Config().Format().LineLength == 80
			})
			reg, unreg = mock.counts()
			if reg != 1 || unreg != 0 {
				t.Fatalf(
					"after lineLength change: got %d/%d, want 1/0",
					reg,
					unreg,
				)
			}

			// Invalid config preserves active registration without
			// unregistering.
			sendFormatSettings(t, h.client, map[string]any{
				"dmlsp": map[string]any{
					"format": map[string]any{"lineLength": 0},
				},
			})
			mock.waitMessageCount(t, 1)
			reg, unreg = mock.counts()
			if reg != 1 || unreg != 0 {
				t.Fatalf(
					"after invalid config: got %d/%d, want 1/0",
					reg,
					unreg,
				)
			}

			// true -> false: unregisters once.
			sendFormatSettings(t, h.client, map[string]any{
				"dmlsp": map[string]any{
					"format": map[string]any{"enable": false},
				},
			})
			mock.waitRegEvent(t, "unregister")
			reg, unreg = mock.counts()
			if reg != 1 || unreg != 1 {
				t.Fatalf("after disable: got %d/%d, want 1/1", reg, unreg)
			}
			lastUnreg := mock.lastUnregistration()
			if len(lastUnreg.Unregisterations) != 1 ||
				lastUnreg.Unregisterations[0].ID != "dmlsp-formatting" ||
				lastUnreg.Unregisterations[0].Method !=
					protocol.MethodTextDocumentFormatting {
				t.Fatalf("unexpected unregistration payload: %+v", lastUnreg)
			}
		},
	)

	t.Run("InitializationOptions_RegistersOnInitialized", func(t *testing.T) {
		initOpts := map[string]any{
			"dmlsp": map[string]any{
				"format": map[string]any{"enable": true},
			},
		}
		_, mock, res := initFormattingHarness(t, true, false, initOpts, nil)
		if res.Capabilities.DocumentFormattingProvider != nil {
			t.Fatalf(
				"expected nil static provider, got %#v",
				res.Capabilities.DocumentFormattingProvider,
			)
		}
		mock.waitRegEvent(t, "register")
		reg, unreg := mock.counts()
		if reg != 1 || unreg != 0 {
			t.Fatalf("expected 1/0 after Initialized, got %d/%d", reg, unreg)
		}
	})

	t.Run("PulledConfiguration_RegistersOnInitialized", func(t *testing.T) {
		section, err := json.Marshal(map[string]any{
			"format": map[string]any{"enable": true},
		})
		if err != nil {
			t.Fatalf("json.Marshal: %v", err)
		}
		_, mock, _ := initFormattingHarness(
			t,
			true,
			true,
			nil,
			[]protocol.LSPAny{protocol.LSPAny(section)},
		)
		mock.waitRegEvent(t, "register")
		reg, unreg := mock.counts()
		if reg != 1 || unreg != 0 {
			t.Fatalf("expected 1/0 after config pull, got %d/%d", reg, unreg)
		}
	})

	t.Run(
		"DidChangeConfigurationBeforeInitialized_DefersRegistration",
		func(t *testing.T) {
			mock := newFormattingTestClient()
			h := setupLSPHarness(t, mock)
			ctx, cancel := context.WithTimeout(
				context.Background(),
				5*time.Second,
			)
			defer cancel()

			dyn := true
			ws := t.TempDir()
			if _, err := h.client.Initialize(ctx, &protocol.InitializeParams{
				WorkspaceFolders: protocol.NewNullable(
					[]protocol.WorkspaceFolder{{URI: uri.File(ws), Name: "ws"}},
				),
				Capabilities: protocol.ClientCapabilities{
					TextDocument: &protocol.TextDocumentClientCapabilities{
						Formatting: &protocol.DocumentFormattingClientCapabilities{
							DynamicRegistration: &dyn,
						},
					},
				},
			}); err != nil {
				t.Fatalf("Initialize failed: %v", err)
			}

			sendFormatSettings(t, h.client, map[string]any{
				"dmlsp": map[string]any{
					"format": map[string]any{"enable": true},
				},
			})
			waitFor(t, 2*time.Second, func() bool {
				return h.server.Config().Format().Enable
			})

			reg, unreg := mock.counts()
			if reg != 0 || unreg != 0 {
				t.Fatalf(
					"expected no registration before Initialized, got %d/%d",
					reg,
					unreg,
				)
			}

			if err := h.client.Initialized(
				ctx,
				&protocol.InitializedParams{},
			); err != nil {
				t.Fatalf("Initialized failed: %v", err)
			}
			mock.waitRegEvent(t, "register")
			reg, unreg = mock.counts()
			if reg != 1 || unreg != 0 {
				t.Fatalf(
					"expected 1/0 after Initialized, got %d/%d",
					reg,
					unreg,
				)
			}
		},
	)
}

func TestFormatting_BehaviorAndEdgeCases(t *testing.T) {
	initOpts := map[string]any{
		"dmlsp": map[string]any{
			"format": map[string]any{"enable": true},
		},
	}
	h, _, _ := initFormattingHarness(t, false, false, initOpts, nil)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	dir := t.TempDir()
	openDoc := func(name, content string) uri.URI {
		u := uri.File(filepath.Join(dir, name))
		if err := h.client.DidOpen(ctx, &protocol.DidOpenTextDocumentParams{
			TextDocument: protocol.TextDocumentItem{
				URI:        u,
				LanguageID: "dml",
				Version:    1,
				Text:       content,
			},
		}); err != nil {
			t.Fatalf("DidOpen(%s): %v", name, err)
		}
		waitFor(t, 2*time.Second, func() bool {
			_, ok := h.server.FsCache().Get(string(u))
			return ok
		})
		return u
	}

	t.Run("IdempotentSecondPass", func(t *testing.T) {
		src := "dml 1.4;\ndevice dev;\nbank b {\nmethod m() { return; }\n}\n"
		u := openDoc("idem.dml", src)

		edits, err := h.client.Formatting(
			ctx,
			&protocol.DocumentFormattingParams{
				TextDocument: protocol.TextDocumentIdentifier{URI: u},
				Options:      defaultFmtOpts(),
			},
		)
		if err != nil {
			t.Fatalf("Formatting failed: %v", err)
		}
		if len(edits) == 0 {
			t.Fatalf("expected non-empty edits, got 0")
		}
		formatted := applyEditsToEntry(t, src, edits)

		if err := h.client.DidChange(
			ctx,
			&protocol.DidChangeTextDocumentParams{
				TextDocument: protocol.VersionedTextDocumentIdentifier{
					TextDocumentIdentifier: protocol.TextDocumentIdentifier{
						URI: u,
					},
					Version: 2,
				},
				ContentChanges: []protocol.TextDocumentContentChangeEvent{
					&protocol.TextDocumentContentChangeWholeDocument{
						Text: formatted,
					},
				},
			},
		); err != nil {
			t.Fatalf("DidChange failed: %v", err)
		}

		waitFor(t, 2*time.Second, func() bool {
			entry, ok := h.server.FsCache().Get(string(u))
			return ok && entry.Version == 2
		})

		edits2, err := h.client.Formatting(
			ctx,
			&protocol.DocumentFormattingParams{
				TextDocument: protocol.TextDocumentIdentifier{URI: u},
				Options:      defaultFmtOpts(),
			},
		)
		if err != nil {
			t.Fatalf("second Formatting failed: %v", err)
		}
		if len(edits2) != 0 {
			t.Fatalf("expected nil edits on second pass, got %+v", edits2)
		}
	})

	t.Run("EmptyFile", func(t *testing.T) {
		u := openDoc("empty.dml", "")
		edits, err := h.client.Formatting(
			ctx,
			&protocol.DocumentFormattingParams{
				TextDocument: protocol.TextDocumentIdentifier{URI: u},
				Options:      defaultFmtOpts(),
			},
		)
		if err != nil || len(edits) != 0 {
			t.Fatalf(
				"expected (nil, nil) for empty file, got (%+v, %v)",
				edits,
				err,
			)
		}
	})

	t.Run("SyntaxErrorAndDML12_SilentNoOp", func(t *testing.T) {
		for _, tc := range []struct {
			name string
			code string
		}{
			{"syntax_err.dml", "dml 1.4;\nbad !!! syntax;\n"},
			{"dml12.dml", "dml 1.2;\ndevice legacy;\n"},
		} {
			u := openDoc(tc.name, tc.code)
			edits, err := h.client.Formatting(
				ctx,
				&protocol.DocumentFormattingParams{
					TextDocument: protocol.TextDocumentIdentifier{URI: u},
					Options:      defaultFmtOpts(),
				},
			)
			if err != nil || len(edits) != 0 {
				t.Fatalf(
					"%s: expected (nil, nil), got (%+v, %v)",
					tc.name,
					edits,
					err,
				)
			}
		}
	})

	t.Run("TabSizeAndFallback", func(t *testing.T) {
		src := "dml 1.4;\ndevice dev;\nbank b {\nmethod m() {\nreturn;\n}\n}\n"
		u := openDoc("tabs.dml", src)

		edits2, err := h.client.Formatting(
			ctx,
			&protocol.DocumentFormattingParams{
				TextDocument: protocol.TextDocumentIdentifier{URI: u},
				Options: protocol.FormattingOptions{
					TabSize:      2,
					InsertSpaces: true,
				},
			},
		)
		if err != nil {
			t.Fatalf("TabSize=2 failed: %v", err)
		}
		got2 := applyEditsToEntry(t, src, edits2)
		want2 := "dml 1.4;\ndevice dev;\n\n\nbank b {\n" +
			"  method m() {\n    return;\n  }\n}\n"
		if got2 != want2 {
			t.Fatalf("TabSize=2:\ngot:\n%s\nwant:\n%s", got2, want2)
		}

		// TabSize=0 falls back to default 4 spaces.
		edits0, err := h.client.Formatting(
			ctx,
			&protocol.DocumentFormattingParams{
				TextDocument: protocol.TextDocumentIdentifier{URI: u},
				Options: protocol.FormattingOptions{
					TabSize:      0,
					InsertSpaces: true,
				},
			},
		)
		if err != nil {
			t.Fatalf("TabSize=0 failed: %v", err)
		}
		got0 := applyEditsToEntry(t, src, edits0)
		want0 := "dml 1.4;\ndevice dev;\n\n\nbank b {\n" +
			"    method m() {\n        return;\n    }\n}\n"
		if got0 != want0 {
			t.Fatalf("TabSize=0:\ngot:\n%s\nwant:\n%s", got0, want0)
		}
	})

	t.Run("CRLFAndUTF16SurrogatePairEOF", func(t *testing.T) {
		// Last line has no trailing newline and contains a non-BMP emoji
		// (2 UTF-16 code units).
		src := "dml 1.4;\r\ndevice   dev;\r\nparam x = 1; // 😀"
		u := openDoc("utf16.dml", src)

		edits, err := h.client.Formatting(
			ctx,
			&protocol.DocumentFormattingParams{
				TextDocument: protocol.TextDocumentIdentifier{URI: u},
				Options:      defaultFmtOpts(),
			},
		)
		if err != nil {
			t.Fatalf("Formatting failed: %v", err)
		}
		if len(edits) != 1 {
			t.Fatalf("expected 1 edit, got %d", len(edits))
		}
		// "param x = 1; // " (16) + "😀" (2 UTF-16 units) = character 18.
		wantEnd := protocol.Position{Line: 2, Character: 18}
		if edits[0].Range.End != wantEnd {
			t.Fatalf(
				"End position = %+v, want %+v",
				edits[0].Range.End,
				wantEnd,
			)
		}
		got := applyEditsToEntry(t, src, edits)
		want := "dml 1.4;\ndevice dev;\n\n\nparam x = 1; // 😀\n"
		if got != want {
			t.Fatalf("got %q, want %q", got, want)
		}
	})

	t.Run("DiskFallback_OverlayOverride_Nonexistent", func(t *testing.T) {
		diskPath := filepath.Join(dir, "on_disk.dml")
		diskSrc := "dml   1.4;\ndevice   disk_dev;\n"
		writeTestFile(t, diskPath, diskSrc)
		diskURI := uri.File(diskPath)

		// Unopened disk file formats from disk.
		edits, err := h.client.Formatting(
			ctx,
			&protocol.DocumentFormattingParams{
				TextDocument: protocol.TextDocumentIdentifier{URI: diskURI},
				Options:      defaultFmtOpts(),
			},
		)
		if err != nil || len(edits) != 1 {
			t.Fatalf("disk Formatting = (%+v, %v)", edits, err)
		}
		gotDisk := applyEditsToEntry(t, diskSrc, edits)
		if gotDisk != "dml 1.4;\ndevice disk_dev;\n" {
			t.Fatalf("disk formatted = %q", gotDisk)
		}

		// Open overlay overrides disk content.
		overlaySrc := "dml   1.4;\ndevice   overlay_dev;\n"
		openDoc("on_disk.dml", overlaySrc)
		editsOverlay, err := h.client.Formatting(
			ctx,
			&protocol.DocumentFormattingParams{
				TextDocument: protocol.TextDocumentIdentifier{URI: diskURI},
				Options:      defaultFmtOpts(),
			},
		)
		if err != nil || len(editsOverlay) != 1 {
			t.Fatalf("overlay Formatting = (%+v, %v)", editsOverlay, err)
		}
		gotOverlay := applyEditsToEntry(t, overlaySrc, editsOverlay)
		if gotOverlay != "dml 1.4;\ndevice overlay_dev;\n" {
			t.Fatalf("overlay formatted = %q", gotOverlay)
		}

		// Nonexistent unopened file returns an error.
		missingURI := uri.File(filepath.Join(dir, "does_not_exist.dml"))
		_, err = h.client.Formatting(
			ctx,
			&protocol.DocumentFormattingParams{
				TextDocument: protocol.TextDocumentIdentifier{URI: missingURI},
				Options:      defaultFmtOpts(),
			},
		)
		if err == nil {
			t.Fatalf("expected error for nonexistent unopened file")
		}
	})

	t.Run("LineLengthAndFastMode", func(t *testing.T) {
		t.Cleanup(func() {
			sendFormatSettings(t, h.client, map[string]any{
				"dmlsp": map[string]any{
					"format": map[string]any{
						"enable":     true,
						"lineLength": printer.DefaultLineCap,
						"fast":       false,
					},
				},
			})
			waitFor(t, 2*time.Second, func() bool {
				f := h.server.Config().Format()
				return f.Enable &&
					f.LineLength == printer.DefaultLineCap &&
					!f.Fast
			})
		})

		src := "dml 1.4;\n\ndevice dev;\n\n" +
			"method foo(int alpha, int beta, int gamma) {\n}\n"
		u := openDoc("linecap.dml", src)

		sendFormatSettings(t, h.client, map[string]any{
			"dmlsp": map[string]any{
				"format": map[string]any{
					"enable":     true,
					"lineLength": 25,
					"fast":       true,
				},
			},
		})
		waitFor(t, 2*time.Second, func() bool {
			f := h.server.Config().Format()
			return f.LineLength == 25 && f.Fast
		})

		edits, err := h.client.Formatting(
			ctx,
			&protocol.DocumentFormattingParams{
				TextDocument: protocol.TextDocumentIdentifier{URI: u},
				Options:      defaultFmtOpts(),
			},
		)
		if err != nil {
			t.Fatalf("Formatting(lineLength=25, fast=true) failed: %v", err)
		}
		if len(edits) == 0 {
			t.Fatalf("expected non-empty edits for lineLength=25, got 0")
		}
		formatted := applyEditsToEntry(t, src, edits)
		if !strings.Contains(formatted, "\n    int alpha,") {
			t.Fatalf("expected wrapped args, got:\n%s", formatted)
		}
	})

	t.Run("PartialEdits_SingleLineInMultiLineFile", func(t *testing.T) {
		src := "dml 1.4;\n\ndevice dev;\n\n\nbank b {\n" +
			"    param a = 1;\n    param   x = 1;\n}\n"
		u := openDoc("single_line.dml", src)

		edits, err := h.client.Formatting(
			ctx,
			&protocol.DocumentFormattingParams{
				TextDocument: protocol.TextDocumentIdentifier{URI: u},
				Options:      defaultFmtOpts(),
			},
		)
		if err != nil {
			t.Fatalf("Formatting failed: %v", err)
		}
		if len(edits) != 1 {
			t.Fatalf("expected 1 partial edit, got %d (%+v)", len(edits), edits)
		}
		if printer.DiffEnabled {
			wantRange := protocol.Range{
				Start: protocol.Position{Line: 7, Character: 0},
				End:   protocol.Position{Line: 8, Character: 0},
			}
			if edits[0].Range != wantRange {
				t.Fatalf(
					"edit range = %+v, want %+v",
					edits[0].Range,
					wantRange,
				)
			}
			if edits[0].NewText != "    param x = 1;\n" {
				t.Fatalf(
					"edit NewText = %q, want %q",
					edits[0].NewText,
					"    param x = 1;\n",
				)
			}
		} else if edits[0].Range.Start != (protocol.Position{}) {
			t.Fatalf(
				"nodiff: expected full-doc start {0, 0}, got %+v",
				edits[0].Range.Start,
			)
		}
		got := applyEditsToEntry(t, src, edits)
		want := "dml 1.4;\n\ndevice dev;\n\n\nbank b {\n" +
			"    param a = 1;\n    param x = 1;\n}\n"
		if got != want {
			t.Fatalf("got:\n%s\nwant:\n%s", got, want)
		}
	})

	t.Run("PartialEdits_MultipleDisjointHunks", func(t *testing.T) {
		src := "dml   1.4;\n\ndevice dev;\n\n\nbank b {\n" +
			"    param a = 1;\n" +
			"    param b = 2;\n" +
			"    param c = 3;\n" +
			"    param   y = 2;\n}\n"
		u := openDoc("disjoint.dml", src)

		edits, err := h.client.Formatting(
			ctx,
			&protocol.DocumentFormattingParams{
				TextDocument: protocol.TextDocumentIdentifier{URI: u},
				Options:      defaultFmtOpts(),
			},
		)
		if err != nil {
			t.Fatalf("Formatting failed: %v", err)
		}
		if printer.DiffEnabled {
			if len(edits) != 2 {
				t.Fatalf(
					"expected 2 disjoint edits, got %d (%+v)",
					len(edits),
					edits,
				)
			}
			if edits[0].Range != (protocol.Range{
				Start: protocol.Position{Line: 0, Character: 0},
				End:   protocol.Position{Line: 1, Character: 0},
			}) {
				t.Fatalf("first edit range = %+v", edits[0].Range)
			}
			if edits[1].Range != (protocol.Range{
				Start: protocol.Position{Line: 9, Character: 0},
				End:   protocol.Position{Line: 10, Character: 0},
			}) {
				t.Fatalf("second edit range = %+v", edits[1].Range)
			}
		} else if len(edits) != 1 ||
			edits[0].Range.Start != (protocol.Position{}) {
			t.Fatalf("nodiff: expected 1 full-doc edit, got %+v", edits)
		}
		got := applyEditsToEntry(t, src, edits)
		want := "dml 1.4;\n\ndevice dev;\n\n\nbank b {\n" +
			"    param a = 1;\n" +
			"    param b = 2;\n" +
			"    param c = 3;\n" +
			"    param y = 2;\n}\n"
		if got != want {
			t.Fatalf("got:\n%s\nwant:\n%s", got, want)
		}
	})

	t.Run("PartialEdits_PureInsertionAndPureDeletion", func(t *testing.T) {
		// Pure insertion: missing blank lines after device declaration.
		srcIns := "dml 1.4;\n\ndevice dev;\nbank b {\n    param x = 1;\n}\n"
		uIns := openDoc("insert_lines.dml", srcIns)
		editsIns, err := h.client.Formatting(
			ctx,
			&protocol.DocumentFormattingParams{
				TextDocument: protocol.TextDocumentIdentifier{URI: uIns},
				Options:      defaultFmtOpts(),
			},
		)
		if err != nil || len(editsIns) != 1 {
			t.Fatalf("insertion edits = (%+v, %v)", editsIns, err)
		}
		if printer.DiffEnabled {
			if editsIns[0].Range.Start != editsIns[0].Range.End {
				t.Fatalf(
					"expected pure insertion Start == End, got %+v",
					editsIns[0].Range,
				)
			}
			if editsIns[0].NewText != "\n\n" {
				t.Fatalf(
					"expected NewText %q, got %q",
					"\n\n",
					editsIns[0].NewText,
				)
			}
		} else if editsIns[0].Range.Start != (protocol.Position{}) {
			t.Fatalf(
				"nodiff: expected full-doc start {0, 0}, got %+v",
				editsIns[0].Range.Start,
			)
		}
		if got := applyEditsToEntry(t, srcIns, editsIns); got !=
			"dml 1.4;\n\ndevice dev;\n\n\nbank b {\n    param x = 1;\n}\n" {
			t.Fatalf("insertion result = %q", got)
		}

		// Pure deletion: extra blank line inside bank body.
		srcDel := "dml 1.4;\n\ndevice dev;\n\n\nbank b {\n\n    param x = 1;\n}\n"
		uDel := openDoc("delete_lines.dml", srcDel)
		editsDel, err := h.client.Formatting(
			ctx,
			&protocol.DocumentFormattingParams{
				TextDocument: protocol.TextDocumentIdentifier{URI: uDel},
				Options:      defaultFmtOpts(),
			},
		)
		if err != nil || len(editsDel) != 1 {
			t.Fatalf("deletion edits = (%+v, %v)", editsDel, err)
		}
		if printer.DiffEnabled {
			if editsDel[0].NewText != "" {
				t.Fatalf(
					"expected pure deletion NewText == \"\", got %q",
					editsDel[0].NewText,
				)
			}
		} else if editsDel[0].Range.Start != (protocol.Position{}) {
			t.Fatalf(
				"nodiff: expected full-doc start {0, 0}, got %+v",
				editsDel[0].Range.Start,
			)
		}
		if got := applyEditsToEntry(t, srcDel, editsDel); got !=
			"dml 1.4;\n\ndevice dev;\n\n\nbank b {\n    param x = 1;\n}\n" {
			t.Fatalf("deletion result = %q", got)
		}
	})

	t.Run("PartialEdits_TrailingNewlineWithUTF16Emoji", func(t *testing.T) {
		// Earlier lines already formatted; only last line lacks trailing '\n'.
		src := "dml 1.4;\n\ndevice dev;\n\n\nparam x = 1; // 😀"
		u := openDoc("partial_utf16_eof.dml", src)

		edits, err := h.client.Formatting(
			ctx,
			&protocol.DocumentFormattingParams{
				TextDocument: protocol.TextDocumentIdentifier{URI: u},
				Options:      defaultFmtOpts(),
			},
		)
		if err != nil {
			t.Fatalf("Formatting failed: %v", err)
		}
		if len(edits) != 1 {
			t.Fatalf("expected 1 partial edit, got %d (%+v)", len(edits), edits)
		}
		wantStart := protocol.Position{Line: 5, Character: 0}
		if !printer.DiffEnabled {
			wantStart = protocol.Position{Line: 0, Character: 0}
		}
		wantRange := protocol.Range{
			Start: wantStart,
			End:   protocol.Position{Line: 5, Character: 18},
		}
		if edits[0].Range != wantRange {
			t.Fatalf("edit range = %+v, want %+v", edits[0].Range, wantRange)
		}
		got := applyEditsToEntry(t, src, edits)
		want := "dml 1.4;\n\ndevice dev;\n\n\nparam x = 1; // 😀\n"
		if got != want {
			t.Fatalf("got %q, want %q", got, want)
		}
	})

	t.Run("PartialEdits_MixedCRLFAndLF", func(t *testing.T) {
		src := "dml 1.4;\r\n\r\ndevice dev;\n\n\nparam x = 1;\r\n"
		u := openDoc("mixed_crlf.dml", src)

		edits, err := h.client.Formatting(
			ctx,
			&protocol.DocumentFormattingParams{
				TextDocument: protocol.TextDocumentIdentifier{URI: u},
				Options:      defaultFmtOpts(),
			},
		)
		if err != nil {
			t.Fatalf("Formatting failed: %v", err)
		}
		wantEdits := 2
		if !printer.DiffEnabled {
			wantEdits = 1
		}
		if len(edits) != wantEdits {
			t.Fatalf(
				"expected %d edits for CRLF lines, got %d (%+v)",
				wantEdits,
				len(edits),
				edits,
			)
		}
		got := applyEditsToEntry(t, src, edits)
		want := "dml 1.4;\n\ndevice dev;\n\n\nparam x = 1;\n"
		if got != want {
			t.Fatalf("got %q, want %q", got, want)
		}
	})
}

type lockedLogBuffer struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (b *lockedLogBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.Write(p)
}

func (b *lockedLogBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.String()
}

func TestFormatting_CanceledContextLogsDebugNotError(t *testing.T) {
	var logBuf lockedLogBuffer
	logger := slog.New(slog.NewTextHandler(
		&logBuf,
		&slog.HandlerOptions{Level: slog.LevelWarn},
	))
	cfg, _, err := lsp.ParseSettings([]byte(
		`{"dmlsp":{"format":{"enable":true}}}`,
	))
	if err != nil {
		t.Fatalf("ParseSettings failed: %v", err)
	}
	srv := lsp.NewServer(lsp.WithLogger(logger), lsp.WithConfig(cfg))

	docURI := uri.File(filepath.Join(t.TempDir(), "cancel.dml"))
	if err := srv.FsCache().Open(
		string(docURI),
		1,
		"dml   1.4;\ndevice   dev;\n",
	); err != nil {
		t.Fatalf("FsCache.Open failed: %v", err)
	}

	canceledCtx, cancel := context.WithCancel(context.Background())
	cancel()

	edits, err := srv.Formatting(
		canceledCtx,
		&protocol.DocumentFormattingParams{
			TextDocument: protocol.TextDocumentIdentifier{URI: docURI},
			Options:      defaultFmtOpts(),
		},
	)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got (%+v, %v)", edits, err)
	}
	if got := logBuf.String(); got != "" {
		t.Fatalf(
			"expected no Warn/Error logs for canceled context, got %q",
			got,
		)
	}
}
