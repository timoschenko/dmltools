// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package dmlast

// MethodQualifiers holds the optional qualifiers on a DML method.
type MethodQualifiers struct {
	shared      bool
	independent bool
	startup     bool
	memoized    bool
	inline      bool
}

// IsShared reports whether the method is declared `shared`.
func (q MethodQualifiers) IsShared() bool { return q.shared }

// IsIndependent reports whether the method is declared `independent`.
func (q MethodQualifiers) IsIndependent() bool { return q.independent }

// IsStartup reports whether the method is declared `startup`.
func (q MethodQualifiers) IsStartup() bool { return q.startup }

// IsMemoized reports whether the method is declared `memoized`.
func (q MethodQualifiers) IsMemoized() bool { return q.memoized }

// IsInline reports whether the method is declared `inline`.
func (q MethodQualifiers) IsInline() bool { return q.inline }
