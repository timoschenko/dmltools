// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package dmlast_test

import (
	"testing"

	"github.com/timoschenko/dmltools/pkg/dmlast"
)

func TestSpanContains(t *testing.T) {
	sp := dmlast.Span{Start: 2, End: 5}
	if !sp.Contains(2) || !sp.Contains(5) || sp.Contains(1) || sp.Contains(6) {
		t.Fatalf("unexpected Span.Contains results for %+v", sp)
	}
}
