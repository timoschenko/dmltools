// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package dmlast

// StorageKind identifies the storage duration of a variable declaration.
type StorageKind uint8

const (
	StorageLocal StorageKind = iota
	StorageStatic
	StorageSession
	StorageSaved
)
