// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package dmlast_test

import (
	"strings"
	"testing"

	"github.com/timoschenko/dmltools/pkg/dmlast"
)

func TestDocCommentAttachment(t *testing.T) {
	code := strings.Join([]string{
		"dml 1.4;",
		"// File-level device doc",
		"device d; // sticky trailing",
		"// detached after blank line",
		"",
		"/* bank line 1 */",
		"// bank line 2",
		"bank b {",
		"    // trailing should not be stolen;",
		"    param p = 1; // sticky p comment",
		"    // method doc",
		"    method m() {}",
		"}",
		"// constant doc",
		"constant C = 42;",
		"// typedef doc",
		"typedef uint32 u32_t;",
	}, "\n") + "\n"

	f := dmlast.ParseString("doc.dml", code, dmlast.ParseFull)
	if f.Device() == nil || f.Device().Doc() == nil ||
		!strings.Contains(f.Device().Doc().Text(), "File-level device doc") {
		t.Fatalf("expected device doc comment, got %+v", f.Device())
	}

	var bank dmlast.ObjectDecl
	var param dmlast.ParamDecl
	var meth dmlast.MethodDecl
	var cnst dmlast.ConstantDecl
	var td dmlast.TypedefDecl

	dmlast.Inspect(f, func(n dmlast.Node) bool {
		switch node := n.(type) {
		case dmlast.ObjectDecl:
			bank = node
		case dmlast.ParamDecl:
			param = node
		case dmlast.MethodDecl:
			meth = node
		case dmlast.ConstantDecl:
			cnst = node
		case dmlast.TypedefDecl:
			td = node
		}
		return true
	})

	if bank == nil || bank.Doc() == nil {
		t.Fatal("expected bank Doc comment")
	}
	docTxt := bank.Doc().Text()
	if strings.Contains(docTxt, "detached") {
		t.Fatalf("detached comment before blank line leaked: %q", docTxt)
	}
	if !strings.Contains(docTxt, "bank line 1") ||
		!strings.Contains(docTxt, "bank line 2") {
		t.Fatalf("expected contiguous multi-comment Doc, got %q", docTxt)
	}

	if param == nil || param.Doc() == nil ||
		!strings.Contains(param.Doc().Text(), "trailing should not be stolen") {
		t.Fatalf("expected param Doc, got %+v", param)
	}
	if meth == nil || meth.Doc() == nil ||
		strings.Contains(meth.Doc().Text(), "sticky p comment") {
		t.Fatalf(
			"method should not steal sticky comment from param line, got %q",
			meth.Doc().Text(),
		)
	}
	if !strings.Contains(meth.Doc().Text(), "method doc") {
		t.Fatalf("expected method doc, got %q", meth.Doc().Text())
	}
	if cnst == nil || cnst.Doc() == nil ||
		!strings.Contains(cnst.Doc().Text(), "constant doc") {
		t.Fatalf("expected constant doc, got %+v", cnst)
	}
	if td == nil || td.Doc() == nil ||
		!strings.Contains(td.Doc().Text(), "typedef doc") {
		t.Fatalf("expected typedef doc, got %+v", td)
	}
}
