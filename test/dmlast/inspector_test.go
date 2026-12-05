// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package dmlast_test

import (
	"strings"
	"testing"

	"github.com/timoschenko/dmltools/pkg/dmlast"
)

func TestInspectorNavigation(t *testing.T) {
	code := strings.Join([]string{
		"dml 1.4;",
		"device my_dev;",
		"bank b {",
		"    register r size 4 {",
		"        method compute(int a) -> (int res) {",
		"            local int v = a + 1;",
		"            return v;",
		"        }",
		"    }",
		"}",
	}, "\n") + "\n"

	f := dmlast.ParseString("nav.dml", code, dmlast.ParseFull)
	in := dmlast.NewInspector(f)

	var methods []*dmlast.MethodDecl
	in.Preorder([]dmlast.Node{(*dmlast.MethodDecl)(nil)}, func(n dmlast.Node) {
		methods = append(methods, n.(*dmlast.MethodDecl))
	})
	if len(methods) != 1 || methods[0].Name.Name != "compute" {
		t.Fatalf("Preorder expected [compute], got %+v", methods)
	}

	var depthEnter, depthExit int
	in.WithStack(
		[]dmlast.Node{(*dmlast.Ident)(nil)},
		func(n dmlast.Node, push bool, stack []dmlast.Node) bool {
			id := n.(*dmlast.Ident)
			if id.Name == "v" {
				if push {
					depthEnter = len(stack)
				} else {
					depthExit = len(stack)
				}
			}
			return true
		},
	)
	if depthEnter == 0 || depthEnter != depthExit {
		t.Fatalf("unexpected stack depths: %d vs %d", depthEnter, depthExit)
	}
}

func TestInspectorNodesAndNilRoot(t *testing.T) {
	code := strings.Join([]string{
		"dml 1.4;",
		"device d;",
		"bank b {",
		"    param p = 1;",
		"    param q;",
		"}",
	}, "\n") + "\n"

	f := dmlast.ParseString("nodes.dml", code, dmlast.ParseFull)
	if f.HasSyntaxErrors {
		t.Fatalf("unexpected syntax errors: %+v", f.Diagnostics)
	}

	in := dmlast.NewInspector(f)
	var nodesPush, nodesPop int
	in.Nodes(
		[]dmlast.Node{(*dmlast.ParamDecl)(nil)},
		func(n dmlast.Node, push bool) bool {
			if push {
				nodesPush++
			} else {
				nodesPop++
			}
			return true
		},
	)
	if nodesPush != 2 || nodesPop != 2 {
		t.Fatalf(
			"Inspector.Nodes push=%d pop=%d, want 2/2",
			nodesPush,
			nodesPop,
		)
	}

	if dmlast.NewInspector(nil).Root().Valid() {
		t.Fatal("expected invalid Root for nil Inspector")
	}
}
