// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package dmlast_test

import (
	"testing"

	"github.com/timoschenko/dmltools/pkg/dmlast"
)

func TestSpanContains(t *testing.T) {
	sp := dmlast.NewSpan(2, 5)
	if sp.Start() != 2 || sp.End() != 5 {
		t.Fatalf("unexpected Span bounds: (%d, %d)", sp.Start(), sp.End())
	}
	if !sp.Contains(2) || !sp.Contains(5) || sp.Contains(1) || sp.Contains(6) {
		t.Fatalf("unexpected Span.Contains results for %+v", sp)
	}
}
