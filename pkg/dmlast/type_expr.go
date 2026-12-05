// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package dmlast

import (
	"io"
	"strconv"
	"strings"
)

// TypeExpr is implemented by all C/DML type expression nodes.
type TypeExpr interface {
	Node
	typeNode()
}

// IsBuiltinTypeName reports whether name is a built-in DML/C primitive or
// fixed-width integer type name.
func IsBuiltinTypeName(name string) bool {
	switch name {
	case "bool", "size_t", "ssize_t", "uintptr_t", "intptr_t":
		return true
	case "uint8_t", "uint16_t", "uint32_t", "uint64_t",
		"int8_t", "int16_t", "int32_t", "int64_t":
		return true
	}
	return isBitWidthIntType(name)
}

func isBitWidthIntType(name string) bool {
	var rest string
	switch {
	case strings.HasPrefix(name, "uint"):
		rest = name[4:]
	case strings.HasPrefix(name, "int"):
		rest = name[3:]
	default:
		return false
	}
	if len(rest) == 0 || rest[0] == '0' {
		return false
	}
	bits, err := strconv.Atoi(rest)
	return err == nil && bits >= 1 && bits <= 64
}

// IsCompositeType reports whether t is a composite DML type (struct, union,
// layout, or bitfields) that can contain member fields.
func IsCompositeType(t TypeExpr) bool {
	base := unwrapType(t)
	switch base.(type) {
	case *StructType, *UnionType, *LayoutType, *BitfieldsType:
		return true
	default:
		return false
	}
}

// CompositeMembers returns the member fields of t if t (or its inner base
// type) is a struct, union, layout, or bitfields type.
func CompositeMembers(t TypeExpr) []*FieldVar {
	base := unwrapType(t)
	switch v := base.(type) {
	case *StructType:
		return v.Fields
	case *UnionType:
		return v.Fields
	case *LayoutType:
		return v.Fields
	case *BitfieldsType:
		return v.Fields
	default:
		return nil
	}
}

func unwrapType(t TypeExpr) TypeExpr {
	for t != nil {
		switch v := t.(type) {
		case *QualifiedType:
			t = v.Elem
		case *PointerType:
			t = v.Elem
		case *VectType:
			t = v.Elem
		case *ArrayType:
			t = v.Elem
		case *FuncType:
			t = v.Elem
		default:
			return t
		}
	}
	return nil
}

// FormatType returns a compact canonical string representation of t matching
// dmlint's existing C/DML type formatting conventions (e.g. "const int*",
// "foo_t**const", "uint32[16]").
func FormatType(t TypeExpr) string {
	var sb strings.Builder
	_ = formatType(&sb, t, false)
	return sb.String()
}

func formatType(w io.Writer, t TypeExpr, includeArrays bool) error {
	if t == nil {
		return nil
	}
	switch v := t.(type) {
	case *NamedType:
		return formatNamedType(w, v)
	case *QualifiedType:
		return formatQualifiedType(w, v, includeArrays)
	case *PointerType:
		if err := formatType(w, v.Elem, includeArrays); err != nil {
			return err
		}
		_, err := io.WriteString(w, "*")
		return err
	case *VectType:
		if !hasFormattedType(v.Elem, includeArrays) {
			_, err := io.WriteString(w, "vect")
			return err
		}
		if err := formatType(w, v.Elem, includeArrays); err != nil {
			return err
		}
		_, err := io.WriteString(w, " vect")
		return err
	case *ArrayType:
		if err := formatType(w, v.Elem, includeArrays); err != nil {
			return err
		}
		if !includeArrays {
			return nil
		}
		return writeWrapped(w, "[", v.LenText, "]")
	case *FuncType:
		return formatType(w, v.Elem, includeArrays)
	case *StructType:
		return formatTaggedType(w, "struct", v.Tag)
	case *UnionType:
		return formatTaggedType(w, "union", v.Tag)
	case *LayoutType:
		_, err := io.WriteString(w, "layout")
		return err
	case *BitfieldsType:
		_, err := io.WriteString(w, "bitfields")
		return err
	case *SequenceType:
		if v.Template != nil {
			return writeWrapped(w, "sequence(", v.Template.Name, ")")
		}
		_, err := io.WriteString(w, "sequence")
		return err
	case *HookType:
		return formatHookType(w, v, includeArrays)
	case *TypeofType:
		_, err := io.WriteString(w, "typeof")
		return err
	default:
		return nil
	}
}

func hasFormattedType(t TypeExpr, includeArrays bool) bool {
	for t != nil {
		switch v := t.(type) {
		case *NamedType:
			return v.Sign != "" || (v.Name != nil && v.Name.Name != "")
		case *QualifiedType:
			if v.Const {
				return true
			}
			t = v.Elem
		case *ArrayType:
			if includeArrays {
				return true
			}
			t = v.Elem
		case *FuncType:
			t = v.Elem
		case *PointerType, *VectType, *StructType, *UnionType,
			*LayoutType, *BitfieldsType, *SequenceType, *HookType,
			*TypeofType:
			return true
		default:
			return false
		}
	}
	return false
}

func formatNamedType(w io.Writer, v *NamedType) error {
	if v.Sign != "" {
		if _, err := io.WriteString(w, v.Sign); err != nil {
			return err
		}
		if v.Name == nil {
			return nil
		}
		if _, err := io.WriteString(w, " "); err != nil {
			return err
		}
	}
	if v.Name != nil {
		_, err := io.WriteString(w, v.Name.Name)
		return err
	}
	return nil
}

func formatQualifiedType(
	w io.Writer,
	v *QualifiedType,
	includeArrays bool,
) error {
	if !v.Const {
		return formatType(w, v.Elem, includeArrays)
	}
	if !hasFormattedType(v.Elem, includeArrays) {
		_, err := io.WriteString(w, "const")
		return err
	}
	switch v.Elem.(type) {
	case *PointerType, *VectType:
		if err := formatType(w, v.Elem, includeArrays); err != nil {
			return err
		}
		_, err := io.WriteString(w, "const")
		return err
	default:
		if _, err := io.WriteString(w, "const "); err != nil {
			return err
		}
		return formatType(w, v.Elem, includeArrays)
	}
}

func formatTaggedType(w io.Writer, kw string, tag *Ident) error {
	if _, err := io.WriteString(w, kw); err != nil {
		return err
	}
	if tag == nil {
		return nil
	}
	if _, err := io.WriteString(w, " "); err != nil {
		return err
	}
	_, err := io.WriteString(w, tag.Name)
	return err
}

func writeWrapped(w io.Writer, prefix, mid, suffix string) error {
	if _, err := io.WriteString(w, prefix); err != nil {
		return err
	}
	if _, err := io.WriteString(w, mid); err != nil {
		return err
	}
	_, err := io.WriteString(w, suffix)
	return err
}

func formatHookType(w io.Writer, v *HookType, includeArrays bool) error {
	if _, err := io.WriteString(w, "hook("); err != nil {
		return err
	}
	wroteParam := false
	for _, p := range v.Params {
		if p == nil {
			continue
		}
		hasType := hasFormattedType(p.Type, includeArrays)
		hasName := p.Name != nil && p.Name.Name != "" &&
			!p.Name.IsPlaceholder()
		if !hasType && !hasName {
			continue
		}
		if wroteParam {
			if _, err := io.WriteString(w, ", "); err != nil {
				return err
			}
		}
		wroteParam = true
		if hasType {
			if err := formatType(w, p.Type, includeArrays); err != nil {
				return err
			}
			if hasName {
				if _, err := io.WriteString(w, " "); err != nil {
					return err
				}
			}
		}
		if hasName {
			if _, err := io.WriteString(w, p.Name.Name); err != nil {
				return err
			}
		}
	}
	_, err := io.WriteString(w, ")")
	return err
}

// FormatFieldType returns the display type string for a struct/layout/bitfields
// member field, including array dimensions and concise composite/typeof labels.
func FormatFieldType(t TypeExpr) string {
	var sb strings.Builder
	base := unwrapType(t)
	switch base.(type) {
	case *StructType, *UnionType, *LayoutType, *BitfieldsType, *TypeofType:
		_ = formatType(&sb, base, true)
	default:
		_ = formatType(&sb, t, true)
	}
	return sb.String()
}
