// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package lsp_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"sync"
	"testing"

	"github.com/timoschenko/dmltools/pkg/fs/lookup"
	"github.com/timoschenko/dmltools/pkg/lsp"
	"go.lsp.dev/protocol"
	"go.lsp.dev/uri"
)

func TestDiagnose_Valid(t *testing.T) {
	code := "dml 1.4;\ndevice dev;\n"
	diags, tree := lsp.Diagnose(code)

	if len(diags) != 0 {
		t.Fatalf(
			"expected 0 diagnostics for valid code, got %d: %+v",
			len(diags),
			diags,
		)
	}

	if tree == nil {
		t.Fatal("expected non-nil AST for valid code")
	}
}

func TestDiagnose_SyntaxError(t *testing.T) {
	// Missing semicolon on line 1 (0-indexed: line 1)
	code := "dml 1.4;\ndevice dev\n"
	diags, _ := lsp.Diagnose(code)

	if len(diags) == 0 {
		t.Fatal("expected diagnostics for missing semicolon, got 0")
	}

	found := false
	for _, d := range diags {
		if d.Severity == protocol.DiagnosticSeverityError {
			found = true
			if d.Range.Start.Line < 1 {
				t.Errorf(
					"expected error around line 1, got line %d",
					d.Range.Start.Line,
				)
			}
		}
	}
	if !found {
		t.Fatal("expected at least one error severity diagnostic")
	}
}

func TestDiagnose_InvalidToken(t *testing.T) {
	code := "dml 1.4;\n@@@;\n"
	diags, _ := lsp.Diagnose(code)

	if len(diags) == 0 {
		t.Fatal("expected diagnostics for invalid token '@', got 0")
	}
}

func TestDiagnose_UnimplementedVersionDml12(t *testing.T) {
	code := "dml 1.2;\ndevice dev;\n"
	diags, _ := lsp.Diagnose(code)

	if len(diags) != 1 {
		t.Fatalf(
			"expected 1 diagnostic for dml 1.2, got %d: %+v",
			len(diags),
			diags,
		)
	}

	if diags[0].Severity != protocol.DiagnosticSeverityWarning {
		t.Errorf(
			"expected DiagnosticSeverityWarning, got %v",
			diags[0].Severity,
		)
	}

	if diags[0].Code != protocol.String("EUNIMPL") {
		t.Errorf(
			"expected diagnostic code 'EUNIMPL', got %v",
			diags[0].Code,
		)
	}
}

func TestDiagnose_UTF16Columns(t *testing.T) {
	// Line 1: `/* 🔥🔥 */ "😀";`
	// `/* ` (3) + `🔥🔥` (4 UTF-16) + ` */ ` (4) = 11 UTF-16 code units.
	// `"😀"` = 4 UTF-16 code units (`"` + surrogate pair + `"`).
	code := "dml 1.4;\n/* 🔥🔥 */ \"😀\";\n"
	diags, _ := lsp.Diagnose(code)

	if len(diags) == 0 {
		t.Fatal("expected syntax error diagnostic, got 0")
	}

	d := diags[0]
	if d.Range.Start.Line != 1 {
		t.Fatalf("expected error on line 1, got %d", d.Range.Start.Line)
	}
	if d.Range.Start.Character != 11 || d.Range.End.Character != 15 {
		t.Fatalf(
			"expected UTF-16 range [11, 15), got [%d, %d)",
			d.Range.Start.Character,
			d.Range.End.Character,
		)
	}
}

func requireFullReport(
	t *testing.T,
	report protocol.DocumentDiagnosticReport,
) *protocol.RelatedFullDocumentDiagnosticReport {
	t.Helper()
	full, ok := report.(*protocol.RelatedFullDocumentDiagnosticReport)
	if !ok {
		t.Fatalf("expected RelatedFullDocumentDiagnosticReport, got %T", report)
	}
	if full.Kind != string(protocol.DocumentDiagnosticReportKindFull) {
		t.Fatalf("expected kind %q, got %q",
			protocol.DocumentDiagnosticReportKindFull, full.Kind)
	}
	if full.ResultID == nil || *full.ResultID == "" {
		t.Fatalf("expected non-empty ResultID, got %v", full.ResultID)
	}
	if full.Items == nil {
		t.Fatal("expected non-nil Items slice")
	}
	return full
}

func requireUnchangedReport(
	t *testing.T,
	report protocol.DocumentDiagnosticReport,
) *protocol.RelatedUnchangedDocumentDiagnosticReport {
	t.Helper()
	unchanged, ok := report.(*protocol.RelatedUnchangedDocumentDiagnosticReport)
	if !ok {
		t.Fatalf(
			"expected RelatedUnchangedDocumentDiagnosticReport, got %T",
			report,
		)
	}
	if unchanged.Kind != string(
		protocol.DocumentDiagnosticReportKindUnchanged,
	) {
		t.Fatalf("expected kind %q, got %q",
			protocol.DocumentDiagnosticReportKindUnchanged, unchanged.Kind)
	}
	return unchanged
}

func TestComputeDocumentDiagnostics_ValidAndUnchanged(t *testing.T) {
	cache := lsp.NewFsCache()
	docURI := string(uri.File(filepath.Join(t.TempDir(), "valid.dml")))
	if err := cache.Open(docURI, 1, "dml 1.4;\ndevice dev;\n"); err != nil {
		t.Fatalf("Open failed: %v", err)
	}

	ctx := context.Background()
	rep1, err := lsp.ComputeDocumentDiagnostics(ctx, cache, docURI, "")
	if err != nil {
		t.Fatalf("ComputeDocumentDiagnostics failed: %v", err)
	}
	full1 := requireFullReport(t, rep1)
	if len(full1.Items) != 0 {
		t.Fatalf("expected 0 diagnostics, got %+v", full1.Items)
	}

	rep2, err := lsp.ComputeDocumentDiagnostics(
		ctx,
		cache,
		docURI,
		*full1.ResultID,
	)
	if err != nil {
		t.Fatalf("ComputeDocumentDiagnostics unchanged failed: %v", err)
	}
	unchanged := requireUnchangedReport(t, rep2)
	if unchanged.ResultID != *full1.ResultID {
		t.Fatalf(
			"expected ResultID %q, got %q",
			*full1.ResultID,
			unchanged.ResultID,
		)
	}

	// Partial edit invalidates previousResultId and produces syntax error.
	err = cache.ApplyPartial(docURI, 2, protocol.Range{
		Start: protocol.Position{Line: 1, Character: 6},
		End:   protocol.Position{Line: 1, Character: 10},
	}, "")
	if err != nil {
		t.Fatalf("ApplyPartial failed: %v", err)
	}

	rep3, err := lsp.ComputeDocumentDiagnostics(
		ctx,
		cache,
		docURI,
		*full1.ResultID,
	)
	if err != nil {
		t.Fatalf("ComputeDocumentDiagnostics after edit failed: %v", err)
	}
	full3 := requireFullReport(t, rep3)
	if *full3.ResultID == *full1.ResultID {
		t.Fatal("expected new ResultID after content change")
	}
	if len(full3.Items) == 0 ||
		full3.Items[0].Severity != protocol.DiagnosticSeverityError {
		t.Fatalf("expected syntax error diagnostic, got %+v", full3.Items)
	}
}

func TestComputeDocumentDiagnostics_ErrorsUTF16AndDML12(t *testing.T) {
	cache := lsp.NewFsCache()
	ctx := context.Background()

	// Lexical error
	lexURI := string(uri.File(filepath.Join(t.TempDir(), "lex.dml")))
	if err := cache.Open(lexURI, 1, "dml 1.4;\n@@@;\n"); err != nil {
		t.Fatalf("Open failed: %v", err)
	}
	lexRep, err := lsp.ComputeDocumentDiagnostics(ctx, cache, lexURI, "")
	if err != nil {
		t.Fatalf("lex ComputeDocumentDiagnostics failed: %v", err)
	}
	lexFull := requireFullReport(t, lexRep)
	if len(lexFull.Items) == 0 ||
		lexFull.Items[0].Severity != protocol.DiagnosticSeverityError {
		t.Fatalf("expected lexical error diagnostic, got %+v", lexFull.Items)
	}

	// UTF-16 surrogate pair column range
	utf16URI := string(uri.File(filepath.Join(t.TempDir(), "utf16.dml")))
	if err := cache.Open(
		utf16URI,
		1,
		"dml 1.4;\n/* 🔥🔥 */ \"😀\";\n",
	); err != nil {
		t.Fatalf("Open failed: %v", err)
	}
	utf16Rep, err := lsp.ComputeDocumentDiagnostics(ctx, cache, utf16URI, "")
	if err != nil {
		t.Fatalf("utf16 ComputeDocumentDiagnostics failed: %v", err)
	}
	utf16Full := requireFullReport(t, utf16Rep)
	if len(utf16Full.Items) == 0 {
		t.Fatal("expected syntax error diagnostic for UTF-16 fixture")
	}
	d := utf16Full.Items[0]
	if d.Range.Start.Line != 1 ||
		d.Range.Start.Character != 11 ||
		d.Range.End.Character != 15 {
		t.Fatalf("expected line 1 [11, 15), got %+v", d.Range)
	}

	// DML 1.2 warning
	dml12URI := string(uri.File(filepath.Join(t.TempDir(), "legacy.dml")))
	if err := cache.Open(
		dml12URI,
		1,
		"dml 1.2;\ndevice dev;\n",
	); err != nil {
		t.Fatalf("Open failed: %v", err)
	}
	dml12Rep, err := lsp.ComputeDocumentDiagnostics(ctx, cache, dml12URI, "")
	if err != nil {
		t.Fatalf("dml12 ComputeDocumentDiagnostics failed: %v", err)
	}
	dml12Full := requireFullReport(t, dml12Rep)
	if len(dml12Full.Items) != 1 ||
		dml12Full.Items[0].Severity != protocol.DiagnosticSeverityWarning ||
		dml12Full.Items[0].Code != protocol.String("EUNIMPL") {
		t.Fatalf("expected single EUNIMPL warning, got %+v", dml12Full.Items)
	}
}

func TestComputeDocumentDiagnostics_DiskOverlayAndErrors(t *testing.T) {
	cache := lsp.NewFsCache()
	ctx := context.Background()
	tmpDir := t.TempDir()

	diskPath := filepath.Join(tmpDir, "disk.dml")
	if err := os.WriteFile(
		diskPath,
		[]byte("dml 1.4;\ndevice;\n"),
		0o600,
	); err != nil {
		t.Fatalf("WriteFile failed: %v", err)
	}
	diskURI := string(uri.File(diskPath))

	// Unopened disk file
	repDisk, err := lsp.ComputeDocumentDiagnostics(ctx, cache, diskURI, "")
	if err != nil {
		t.Fatalf("disk ComputeDocumentDiagnostics failed: %v", err)
	}
	fullDisk := requireFullReport(t, repDisk)
	if len(fullDisk.Items) == 0 {
		t.Fatal("expected syntax error from disk file")
	}

	// Re-pull unopened disk file with previousResultId -> unchanged
	repDiskUnchanged, err := lsp.ComputeDocumentDiagnostics(
		ctx,
		cache,
		diskURI,
		*fullDisk.ResultID,
	)
	if err != nil {
		t.Fatalf("disk unchanged failed: %v", err)
	}
	requireUnchangedReport(t, repDiskUnchanged)

	// Open valid overlay overriding broken disk file
	if err := cache.Open(diskURI, 1, "dml 1.4;\ndevice ok;\n"); err != nil {
		t.Fatalf("Open overlay failed: %v", err)
	}
	repOverlay, err := lsp.ComputeDocumentDiagnostics(
		ctx,
		cache,
		diskURI,
		*fullDisk.ResultID,
	)
	if err != nil {
		t.Fatalf("overlay ComputeDocumentDiagnostics failed: %v", err)
	}
	fullOverlay := requireFullReport(t, repOverlay)
	if len(fullOverlay.Items) != 0 {
		t.Fatalf("expected 0 overlay diagnostics, got %+v", fullOverlay.Items)
	}

	// Close overlay -> reverts to disk file
	if err := cache.Close(diskURI); err != nil {
		t.Fatalf("Close failed: %v", err)
	}
	repClosed, err := lsp.ComputeDocumentDiagnostics(
		ctx,
		cache,
		diskURI,
		*fullOverlay.ResultID,
	)
	if err != nil {
		t.Fatalf("closed ComputeDocumentDiagnostics failed: %v", err)
	}
	fullClosed := requireFullReport(t, repClosed)
	if len(fullClosed.Items) == 0 ||
		*fullClosed.ResultID != *fullDisk.ResultID {
		t.Fatalf("expected disk error and original ResultID after close")
	}

	// Disk mutation invalidates previousResultId
	if err := os.WriteFile(
		diskPath,
		[]byte("dml 1.4;\ndevice fixed;\n"),
		0o600,
	); err != nil {
		t.Fatalf("WriteFile v2 failed: %v", err)
	}
	repMutated, err := lsp.ComputeDocumentDiagnostics(
		ctx,
		cache,
		diskURI,
		*fullDisk.ResultID,
	)
	if err != nil {
		t.Fatalf("mutated disk ComputeDocumentDiagnostics failed: %v", err)
	}
	fullMutated := requireFullReport(t, repMutated)
	if len(fullMutated.Items) != 0 ||
		*fullMutated.ResultID == *fullDisk.ResultID {
		t.Fatalf("expected 0 diagnostics and new ResultID after disk update")
	}

	// Nonexistent unopened file returns error
	missingURI := string(uri.File(filepath.Join(tmpDir, "missing.dml")))
	if _, err := lsp.ComputeDocumentDiagnostics(
		ctx,
		cache,
		missingURI,
		"",
	); err == nil {
		t.Fatal("expected error for nonexistent unopened file")
	}

	// Canceled context propagates context.Canceled
	canceledCtx, cancel := context.WithCancel(ctx)
	cancel()
	if _, err := lsp.ComputeDocumentDiagnostics(
		canceledCtx,
		cache,
		diskURI,
		"",
	); !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}
}

func TestComputeDocumentDiagnostics_SharedFsCacheArtifacts(t *testing.T) {
	cache := lsp.NewFsCache()
	ctx := context.Background()
	tmpDir := t.TempDir()

	// Test both overlay and disk artifact sharing
	overlayPath := filepath.Join(tmpDir, "overlay_shared.dml")
	if err := cache.Open(
		overlayPath,
		1,
		"dml 1.4;\nbank b { register r size 4; }\n",
	); err != nil {
		t.Fatalf("Open failed: %v", err)
	}
	_, ast1, _, err := cache.GetOrParse(overlayPath)
	if err != nil || ast1 == nil {
		t.Fatalf("GetOrParse failed: %v", err)
	}
	repOverlay, err := lsp.ComputeDocumentDiagnostics(
		ctx,
		cache,
		overlayPath,
		"",
	)
	if err != nil {
		t.Fatalf("ComputeDocumentDiagnostics overlay failed: %v", err)
	}
	requireFullReport(t, repOverlay)
	if _, err := lsp.ComputeDocumentSymbols(
		ctx,
		cache,
		overlayPath,
	); err != nil {
		t.Fatalf("ComputeDocumentSymbols failed: %v", err)
	}
	if _, err := lsp.ComputeSemanticTokens(
		ctx,
		cache,
		overlayPath,
	); err != nil {
		t.Fatalf("ComputeSemanticTokens failed: %v", err)
	}
	_, ast2, _, err := cache.GetOrParse(overlayPath)
	if err != nil || ast2 != ast1 {
		t.Fatal("expected overlay AST pointer to be preserved across artifacts")
	}

	diskPath := filepath.Join(tmpDir, "disk_shared.dml")
	if err := os.WriteFile(
		diskPath,
		[]byte("dml 1.4;\nbank b { register r size 4; }\n"),
		0o600,
	); err != nil {
		t.Fatalf("WriteFile failed: %v", err)
	}
	_, diskAst1, _, err := cache.GetOrParse(diskPath)
	if err != nil || diskAst1 == nil {
		t.Fatalf("disk GetOrParse failed: %v", err)
	}
	repDisk, err := lsp.ComputeDocumentDiagnostics(ctx, cache, diskPath, "")
	if err != nil {
		t.Fatalf("ComputeDocumentDiagnostics disk failed: %v", err)
	}
	requireFullReport(t, repDisk)
	if _, err := lsp.ComputeDocumentSymbols(ctx, cache, diskPath); err != nil {
		t.Fatalf("disk ComputeDocumentSymbols failed: %v", err)
	}
	if _, err := lsp.ComputeSemanticTokens(ctx, cache, diskPath); err != nil {
		t.Fatalf("disk ComputeSemanticTokens failed: %v", err)
	}
	_, diskAst2, _, err := cache.GetOrParse(diskPath)
	if err != nil || diskAst2 != diskAst1 {
		t.Fatal("expected disk AST pointer to be preserved across artifacts")
	}
}

type countingReadFS struct {
	lookup.FileSystem
	mu    sync.Mutex
	reads map[string]int
}

func newCountingReadFS() *countingReadFS {
	return &countingReadFS{
		FileSystem: lookup.NewOSFileSystem(),
		reads:      make(map[string]int),
	}
}

func (f *countingReadFS) ReadFile(path string) ([]byte, error) {
	f.mu.Lock()
	f.reads[path]++
	f.mu.Unlock()
	return f.FileSystem.ReadFile(path)
}

func (f *countingReadFS) readCount(path string) int {
	canonical, err := lsp.CanonicalPath(path)
	if err == nil {
		path = canonical
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.reads[path]
}

func TestComputeDocumentDiagnostics_UnopenedDiskUnchangedSkipsParse(
	t *testing.T,
) {
	cfs := newCountingReadFS()
	cache := lsp.NewFsCache(lsp.WithBaseFS(cfs))
	ctx := context.Background()

	diskPath := filepath.Join(t.TempDir(), "disk_fastpath.dml")
	initial := "dml 1.4;\ndevice dev;\n"
	if err := os.WriteFile(diskPath, []byte(initial), 0o600); err != nil {
		t.Fatalf("WriteFile failed: %v", err)
	}
	diskURI := string(uri.File(diskPath))

	if err := cache.Open(diskURI, 1, initial); err != nil {
		t.Fatalf("Open failed: %v", err)
	}
	rep1, err := lsp.ComputeDocumentDiagnostics(ctx, cache, diskURI, "")
	if err != nil {
		t.Fatalf("ComputeDocumentDiagnostics overlay failed: %v", err)
	}
	full1 := requireFullReport(t, rep1)
	if got := cfs.readCount(diskPath); got != 0 {
		t.Fatalf("expected 0 disk reads while overlay open, got %d", got)
	}

	// Close evicts overlay and diskParsed; re-pulling matching disk content
	// should return unchanged via the disk hash fast-path.
	if err := cache.Close(diskURI); err != nil {
		t.Fatalf("Close failed: %v", err)
	}
	rep2, err := lsp.ComputeDocumentDiagnostics(
		ctx,
		cache,
		diskURI,
		*full1.ResultID,
	)
	if err != nil {
		t.Fatalf("ComputeDocumentDiagnostics disk unchanged failed: %v", err)
	}
	unchanged := requireUnchangedReport(t, rep2)
	if unchanged.ResultID != *full1.ResultID {
		t.Fatalf(
			"expected ResultID %q, got %q",
			*full1.ResultID,
			unchanged.ResultID,
		)
	}
	if got := cfs.readCount(diskPath); got != 1 {
		t.Fatalf("expected 1 disk read after unchanged pull, got %d", got)
	}

	_, tree, _, err := cache.GetOrParse(diskURI)
	if err != nil || tree == nil {
		t.Fatalf("GetOrParse failed: err=%v tree=%v", err, tree)
	}
	if got := cfs.readCount(diskPath); got != 2 {
		t.Fatalf("expected 2 disk reads after GetOrParse, got %d", got)
	}

	// Modifying disk content should read only once on the next pull (no double read).
	if err := os.WriteFile(
		diskPath,
		[]byte("dml 1.4;\ndevice;\n"),
		0o600,
	); err != nil {
		t.Fatalf("WriteFile v2 failed: %v", err)
	}
	rep3, err := lsp.ComputeDocumentDiagnostics(
		ctx,
		cache,
		diskURI,
		*full1.ResultID,
	)
	if err != nil {
		t.Fatalf("ComputeDocumentDiagnostics mutated disk failed: %v", err)
	}
	full3 := requireFullReport(t, rep3)
	if *full3.ResultID == *full1.ResultID {
		t.Fatal("expected new ResultID after disk mutation")
	}
	if len(full3.Items) == 0 {
		t.Fatal("expected syntax error diagnostic after disk mutation")
	}
	if got := cfs.readCount(diskPath); got != 3 {
		t.Fatalf(
			"expected single disk read on mutated pull (total 3), got %d",
			got,
		)
	}
}
