// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package lsp

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math"
	"strconv"
	"strings"
)

// DefineKind identifies the literal kind of a configured -D define value.
type DefineKind uint8

const (
	// DefineNull represents JSON null, which undefines an inherited define.
	DefineNull DefineKind = iota
	DefineBool
	DefineInt
	DefineFloat
	DefineString
)

// DefineValue represents a typed compile-time -D parameter value or undefine.
type DefineValue struct {
	kind    DefineKind
	boolVal bool
	intVal  int64
	fltVal  float64
	strVal  string
}

// NullDefine returns a DefineValue representing an explicit undefine (null).
func NullDefine() DefineValue {
	return DefineValue{kind: DefineNull}
}

// BoolDefine returns a boolean DefineValue.
func BoolDefine(v bool) DefineValue {
	return DefineValue{kind: DefineBool, boolVal: v}
}

// IntDefine returns an integer DefineValue.
func IntDefine(v int64) DefineValue {
	return DefineValue{kind: DefineInt, intVal: v}
}

// FloatDefine returns a floating-point DefineValue.
func FloatDefine(v float64) DefineValue {
	return DefineValue{kind: DefineFloat, fltVal: v}
}

// StringDefine returns a string DefineValue.
func StringDefine(v string) DefineValue {
	return DefineValue{kind: DefineString, strVal: v}
}

// Kind returns the DefineKind of v.
func (v DefineValue) Kind() DefineKind {
	return v.kind
}

// IsNull reports whether v represents an explicit undefine (null).
func (v DefineValue) IsNull() bool {
	return v.kind == DefineNull
}

// Bool returns the boolean value and true if v is DefineBool.
func (v DefineValue) Bool() (bool, bool) {
	if v.kind != DefineBool {
		return false, false
	}
	return v.boolVal, true
}

// Int returns the integer value and true if v is DefineInt.
func (v DefineValue) Int() (int64, bool) {
	if v.kind != DefineInt {
		return 0, false
	}
	return v.intVal, true
}

// Float returns the float64 value and true if v is DefineFloat.
func (v DefineValue) Float() (float64, bool) {
	if v.kind != DefineFloat {
		return 0, false
	}
	return v.fltVal, true
}

// StringVal returns the string value and true if v is DefineString.
func (v DefineValue) StringVal() (string, bool) {
	if v.kind != DefineString {
		return "", false
	}
	return v.strVal, true
}

// DMLLiteral formats v as a DML literal string (or "" for DefineNull).
func (v DefineValue) DMLLiteral() string {
	switch v.kind {
	case DefineBool:
		return strconv.FormatBool(v.boolVal)
	case DefineInt:
		return strconv.FormatInt(v.intVal, 10)
	case DefineFloat:
		return strconv.FormatFloat(v.fltVal, 'g', -1, 64)
	case DefineString:
		return strconv.Quote(v.strVal)
	default:
		return ""
	}
}

// UnmarshalJSON decodes a DML literal JSON value (bool, number, string, null).
func (v *DefineValue) UnmarshalJSON(data []byte) error {
	trimmed := bytes.TrimSpace(data)
	if len(trimmed) == 0 {
		return fmt.Errorf("empty define value")
	}

	switch {
	case bytes.Equal(trimmed, []byte("null")):
		*v = NullDefine()
		return nil
	case bytes.Equal(trimmed, []byte("true")):
		*v = BoolDefine(true)
		return nil
	case bytes.Equal(trimmed, []byte("false")):
		*v = BoolDefine(false)
		return nil
	case trimmed[0] == '"':
		var s string
		if err := json.Unmarshal(trimmed, &s); err != nil {
			return fmt.Errorf("invalid string define value: %w", err)
		}
		*v = StringDefine(s)
		return nil
	case trimmed[0] == '{' || trimmed[0] == '[':
		return fmt.Errorf(
			"define value must be string, number, bool, or null",
		)
	}

	dec := json.NewDecoder(bytes.NewReader(trimmed))
	dec.UseNumber()
	var num json.Number
	if err := dec.Decode(&num); err != nil {
		return fmt.Errorf("invalid define value %s: %w", string(trimmed), err)
	}

	numStr := num.String()
	if !strings.ContainsAny(numStr, ".eE") {
		if iv, err := num.Int64(); err == nil {
			*v = IntDefine(iv)
			return nil
		}
	}
	fv, err := num.Float64()
	if err != nil || math.IsNaN(fv) || math.IsInf(fv, 0) {
		return fmt.Errorf("invalid numeric define value %q", numStr)
	}
	*v = FloatDefine(fv)
	return nil
}

// MarshalJSON encodes v back to its JSON literal representation.
func (v DefineValue) MarshalJSON() ([]byte, error) {
	switch v.kind {
	case DefineNull:
		return []byte("null"), nil
	case DefineBool:
		return json.Marshal(v.boolVal)
	case DefineInt:
		return json.Marshal(v.intVal)
	case DefineFloat:
		return json.Marshal(v.fltVal)
	case DefineString:
		return json.Marshal(v.strVal)
	default:
		return nil, fmt.Errorf("unknown DefineKind %d", v.kind)
	}
}
