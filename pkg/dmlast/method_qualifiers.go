// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package dmlast

// MethodQualifiers holds the optional qualifiers on a DML method.
type MethodQualifiers struct {
	Shared      bool
	Independent bool
	Startup     bool
	Memoized    bool
	Inline      bool
}
