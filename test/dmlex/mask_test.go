// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package test_dmlex

import (
	"errors"
	"fmt"
)

// Sentinel errors representing mask categories for dmlex syntax error tests,
// inspected via errors.Is.
var (
	ErrMaskUnformattedSyntaxError = errors.New("unformatted syntax error")
	ErrMaskPostProcessing         = errors.New("post-processing syntax error")
	ErrMaskProvisionalFeature     = errors.New(
		"provisional feature syntax error",
	)
	ErrMaskGrammarSimplification = errors.New("grammar simplification")
)

// Masked represents a known discrepancy mask on a syntax error test case.
type Masked interface {
	error
	Reason() string
}

// MaskCategory classifies why a syntax error test case is currently masked.
type MaskCategory struct {
	err    error
	reason string
}

// Error implements the error interface.
func (m MaskCategory) Error() string {
	return fmt.Sprintf("%s: %s", m.err.Error(), m.reason)
}

// Reason returns the human-readable explanation for the mask.
func (m MaskCategory) Reason() string {
	return m.reason
}

// Unwrap returns the sentinel category error for errors.Is matching.
func (m MaskCategory) Unwrap() error {
	return m.err
}

// MaskUnformattedSyntaxError marks a test case where the parser detects a
// syntax error, but pkg/dmlex currently emits raw ANTLR output instead of the
// target human-readable SyntaxErrorInfo.
func MaskUnformattedSyntaxError(currentActualMsg string) Masked {
	return MaskCategory{
		err:    ErrMaskUnformattedSyntaxError,
		reason: currentActualMsg,
	}
}

// MaskPostProcessing marks a test case whose syntax is valid under dml.g4,
// while dmlc rejects its usage during post-processing, AST, or semantic checks.
func MaskPostProcessing(reason string) Masked {
	return MaskCategory{
		err:    ErrMaskPostProcessing,
		reason: reason,
	}
}

// MaskProvisionalFeature marks a test case where dml.g4 parses provisional
// syntax unconditionally without checking provisional header activation.
func MaskProvisionalFeature(reason string) Masked {
	return MaskCategory{
		err:    ErrMaskProvisionalFeature,
		reason: reason,
	}
}

// MaskGrammarSimplification marks a test case intentionally accepted by a
// simplified dml.g4 lexer or parser rule.
func MaskGrammarSimplification(reason string) Masked {
	return MaskCategory{
		err:    ErrMaskGrammarSimplification,
		reason: reason,
	}
}
