// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package lsp

type includeRule struct {
	pattern *globPattern
	paths   []string
}
