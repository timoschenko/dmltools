// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package lsp

// RawConfig represents the uncompiled JSON configuration for dmlsp.
type RawConfig struct {
	Include map[string][]string               `json:"include"`
	Define  map[string]map[string]DefineValue `json:"define"`
	Format  *RawFormatConfig                  `json:"format"`
}
