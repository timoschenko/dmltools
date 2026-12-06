// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package lsp

import "github.com/timoschenko/dmltools/pkg/printer"

// FormatConfig holds compiled formatting settings for textDocument/formatting.
type FormatConfig struct {
	Enable     bool
	LineLength int
	Fast       bool
}

// RawFormatConfig represents uncompiled JSON formatting settings for dmlsp.
type RawFormatConfig struct {
	Enable     *bool `json:"enable"`
	LineLength *int  `json:"lineLength"`
	Fast       *bool `json:"fast"`
}

// DefaultFormatConfig returns the default formatting settings.
func DefaultFormatConfig() FormatConfig {
	return FormatConfig{
		Enable:     false,
		LineLength: printer.DefaultLineCap,
		Fast:       false,
	}
}
