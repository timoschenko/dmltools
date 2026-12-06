// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package dmlast_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestConsumerImportBoundaries(t *testing.T) {
	forbidden := []string{
		"github.com/timoschenko/dmltools/pkg/dmlex",
		"github.com/antlr4-go/antlr/v4",
	}
	targetDirs := []string{
		"pkg/lsp",
		"cmd/dmltag",
		"test/lsp",
	}

	for _, relDir := range targetDirs {
		dir := repoPath(t, relDir)
		entries, err := os.ReadDir(dir)
		if err != nil {
			t.Fatalf("ReadDir(%s): %v", dir, err)
		}
		fset := token.NewFileSet()
		for _, entry := range entries {
			if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".go") {
				continue
			}
			fullPath := filepath.Join(dir, entry.Name())
			file, parseErr := parser.ParseFile(
				fset,
				fullPath,
				nil,
				parser.ImportsOnly,
			)
			if parseErr != nil {
				t.Fatalf("ParseFile(%s): %v", fullPath, parseErr)
			}
			for _, imp := range file.Imports {
				impPath := strings.Trim(imp.Path.Value, `"`)
				for _, bad := range forbidden {
					if impPath == bad {
						t.Errorf(
							"%s still imports forbidden package %q",
							fullPath,
							impPath,
						)
					}
				}
			}
		}
	}
}

func TestDmlastHasNoExportedStructFields(t *testing.T) {
	dir := repoPath(t, "pkg/dmlast")
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("ReadDir(%s): %v", dir, err)
	}

	fset := token.NewFileSet()
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".go") ||
			strings.HasSuffix(entry.Name(), "_test.go") {
			continue
		}
		fullPath := filepath.Join(dir, entry.Name())
		file, parseErr := parser.ParseFile(fset, fullPath, nil, 0)
		if parseErr != nil {
			t.Fatalf("ParseFile(%s): %v", fullPath, parseErr)
		}

		for _, decl := range file.Decls {
			gd, ok := decl.(*ast.GenDecl)
			if !ok {
				continue
			}
			for _, spec := range gd.Specs {
				ts, ok := spec.(*ast.TypeSpec)
				if !ok || !ts.Name.IsExported() {
					continue
				}
				st, ok := ts.Type.(*ast.StructType)
				if !ok || st.Fields == nil {
					continue
				}
				for _, field := range st.Fields.List {
					if len(field.Names) == 0 {
						t.Errorf(
							"%s: exported struct %s has embedded field",
							entry.Name(),
							ts.Name.Name,
						)
						continue
					}
					for _, fn := range field.Names {
						if fn.IsExported() {
							t.Errorf(
								"%s: exported struct %s has exported field %s",
								entry.Name(),
								ts.Name.Name,
								fn.Name,
							)
						}
					}
				}
			}
		}
	}
}

func TestDmlastPublicAPIIsGrammarIndependent(t *testing.T) {
	dir := repoPath(t, "pkg/dmlast")
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("ReadDir(%s): %v", dir, err)
	}

	fset := token.NewFileSet()
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".go") ||
			strings.HasSuffix(entry.Name(), "_test.go") {
			continue
		}
		fullPath := filepath.Join(dir, entry.Name())
		file, parseErr := parser.ParseFile(fset, fullPath, nil, 0)
		if parseErr != nil {
			t.Fatalf("ParseFile(%s): %v", fullPath, parseErr)
		}

		// Collect local aliases for dmlex / antlr in this file.
		leakedPkgs := make(map[string]bool)
		for _, imp := range file.Imports {
			impPath := strings.Trim(imp.Path.Value, `"`)
			if impPath == "github.com/timoschenko/dmltools/pkg/dmlex" ||
				impPath == "github.com/antlr4-go/antlr/v4" {
				name := filepath.Base(impPath)
				if impPath == "github.com/antlr4-go/antlr/v4" {
					name = "antlr"
				}
				if imp.Name != nil {
					name = imp.Name.Name
				}
				leakedPkgs[name] = true
			}
		}
		if len(leakedPkgs) == 0 {
			continue
		}

		checkExpr := func(expr ast.Expr, context string) {
			if expr == nil {
				return
			}
			ast.Inspect(expr, func(n ast.Node) bool {
				sel, ok := n.(*ast.SelectorExpr)
				if !ok {
					return true
				}
				if id, ok := sel.X.(*ast.Ident); ok && leakedPkgs[id.Name] {
					t.Errorf(
						"%s: exported %s references %s.%s",
						entry.Name(),
						context,
						id.Name,
						sel.Sel.Name,
					)
				}
				return true
			})
		}

		for _, decl := range file.Decls {
			switch d := decl.(type) {
			case *ast.FuncDecl:
				if !d.Name.IsExported() {
					continue
				}
				checkExpr(d.Type, "func "+d.Name.Name)
			case *ast.GenDecl:
				for _, spec := range d.Specs {
					switch s := spec.(type) {
					case *ast.TypeSpec:
						if !s.Name.IsExported() {
							continue
						}
						if st, ok := s.Type.(*ast.StructType); ok &&
							st.Fields != nil {
							for _, field := range st.Fields.List {
								// Skip unexported struct fields.
								if len(field.Names) == 0 {
									checkExpr(
										field.Type,
										"embedded field in "+s.Name.Name,
									)
									continue
								}
								for _, fn := range field.Names {
									if fn.IsExported() {
										checkExpr(
											field.Type,
											"field "+s.Name.Name+"."+fn.Name,
										)
									}
								}
							}
						} else {
							checkExpr(s.Type, "type "+s.Name.Name)
						}
					case *ast.ValueSpec:
						for _, n := range s.Names {
							if n.IsExported() {
								checkExpr(s.Type, "value "+n.Name)
							}
						}
					}
				}
			}
		}
	}
}
