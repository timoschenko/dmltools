// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package test_dmlex

import (
	"fmt"
	"runtime"
	"strings"
	"testing"

	"github.com/timoschenko/dmltools/pkg/dmlast"
)

const CODE_ALL_METHODS_METHODS_COUNT = 32
const CODE_ALL_METHODS = `
//     method commented_m     ()                                                                                                      { }
/*     method commentedi_m    ()                                                                                                      { } */
       method m               ()                                                                                                      { }
       method m_1a            (int a)                                                                                                 { }
       method m_2a            (int a, int b)                                                                                          { }
       method m_3a            (int a, int b, int b)                                                                                   { }
       method m_1r            ()                                             -> (int)                                                 { }
       method m_2r            ()                                             -> (int, int)                                            { }
       method m_3r            ()                                             -> (int, int, int)                                       { }
       method m_1a_1r         (int a)                                        -> (int)                                                 { }
       method m_1a_2r         (int a)                                        -> (int, int)                                            { }
       method m_1a_3r         (int a)                                        -> (int, int, int)                                       { }
       method m_3ac           (const foo_t a1, foo_t *a2, foo_t ** const a3)                                                          { }
       method m_3rc           ()                                             -> (const foo_t, foo_t *, foo_t ** const)                { }
       method m_t             ()                                                                                       throws         { }
       method m_1r_t          ()                                             -> (int)                                  throws         { }
       method m_1a_2r_t       (int a)                                        -> (int, int)                             throws         { }
       method m_1r_d          ()                                             -> (int)                                         default { }
       method m_1a_2r_d       (int a)                                        -> (int, int)                                    default { }
       method m_1r_d_t        ()                                             -> (int)                                  throws default { }
       method m_1a_2r_d_t     (int a)                                        -> (int, int)                             throws default { }
inline method inline_m        ()                                                                                                      { }
inline method inline_m_1ia    (inline ai)                                                                                             { }
inline method inline_m_2ia    (inline ai, inline bi)                                                                                  { }
inline method inline_m_2a_2ia (int a, inline ai, int b, inline bi)                                                                    { }
       method BAD_m_1a_1ia    (int a, inline ai)                                                                                      { }

       independent startup memoized  method m_memoized()                                                                              { }
       independent startup           method m_startup()                                                                               { }
       independent                   method m_independent()                                                                           { }

shared independent startup memoized  method m_shared_memoized()                                                                       { }
shared independent startup           method m_shared_startup()                                                                        { }
shared independent                   method m_shared_independent()                                                                    { }

template tmpl {
	method t_m() { }

	shared method t_shared();
}
`

func collectMethods(
	t *testing.T,
	code string,
	filename string,
) map[string]dmlast.MethodDecl {
	t.Helper()

	f := dmlast.ParseString(filename, code, dmlast.ParseFull)
	if f.HasSyntaxErrors() {
		t.Fatalf("unexpected syntax errors: %+v", f.Diagnostics())
	}
	methods := make(map[string]dmlast.MethodDecl)
	for m := range dmlast.Preorder[dmlast.MethodDecl](dmlast.NewInspector(f)) {
		if m.Name() == nil {
			continue
		}
		if _, exists := methods[m.Name().Name()]; exists {
			t.Errorf("Method '%s' already defined", m.Name().Name())
		} else {
			methods[m.Name().Name()] = m
		}
	}
	return methods
}

func assertAllMethodsCount(
	t *testing.T,
	expected int,
	label string,
	pred func(dmlast.MethodDecl) bool,
) {
	t.Helper()

	_, filename, _, _ := runtime.Caller(1)
	methods := collectMethods(t, CODE_ALL_METHODS, filename)
	found := 0
	for _, m := range methods {
		if pred(m) {
			found++
		}
	}
	if found != expected {
		t.Errorf("Found %d '%s' tags but expected %d", found, label, expected)
	}
}

func TestSimpleMethod(t *testing.T) {
	t.Parallel()

	const EXPECTED_METHOD_NAME = "fancyname"
	_, filename, _, _ := runtime.Caller(0)
	const CODE = `dml 1.4;

	// A simple method
	method fancyname() {
	}`

	methods := collectMethods(t, CODE, filename)
	methodsCount := len(methods)
	if methodsCount != 1 {
		if methodsCount == 0 {
			fmt.Println("No methods were found.")
		} else {
			for name := range methods {
				t.Fatalf("Too many methods: '%s'", name)
			}
		}
	} else {
		for name := range methods {
			if name != EXPECTED_METHOD_NAME {
				t.Fatalf(
					"Method '%s' is unexpected, need '%s'",
					name,
					EXPECTED_METHOD_NAME,
				)
			}
		}
	}
}

func TestAllMethodsSimple(t *testing.T) {
	t.Parallel()

	_, filename, _, _ := runtime.Caller(0)
	methods := collectMethods(t, CODE_ALL_METHODS, filename)
	methodsCount := len(methods)
	if methodsCount != CODE_ALL_METHODS_METHODS_COUNT {
		if methodsCount == 0 {
			fmt.Println("No methods were found.")
		} else {
			t.Fatalf(
				"Too many methods %d, but expected %d",
				methodsCount,
				CODE_ALL_METHODS_METHODS_COUNT,
			)
		}
	}
}

func TestAllMethodsCheckThrows(t *testing.T) {
	t.Parallel()
	assertAllMethodsCount(t, 5, "throws", func(m dmlast.MethodDecl) bool {
		return m.Throws()
	})
}

func TestAllMethodsCheckDefault(t *testing.T) {
	t.Parallel()
	assertAllMethodsCount(t, 4, "default", func(m dmlast.MethodDecl) bool {
		return m.IsDefault()
	})
}

func TestAllMethodsCheckShared(t *testing.T) {
	t.Parallel()
	assertAllMethodsCount(t, 3+1, "shared", func(m dmlast.MethodDecl) bool {
		return m.Qualifiers().IsShared()
	})
}

func TestAllMethodsCheckIndependent(t *testing.T) {
	t.Parallel()
	assertAllMethodsCount(
		t,
		3+3,
		"independent",
		func(m dmlast.MethodDecl) bool {
			return m.Qualifiers().IsIndependent()
		},
	)
}

func TestAllMethodsCheckStartup(t *testing.T) {
	t.Parallel()
	assertAllMethodsCount(t, 2+2, "startup", func(m dmlast.MethodDecl) bool {
		return m.Qualifiers().IsStartup()
	})
}

func TestAllMethodsCheckMemoized(t *testing.T) {
	t.Parallel()
	assertAllMethodsCount(t, 2, "memoized", func(m dmlast.MethodDecl) bool {
		return m.Qualifiers().IsMemoized()
	})
}

func TestAllMethodsCheckInline(t *testing.T) {
	t.Parallel()
	assertAllMethodsCount(t, 4, "inline", func(m dmlast.MethodDecl) bool {
		return m.Qualifiers().IsInline()
	})
}

func buildLookupMap(list []string) map[string]struct{} {
	lookup := make(map[string]struct{}, len(list))
	for _, v := range list {
		lookup[v] = struct{}{}
	}
	return lookup
}

func TestAllMethodsRetuns(t *testing.T) {
	t.Parallel()

	EXPECTED_OUTPUTS := map[string][]string{
		"m_1r":        {"int"},
		"m_2r":        {"int", "int"},
		"m_3r":        {"int", "int", "int"},
		"m_1a_1r":     {"int"},
		"m_1a_2r":     {"int", "int"},
		"m_1a_3r":     {"int", "int", "int"},
		"m_3rc":       {"const foo_t", "foo_t*", "foo_t**const"},
		"m_1r_t":      {"int"},
		"m_1a_2r_t":   {"int", "int"},
		"m_1r_d":      {"int"},
		"m_1a_2r_d":   {"int", "int"},
		"m_1r_d_t":    {"int"},
		"m_1a_2r_d_t": {"int", "int"},
	}

	_, filename, _, _ := runtime.Caller(0)
	methods := collectMethods(t, CODE_ALL_METHODS, filename)

	for methodName, m := range methods {
		expectRets := 0
		if strings.Contains(methodName, "_1r") {
			expectRets = 1
		} else if strings.Contains(methodName, "_2r") {
			expectRets = 2
		} else if strings.Contains(methodName, "_3r") {
			expectRets = 3
		}
		if len(m.Results()) == 0 {
			if expectRets != 0 {
				t.Errorf(
					"Method '%s' has zero returns but expects %d",
					methodName,
					expectRets,
				)
			}
			continue
		}
		if len(m.Results()) != expectRets {
			t.Errorf(
				"Method '%s' has %d returns but expects %d",
				methodName,
				len(m.Results()),
				expectRets,
			)
		}
		expectedOutputs, ok := EXPECTED_OUTPUTS[methodName]
		if !ok {
			t.Errorf("Method '%s' has not in EXPECTED_OUTPUTS", methodName)
			continue
		}
		lookupMap := buildLookupMap(expectedOutputs)
		for i, res := range m.Results() {
			name := dmlast.FormatType(res.Type())
			if _, ok := lookupMap[name]; !ok {
				t.Errorf(
					"Method '%s' return '%s' but expected '%s'",
					methodName,
					name,
					expectedOutputs[i],
				)
			}
		}
	}
}
