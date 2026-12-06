// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

// Package dmlast provides a stable, grammar-independent Abstract Syntax Tree
// (AST), token stream, source position index, diagnostic model, and parser API
// for the Device Modeling Language (DML 1.4).
//
// # Design Overview
//
// Package dmlast wraps pkg/dmlex and the underlying ANTLR4 parser so callers
// (such as pkg/lsp and cmd/dmltag) are insulated from grammar refactorings in
// grammar/dml/dml.g4:
//
//   - Sealed AST node interfaces with unexported backing structs implementing
//     [Node], [Decl], [Stmt], [Expr], and [TypeExpr], alongside shared
//     capability interfaces ([Documented], [Named], [Templated],
//     [DeclContainer], [StmtContainer], [CompositeType], [TaggedType],
//     [WrappedType], [Typed], [TypedBinding], [IterStmt], [BadNode], and
//     others) to minimize type casting.
//   - Compact byte-offset [Span] values and small value structs ([Position],
//     [LineColRange], [Token], [MethodQualifiers]) paired with an immutable
//     [Source] index supporting zero-copy slicing, 1-based line/column lookup,
//     and 0-based UTF-16 LSP coordinates.
//   - First-class [Token] slices with grammar-independent [TokenKind] values and
//     O(1) token indices on [TokenNode] leaves.
//   - Preceding [CommentGroup] doc-comment attachment on [Documented]
//     declarations.
//   - Pre-indexed [Inspector] and [Cursor] traversal with [NodeKind] bitmask
//     filtering, zero-cast generic helpers ([Preorder], [PreorderCursors],
//     [Enclosing], [As]), [Inspect], and [WalkFunc].
//   - Configurable [ParseMode] ([ParseFull], [ParseDeclsOnly],
//     [ParseImportsOnly]) and [BadNode] fallback nodes ([BadDecl], [BadStmt],
//     [BadExpr], [BadType]).
//
// Slices returned by AST node getters alias immutable AST storage and must not
// be modified by callers.
package dmlast
