// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package lsp

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/timoschenko/dmltools/pkg/dmlast"
)

func cleanCommentGroup(cg dmlast.CommentGroup) string {
	if cg == nil {
		return ""
	}
	list := cg.List()
	if len(list) == 0 {
		return ""
	}
	var lines []string
	for _, c := range list {
		if c == nil {
			continue
		}
		text := strings.TrimSpace(c.Text())
		switch {
		case strings.HasPrefix(text, "//"):
			body := strings.TrimLeft(text, "/")
			body = strings.TrimPrefix(body, " ")
			lines = append(lines, strings.TrimRight(body, " \t\r"))
		case strings.HasPrefix(text, "/*"):
			lines = append(lines, cleanBlockComment(text)...)
		default:
			lines = append(lines, strings.TrimRight(text, " \t\r"))
		}
	}
	return trimBlankLines(lines)
}

func cleanBlockComment(raw string) []string {
	body := strings.TrimPrefix(raw, "/*")
	if strings.HasPrefix(body, "*") && !strings.HasPrefix(body, "*/") {
		body = strings.TrimPrefix(body, "*")
	}
	body = strings.TrimSuffix(body, "*/")
	rawLines := strings.Split(body, "\n")
	out := make([]string, 0, len(rawLines))
	for i, line := range rawLines {
		trimmed := strings.TrimRight(line, " \t\r")
		if i > 0 {
			left := strings.TrimLeft(trimmed, " \t")
			if after, ok := strings.CutPrefix(left, "*"); ok {
				trimmed = strings.TrimPrefix(after, " ")
			} else {
				trimmed = left
			}
		} else {
			trimmed = strings.TrimPrefix(trimmed, " ")
		}
		out = append(out, trimmed)
	}
	return out
}

func trimBlankLines(lines []string) string {
	start := 0
	for start < len(lines) && strings.TrimSpace(lines[start]) == "" {
		start++
	}
	end := len(lines)
	for end > start && strings.TrimSpace(lines[end-1]) == "" {
		end--
	}
	if start >= end {
		return ""
	}
	return strings.Join(lines[start:end], "\n")
}

func unquoteDMLString(raw string) string {
	if unquoted, err := strconv.Unquote(raw); err == nil {
		return unquoted
	}
	if len(raw) >= 2 && raw[0] == '"' && raw[len(raw)-1] == '"' {
		return raw[1 : len(raw)-1]
	}
	return strings.Trim(raw, `"'`)
}

func extractObjectDescText(desc dmlast.Expr) string {
	if desc == nil {
		return ""
	}
	switch e := desc.(type) {
	case dmlast.BasicLit:
		if e.TokenKind() == dmlast.TokenStringLiteral {
			return unquoteDMLString(e.Value())
		}
	case dmlast.BinaryExpr:
		if e.Op() == dmlast.TokenAdd {
			return extractObjectDescText(e.Left()) +
				extractObjectDescText(e.Right())
		}
	}
	return ""
}

func combineSymbolDoc(cg dmlast.CommentGroup, inlineDesc string) string {
	comment := cleanCommentGroup(cg)
	desc := strings.TrimSpace(inlineDesc)
	switch {
	case comment == "":
		return desc
	case desc == "" || comment == desc:
		return comment
	default:
		return comment + "\n\n" + desc
	}
}

func formatMethodDetail(n dmlast.MethodDecl) string {
	if n == nil {
		return "method"
	}
	var sb strings.Builder
	q := n.Qualifiers()
	if q.IsShared() {
		sb.WriteString("shared ")
	}
	if q.IsIndependent() {
		sb.WriteString("independent ")
	}
	if q.IsStartup() {
		sb.WriteString("startup ")
	}
	if q.IsMemoized() {
		sb.WriteString("memoized ")
	}
	if q.IsInline() {
		sb.WriteString("inline ")
	}
	sb.WriteString("method(")
	writeParamVarList(&sb, n.Params())
	sb.WriteByte(')')
	if res := n.Results(); len(res) > 0 {
		sb.WriteString(" -> (")
		writeParamVarList(&sb, res)
		sb.WriteByte(')')
	}
	if n.Throws() {
		sb.WriteString(" throws")
	}
	if n.IsDefault() {
		sb.WriteString(" default")
	}
	return sb.String()
}

func writeParamVarList(sb *strings.Builder, params []dmlast.ParamVar) {
	wrote := false
	for _, p := range params {
		if p == nil {
			continue
		}
		if wrote {
			sb.WriteString(", ")
		}
		wrote = true
		part := formatTypedBinding(p, p.IsInline())
		if part == "" {
			part = "_"
		}
		sb.WriteString(part)
	}
}

func formatTypedBinding(tb dmlast.TypedBinding, isInline bool) string {
	if tb == nil {
		return ""
	}
	typStr := dmlast.FormatFieldType(tb.Type())
	if typStr == "" && isInline {
		typStr = "inline"
	}
	name := ""
	if tb.Name() != nil && !tb.Name().IsPlaceholder() {
		name = tb.Name().Name()
	}
	switch {
	case typStr != "" && name != "":
		return typStr + " " + name
	case typStr != "":
		return typStr
	default:
		return name
	}
}

func formatParamDetail(n dmlast.ParamDecl) string {
	if n == nil {
		return "param"
	}
	if n.IsAuto() {
		return "param : auto"
	}
	if n.Type() != nil {
		if typ := dmlast.FormatFieldType(n.Type()); typ != "" {
			return "param : " + typ
		}
	}
	return "param"
}

func formatObjectDetail(src *dmlast.Source, n dmlast.ObjectDecl) string {
	if n == nil {
		return ""
	}
	kind := n.ObjectKind().String()
	dims := n.Dims()
	if len(dims) == 0 {
		return kind
	}
	var sb strings.Builder
	sb.WriteString(kind)
	for _, d := range dims {
		if d == nil {
			continue
		}
		sb.WriteByte('[')
		switch {
		case d.IsEllipsis():
			sb.WriteString("...")
		case d.Bound() != nil && src != nil && d.Bound().Span().IsValid():
			sb.WriteString(strings.TrimSpace(src.Text(d.Bound().Span())))
		}
		sb.WriteByte(']')
	}
	return sb.String()
}

func formatTemplateDetail(tmpls []string) string {
	if len(tmpls) == 0 {
		return "template"
	}
	return fmt.Sprintf("template is (%s)", strings.Join(tmpls, ", "))
}

func formatHookDetail(params []dmlast.FieldVar) string {
	var sb strings.Builder
	sb.WriteString("hook(")
	wrote := false
	for _, p := range params {
		if p == nil {
			continue
		}
		part := formatTypedBinding(p, false)
		if part == "" {
			continue
		}
		if wrote {
			sb.WriteString(", ")
		}
		wrote = true
		sb.WriteString(part)
	}
	sb.WriteByte(')')
	return sb.String()
}

func formatFieldVarType(fv dmlast.FieldVar) string {
	if fv == nil {
		return ""
	}
	return dmlast.FormatFieldType(fv.Type())
}

func formatVarDetail(storage string, fv dmlast.FieldVar) string {
	typ := formatFieldVarType(fv)
	switch {
	case storage != "" && typ != "":
		return storage + " " + typ
	case storage != "":
		return storage
	default:
		return typ
	}
}

func formatExternDetail(n dmlast.ExternDecl) string {
	if n == nil {
		return "extern"
	}
	prefix := "extern"
	if n.IsTypedef() {
		prefix = "extern typedef"
	}
	return formatVarDetail(prefix, n.Var())
}
