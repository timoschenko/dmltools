// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package dmlast_test

import (
	"strings"
	"testing"

	"github.com/timoschenko/dmltools/pkg/dmlast"
)

func TestWalkFunc(t *testing.T) {
	code := strings.Join([]string{
		"dml 1.4;",
		"device d;",
		"header %{ int h; %}",
		"_header %{ int h2; %}",
		"footer %{ int f; %}",
		`export foo as "bar";`,
		`error "boom";`,
		"typedef union { int a; } u_t;",
		"typedef int vect vec_t;",
		"bank b {",
		"    param p = 1;",
		"    param q;",
		"    method m(int x) {",
		"        for (local int i = 0; i < x; i++) {",
		"            if (i == 1) continue;",
		"        }",
		"        while (false) { break; }",
		"        do { ; } while (false);",
		"        try { throw; } catch { return; }",
		"        switch (x) {",
		"        case 0: break;",
		"        #if (true) { default: break; }",
		"        }",
		"        goto done;",
		`        warning "w";`,
		`        error "e";`,
		"    }",
		"}",
	}, "\n") + "\n"

	f := dmlast.ParseString("walk.dml", code, dmlast.ParseFull)
	if f.HasSyntaxErrors() {
		t.Fatalf("unexpected syntax errors: %+v", f.Diagnostics())
	}

	var enters, exits int
	dmlast.WalkFunc(
		f,
		func(n dmlast.Node) bool {
			enters++
			if _, isBank := n.(dmlast.ObjectDecl); isBank {
				return false
			}
			return true
		},
		func(n dmlast.Node) {
			exits++
		},
	)
	if enters == 0 || enters != exits+1 {
		t.Fatalf("WalkFunc enters=%d exits=%d", enters, exits)
	}
}
