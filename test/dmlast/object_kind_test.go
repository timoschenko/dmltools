// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package dmlast_test

import (
	"testing"

	"github.com/timoschenko/dmltools/pkg/dmlast"
)

func TestObjectKindString(t *testing.T) {
	cases := []struct {
		kind dmlast.ObjectKind
		want string
	}{
		{dmlast.ObjectUnknown, "object"},
		{dmlast.ObjectBank, "bank"},
		{dmlast.ObjectRegister, "register"},
		{dmlast.ObjectField, "field"},
		{dmlast.ObjectGroup, "group"},
		{dmlast.ObjectPort, "port"},
		{dmlast.ObjectConnect, "connect"},
		{dmlast.ObjectImplement, "implement"},
		{dmlast.ObjectInterface, "interface"},
		{dmlast.ObjectAttribute, "attribute"},
		{dmlast.ObjectEvent, "event"},
		{dmlast.ObjectSubdevice, "subdevice"},
	}
	for _, tc := range cases {
		if got := tc.kind.String(); got != tc.want {
			t.Errorf("%d.String() = %q, want %q", tc.kind, got, tc.want)
		}
	}
}
