// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package dmlast_test

import (
	"strings"
	"sync"
	"testing"

	"github.com/timoschenko/dmltools/pkg/dmlast"
	"github.com/timoschenko/dmltools/pkg/fs/stream"
)

func TestParseExampleAllSyntax_FullDeclsImports(t *testing.T) {
	exPath := repoPath(t, "grammar/dml/examples/example-all-syntax-1.4.dml")

	full, err := dmlast.ParseFile(exPath, dmlast.ParseFull)
	if err != nil {
		t.Fatalf("ParseFile(ParseFull) failed: %v", err)
	}
	if full.HasSyntaxErrors() || len(full.Diagnostics()) != 0 {
		t.Fatalf(
			"unexpected syntax errors in example: %+v",
			full.Diagnostics(),
		)
	}
	if full.Version() == nil || full.Version().Version() != "1.4" {
		t.Fatalf("expected version 1.4, got %+v", full.Version())
	}
	if full.Device() == nil || full.Device().Name() == nil ||
		full.Device().Name().Name() != "DEVICE_NAME" {
		t.Fatalf("expected device DEVICE_NAME, got %+v", full.Device())
	}
	if len(full.Tokens()) == 0 {
		t.Fatal("expected ParseFull to populate File.Tokens()")
	}

	var badNodes int
	var methodBodies int
	var stmtCount int
	dmlast.Inspect(full, func(n dmlast.Node) bool {
		switch s := n.(type) {
		case dmlast.BadNode:
			badNodes++
			t.Errorf("unexpected bad fallback node %T at %+v", s, s.Span())
		case dmlast.MethodDecl:
			if s.Body() != nil {
				methodBodies++
				stmtCount += len(s.Body().Stmts())
			}
		}
		return true
	})
	if badNodes != 0 {
		t.Fatalf("expected 0 Bad* nodes on valid example, got %d", badNodes)
	}
	if methodBodies == 0 || stmtCount == 0 {
		t.Fatalf(
			"expected lowered method bodies and statements, got %d/%d",
			methodBodies,
			stmtCount,
		)
	}

	declsOnly, err := dmlast.ParseFile(exPath, dmlast.ParseDeclsOnly)
	if err != nil {
		t.Fatalf("ParseFile(ParseDeclsOnly) failed: %v", err)
	}
	if len(declsOnly.Tokens()) != 0 {
		t.Fatalf(
			"expected ParseDeclsOnly to omit File.Tokens(), got %d",
			len(declsOnly.Tokens()),
		)
	}
	var declsOnlyStmts int
	for m := range dmlast.Preorder[dmlast.MethodDecl](
		dmlast.NewInspector(declsOnly),
	) {
		if m.Body() != nil {
			declsOnlyStmts += len(m.Body().Stmts())
		}
	}
	if declsOnlyStmts != 0 {
		t.Fatalf(
			"expected ParseDeclsOnly to skip method statements, got %d",
			declsOnlyStmts,
		)
	}

	importsOnly, err := dmlast.ParseFile(exPath, dmlast.ParseImportsOnly)
	if err != nil {
		t.Fatalf("ParseFile(ParseImportsOnly) failed: %v", err)
	}
	if len(importsOnly.Tokens()) != 0 {
		t.Fatal("expected ParseImportsOnly to omit File.Tokens()")
	}
	if len(importsOnly.CollectImports()) == 0 {
		t.Fatal("expected imports in example file")
	}
	for _, d := range importsOnly.Decls() {
		switch d.(type) {
		case dmlast.ImportDecl, dmlast.IfDecl:
		default:
			t.Fatalf(
				"ParseImportsOnly should only emit ImportDecl/IfDecl, got %T",
				d,
			)
		}
	}
}

func TestParseModesAndResilience(t *testing.T) {
	code := strings.Join([]string{
		"dml 1.4;",
		"provisional explicit_param_decls;",
		"device broken;",
		"bitorder le;",
		`import "first.dml";`,
		"#if (1) {",
		`    import "cond.dml";`,
		"} #else #if (0) {",
		`    import "elif.dml";`,
		"} #else {",
		`    import "else.dml";`,
		"}",
		"method m() {",
		"    local int x = ;",
		"}",
		"bank @@@ {",
		"}",
	}, "\n") + "\n"

	f := dmlast.ParseString("broken.dml", code, dmlast.ParseFull)
	if f == nil || f.Source() == nil {
		t.Fatal("expected non-nil File and Source on broken input")
	}
	if !f.HasSyntaxErrors() || len(f.Diagnostics()) == 0 {
		t.Fatal("expected syntax errors to be reported")
	}
	if f.Bitorder() == nil || f.Bitorder().Endian() != "le" {
		t.Fatalf("expected bitorder le, got %+v", f.Bitorder())
	}
	if len(f.Provisionals()) != 1 ||
		len(f.Provisionals()[0].Features()) != 1 ||
		f.Provisionals()[0].Features()[0].Name() != "explicit_param_decls" {
		t.Fatalf("unexpected provisional features: %+v", f.Provisionals())
	}

	imps := f.CollectImports()
	if len(imps) != 4 {
		t.Fatalf("expected 4 collected imports, got %d", len(imps))
	}
	wantPaths := []string{"first.dml", "cond.dml", "elif.dml", "else.dml"}
	for i, want := range wantPaths {
		if imps[i].Path() != want {
			t.Errorf("import[%d] = %q, want %q", i, imps[i].Path(), want)
		}
	}

	// Verify ParseBuffer nil safety and ParseBytes equivalence.
	nilFile := dmlast.ParseBuffer(nil, dmlast.ParseFull)
	if nilFile == nil || nilFile.Source() == nil {
		t.Fatal("expected ParseBuffer(nil) to return empty non-nil File")
	}
	hb := stream.NewHashedBufferFromString("buf.dml", "dml 1.4;\ndevice d;\n")
	bufFile := dmlast.ParseBuffer(hb, dmlast.ParseFull)
	if bufFile.Source().Hash() != hb.Hash() {
		t.Fatal("expected ParseBuffer to preserve HashedBuffer hash")
	}
}

func TestParseBufferConcurrentAndReuse(t *testing.T) {
	code := "dml 1.4;\ndevice conc_dev;\nbank b { register r size 4; }\n"
	hb := stream.NewHashedBufferFromString("concurrent.dml", code)
	hb.Consume() // Even a non-zero cursor on input must not affect ParseBuffer.

	const workers = 8
	var wg sync.WaitGroup
	wg.Add(workers)
	for range workers {
		go func() {
			defer wg.Done()
			f := dmlast.ParseBuffer(hb.Clone(), dmlast.ParseFull)
			if f.HasSyntaxErrors() || f.Device() == nil ||
				f.Device().Name() == nil ||
				f.Device().Name().Name() != "conc_dev" {
				t.Errorf("unexpected parse result: %+v", f)
			}
		}()
	}
	wg.Wait()

	if hb.Index() != 1 {
		t.Fatalf(
			"expected ParseBuffer on Clone not to mutate hb cursor, got %d",
			hb.Index(),
		)
	}
}
