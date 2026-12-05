// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package dmlast

//go:generate stringer -type=ObjectKind -linecomment

// ObjectKind classifies DML object declarations.
type ObjectKind uint8

const (
	ObjectUnknown   ObjectKind = iota // object
	ObjectBank                        // bank
	ObjectRegister                    // register
	ObjectField                       // field
	ObjectGroup                       // group
	ObjectPort                        // port
	ObjectConnect                     // connect
	ObjectImplement                   // implement
	ObjectInterface                   // interface
	ObjectAttribute                   // attribute
	ObjectEvent                       // event
	ObjectSubdevice                   // subdevice
)
