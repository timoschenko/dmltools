// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package dmlast

// ParamAssignOp identifies the assignment operator on a `param` declaration.
type ParamAssignOp uint8

const (
	ParamAssignNone ParamAssignOp = iota
	ParamAssign                   // =
	ParamNewAssign                // :=
	ParamDefault                  // default
	ParamNewDefault               // :default
)
