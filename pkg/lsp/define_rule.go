// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package lsp

type defineRule struct {
	pattern *globPattern
	entries []defineEntry
}
