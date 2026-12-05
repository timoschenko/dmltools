// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package dmlast_test

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/timoschenko/dmltools/pkg/dmlast"
)

func repoPath(t *testing.T, rel string) string {
	t.Helper()
	candidates := []string{
		rel,
		filepath.Join("..", "..", rel),
	}
	for _, c := range candidates {
		if _, err := os.Stat(c); err == nil {
			return c
		}
	}
	t.Fatalf("could not locate %s", rel)
	return ""
}

// assertNoTypedNilNodes walks every exported field, slice, and interface
// starting at root using reflection so typed-nil interface values (e.g.
// Decl((*MethodDecl)(nil))) are caught rather than skipped.
func assertNoTypedNilNodes(t *testing.T, root *dmlast.File) {
	t.Helper()
	visited := make(map[uintptr]bool)

	var check func(path string, v reflect.Value)
	check = func(path string, v reflect.Value) {
		if !v.IsValid() {
			return
		}
		switch v.Kind() {
		case reflect.Interface:
			if v.IsNil() {
				return
			}
			elem := v.Elem()
			if elem.Kind() == reflect.Pointer && elem.IsNil() {
				t.Errorf(
					"%s: interface %s holds typed-nil pointer %s",
					path,
					v.Type(),
					elem.Type(),
				)
				return
			}
			check(path, elem)
		case reflect.Pointer:
			if v.IsNil() {
				return
			}
			ptr := v.Pointer()
			if visited[ptr] {
				return
			}
			visited[ptr] = true
			check(path, v.Elem())
		case reflect.Slice:
			for i := range v.Len() {
				check(path, v.Index(i))
			}
		case reflect.Struct:
			typ := v.Type()
			if typ == reflect.TypeFor[dmlast.Source]() {
				return
			}
			for i := range v.NumField() {
				sf := typ.Field(i)
				if !sf.IsExported() {
					continue
				}
				check(path+"."+sf.Name, v.Field(i))
			}
		}
	}

	check("File", reflect.ValueOf(root))
}

func exerciseFileAPIs(t *testing.T, f *dmlast.File, expectBadDecl bool) {
	t.Helper()

	if f == nil {
		t.Fatal("ParseString returned nil *dmlast.File")
	}
	if f.Source == nil {
		t.Fatal("File.Source is nil")
	}
	_ = f.Span()
	_ = f.IsDML12()
	_ = f.UnsupportedVersion()
	_ = f.CollectImports()

	assertNoTypedNilNodes(t, f)

	var hasBadDecl bool
	for _, d := range f.Decls {
		if d == nil {
			continue
		}
		_ = d.Span()
		if _, ok := d.(*dmlast.BadDecl); ok {
			hasBadDecl = true
		}
	}

	dmlast.Inspect(f, func(n dmlast.Node) bool {
		if n == nil {
			return true
		}
		_ = n.Span()
		switch node := n.(type) {
		case *dmlast.BadDecl:
			hasBadDecl = true
		case *dmlast.ObjectDecl:
			for _, bd := range node.Body {
				if _, ok := bd.(*dmlast.BadDecl); ok {
					hasBadDecl = true
				}
			}
		case *dmlast.TemplateDecl:
			for _, bd := range node.Body {
				if _, ok := bd.(*dmlast.BadDecl); ok {
					hasBadDecl = true
				}
			}
		case *dmlast.InEachDecl:
			for _, bd := range node.Body {
				if _, ok := bd.(*dmlast.BadDecl); ok {
					hasBadDecl = true
				}
			}
		case *dmlast.IfDecl:
			for _, bd := range node.Body {
				if _, ok := bd.(*dmlast.BadDecl); ok {
					hasBadDecl = true
				}
			}
			for _, bd := range node.Else {
				if _, ok := bd.(*dmlast.BadDecl); ok {
					hasBadDecl = true
				}
			}
		case *dmlast.ParamDecl:
			_ = dmlast.IsCompositeType(node.Type)
			_ = dmlast.CompositeMembers(node.Type)
			_ = dmlast.FormatType(node.Type)
		case *dmlast.ParamVar:
			_ = dmlast.FormatType(node.Type)
		case *dmlast.FieldVar:
			_ = dmlast.IsCompositeType(node.Type)
			_ = dmlast.CompositeMembers(node.Type)
			_ = dmlast.FormatFieldType(node.Type)
		}
		return true
	})

	if expectBadDecl && !hasBadDecl {
		t.Error("expected at least one *dmlast.BadDecl for malformed input")
	}

	in := dmlast.NewInspector(f)
	root := in.Root()
	if root.Valid() {
		for range root.Preorder() {
		}
		_, _ = root.FindByPos(0)
	}
}
