// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package lsp

var topLevelKeywords = []string{
	"dml",
	"provisional",
	"device",
	"bitorder",
	"import",
	"export",
	"template",
	"constant",
	"loggroup",
	"typedef",
	"extern",
	"header",
	"footer",
	"bank",
	"register",
	"field",
	"group",
	"port",
	"connect",
	"implement",
	"interface",
	"attribute",
	"event",
	"subdevice",
	"param",
	"method",
	"inline",
	"shared",
	"independent",
	"startup",
	"memoized",
	"session",
	"saved",
	"hook",
	"in",
	"is",
	"error",
	"#if",
	"#else",
}

var objectBodyKeywords = []string{
	"bank",
	"register",
	"field",
	"group",
	"port",
	"connect",
	"implement",
	"interface",
	"attribute",
	"event",
	"subdevice",
	"param",
	"method",
	"inline",
	"shared",
	"independent",
	"startup",
	"memoized",
	"session",
	"saved",
	"hook",
	"in",
	"is",
	"error",
	"#if",
	"#else",
}

var objectHeaderKeywords = []string{
	"size",
	"is",
}

var isOnlyKeywords = []string{
	"is",
}

var inDirectiveKeywords = []string{
	"each",
	"bank",
	"register",
	"field",
	"group",
	"port",
	"connect",
	"implement",
	"interface",
	"attribute",
	"event",
	"subdevice",
}

var methodHeaderKeywords = []string{
	"throws",
	"default",
}

var paramHeaderKeywords = []string{
	"default",
	"auto",
}

var stmtKeywords = []string{
	"local",
	"session",
	"saved",
	"static",
	"if",
	"else",
	"for",
	"foreach",
	"while",
	"do",
	"switch",
	"case",
	"default",
	"break",
	"continue",
	"return",
	"goto",
	"log",
	"assert",
	"error",
	"warning",
	"after",
	"try",
	"catch",
	"throw",
	"delete",
	"call",
	"inline",
	"#if",
	"#else",
	"#foreach",
	"#select",
}

var exprKeywords = []string{
	"cast",
	"defined",
	"each",
	"in",
	"new",
	"select",
	"sizeof",
	"sizeoftype",
	"stringify",
	"typeof",
	"true",
	"false",
	"NULL",
	"undefined",
}

var typeKeywords = []string{
	"const",
	"signed",
	"unsigned",
	"struct",
	"union",
	"layout",
	"bitfields",
	"sequence",
	"hook",
	"typeof",
	"vect",
	"void",
}

var builtinPrimitiveTypes = []string{
	"bool",
	"char",
	"double",
	"float",
	"int",
	"int8",
	"int16",
	"int32",
	"int64",
	"int8_t",
	"int16_t",
	"int32_t",
	"int64_t",
	"intptr_t",
	"long",
	"short",
	"size_t",
	"ssize_t",
	"uint1",
	"uint8",
	"uint16",
	"uint32",
	"uint64",
	"uint8_t",
	"uint16_t",
	"uint32_t",
	"uint64_t",
	"uintptr_t",
}

var logKindKeywords = []string{
	"info",
	"warning",
	"error",
	"spec_viol",
	"unimpl",
	"critical",
}

var bitorderKeywords = []string{
	"be",
	"le",
}

var provisionalFeatures = []string{
	"explicit_param_decls",
	"simics_util_vect",
	"explicit_method_decls",
	"explicit_object_extensions",
}
