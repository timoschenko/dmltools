// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package dmlast

import (
	"reflect"
	"testing"
)

func TestFormatTypeEdgeCases(t *testing.T) {
	intType := &namedType{name: &identNode{name: "int"}}
	cases := []struct {
		name      string
		typ       TypeExpr
		want      string
		wantField string
	}{
		{
			name:      "nil",
			typ:       nil,
			want:      "",
			wantField: "",
		},
		{
			name:      "empty named type",
			typ:       &namedType{},
			want:      "",
			wantField: "",
		},
		{
			name:      "const nil",
			typ:       &qualifiedType{isConst: true},
			want:      "const",
			wantField: "const",
		},
		{
			name:      "non-const qualifier",
			typ:       &qualifiedType{isConst: false, elem: intType},
			want:      "int",
			wantField: "int",
		},
		{
			name:      "bare vect",
			typ:       &vectType{},
			want:      "vect",
			wantField: "vect",
		},
		{
			name:      "int vect",
			typ:       &vectType{elem: intType},
			want:      "int vect",
			wantField: "int vect",
		},
		{
			name: "const int vect",
			typ: &qualifiedType{
				isConst: true,
				elem:    &vectType{elem: intType},
			},
			want:      "int vectconst",
			wantField: "int vectconst",
		},
		{
			name:      "unnamed struct",
			typ:       &structType{},
			want:      "struct",
			wantField: "struct",
		},
		{
			name:      "tagged union",
			typ:       &unionType{tag: &identNode{name: "u"}},
			want:      "union u",
			wantField: "union u",
		},
		{
			name:      "unnamed union",
			typ:       &unionType{},
			want:      "union",
			wantField: "union",
		},
		{
			name:      "bare sequence",
			typ:       &sequenceType{},
			want:      "sequence",
			wantField: "sequence",
		},
		{
			name: "array",
			typ: &arrayType{
				elem:    intType,
				lenText: "4",
			},
			want:      "int",
			wantField: "int[4]",
		},
		{
			name: "pointer to tagged struct",
			typ: &pointerType{
				elem: &structType{tag: &identNode{name: "s"}},
			},
			want:      "struct s*",
			wantField: "struct s",
		},
		{
			name: "hook with mixed params",
			typ: &hookType{
				params: []FieldVar{
					nil,
					&fieldVar{typ: &namedType{}},
					&fieldVar{typ: intType, name: &identNode{name: "_"}},
					&fieldVar{typ: intType, name: &identNode{name: "a"}},
					&fieldVar{name: &identNode{name: "b"}},
				},
			},
			want:      "hook(int, int a, b)",
			wantField: "hook(int, int a, b)",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := FormatType(tc.typ); got != tc.want {
				t.Errorf("FormatType() = %q, want %q", got, tc.want)
			}
			if got := FormatFieldType(tc.typ); got != tc.wantField {
				t.Errorf(
					"FormatFieldType() = %q, want %q",
					got,
					tc.wantField,
				)
			}
		})
	}
}

func TestNodeKindRegistryConsistency(t *testing.T) {
	if got := KindInvalid.String(); got != "Invalid" {
		t.Fatalf("KindInvalid.String() = %q, want Invalid", got)
	}
	if got := NodeKind(255).String(); got != "NodeKind(255)" {
		t.Fatalf("NodeKind(255).String() = %q, want NodeKind(255)", got)
	}
	for k := KindFile; k < numNodeKinds; k++ {
		if nodeKindNames[k] == "" {
			t.Errorf("missing nodeKindNames entry for kind %d", k)
		}
		rt := nodeKindTypes[k]
		if rt == nil {
			t.Errorf("missing nodeKindTypes entry for %s", k)
			continue
		}
		inst := reflect.New(rt.Elem()).Interface().(Node)
		if inst.Kind() != k {
			t.Errorf(
				"type %s reports Kind() = %v, want %v",
				rt,
				inst.Kind(),
				k,
			)
		}
	}
}
