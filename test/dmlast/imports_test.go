// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package dmlast_test

import (
	"testing"

	"github.com/timoschenko/dmltools/pkg/dmlast"
)

func TestResolveImportPath(t *testing.T) {
	resolved, ok := dmlast.ResolveImportPath(
		"/ws/sub/a.dml",
		"./b.dml",
		[]string{"/ws/inc"},
		func(p string) bool { return p == "/ws/sub/b.dml" },
	)
	if !ok || resolved != "/ws/sub/b.dml" {
		t.Fatalf("ResolveImportPath = (%q, %v)", resolved, ok)
	}
}
