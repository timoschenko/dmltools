// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package lsp

import (
	"slices"
	"strings"

	"github.com/timoschenko/dmltools/pkg/dmlast"
	"go.lsp.dev/protocol"
)

type completionContextKind uint8

const (
	completionSuppress completionContextKind = iota
	completionImportPath
	completionDesignatedField
	completionMember
	completionTemplate
	completionOverride
	completionImplement
	completionLogKind
	completionLogGroup
	completionBitorder
	completionVersion
	completionProvisional
	completionStructTag
	completionType
	completionObjectHeader
	completionIsOnly
	completionInDirective
	completionMethodHeader
	completionParamHeader
	completionTopLevelDecl
	completionObjectDecl
	completionStmt
	completionExpr
)

type overrideTargetKind uint8

const (
	overrideNone overrideTargetKind = iota
	overrideParam
	overrideMethod
	overrideObject
)

type lexRegionKind uint8

const (
	lexCode lexRegionKind = iota
	lexLineComment
	lexBlockComment
	lexCCodeBlock
	lexCharLiteral
	lexStringLiteral
)

type lexRegion struct {
	kind               lexRegionKind
	stringOpenOffset   int
	stringContentStart int
}

type braceKind uint8

const (
	braceTopLevel braceKind = iota
	braceTemplate
	braceInEach
	braceObject
	braceMethod
	braceBlockStmt
	braceCompositeType
	braceInitializer
)

type braceFrame struct {
	kind       braceKind
	openTok    dmlast.Token
	ownerName  string
	isInEach   bool
	objectKind dmlast.ObjectKind
}

type memberStep struct {
	name     string
	castType string
	indexed  bool
	called   bool
}

type completionContext struct {
	kind                   completionContextKind
	prefix                 string
	replaceRange           protocol.Range
	scope                  *Scope
	enclosingObj           *Symbol
	memberExpr             dmlast.Expr
	memberFallbackSteps    []memberStep
	isArrow                bool
	designatedCur          dmlast.Cursor
	designatedBaseToks     []dmlast.Token
	existingFields         map[string]struct{}
	existingTemplates      map[string]struct{}
	selfTemplateName       string
	overrideKind           overrideTargetKind
	overrideObjKind        dmlast.ObjectKind
	isInObjectExt          bool
	structTagKind          string
	importTypedPath        string
	importDirPrefix        string
	importSegPrefix        string
	importHasTrailingSlash bool
}

func scanLexicalRegion(content string, byteOffset int) lexRegion {
	limit := min(max(byteOffset, 0), len(content))
	state := lexCode
	strOpen := -1
	strStart := -1

	for i := 0; i < limit; {
		ch := content[i]
		switch state {
		case lexCode:
			if ch == '/' && i+1 < limit {
				if content[i+1] == '/' {
					state = lexLineComment
					i += 2
					continue
				}
				if content[i+1] == '*' {
					state = lexBlockComment
					i += 2
					continue
				}
			}
			if ch == '%' && i+1 < limit && content[i+1] == '{' {
				state = lexCCodeBlock
				i += 2
				continue
			}
			if ch == '"' {
				state = lexStringLiteral
				strOpen = i
				strStart = i + 1
				i++
				continue
			}
			if ch == '\'' {
				state = lexCharLiteral
				i++
				continue
			}
			i++

		case lexLineComment:
			if ch == '\n' {
				state = lexCode
			}
			i++

		case lexBlockComment:
			if ch == '*' && i+1 < limit && content[i+1] == '/' {
				state = lexCode
				i += 2
				continue
			}
			i++

		case lexCCodeBlock:
			if ch == '%' && i+1 < limit && content[i+1] == '}' {
				state = lexCode
				i += 2
				continue
			}
			i++

		case lexCharLiteral:
			if ch == '\\' {
				i += 2
				continue
			}
			if ch == '\'' || ch == '\n' {
				state = lexCode
			}
			i++

		case lexStringLiteral:
			if ch == '\\' {
				i += 2
				continue
			}
			if ch == '"' || ch == '\n' {
				state = lexCode
				strOpen = -1
				strStart = -1
			}
			i++
		}
	}

	return lexRegion{
		kind:               state,
		stringOpenOffset:   strOpen,
		stringContentStart: strStart,
	}
}

func extractWordPrefix(
	line string,
	byteCol int,
) (prefix string, startByte, endByte int) {
	col := min(max(byteCol, 0), len(line))
	startByte = col
	for startByte > 0 && isIdentChar(line[startByte-1]) {
		startByte--
	}
	if startByte > 0 && line[startByte-1] == '#' &&
		(startByte-1 == 0 || !isIdentChar(line[startByte-2])) {
		startByte--
	}
	endByte = col
	for endByte < len(line) && isIdentChar(line[endByte]) {
		endByte++
	}
	return line[startByte:col], startByte, endByte
}

func singleLineUTF16Range(
	line string,
	lineNum uint32,
	startByte, endByte int,
) protocol.Range {
	s := min(max(startByte, 0), len(line))
	e := min(max(endByte, s), len(line))
	return protocol.Range{
		Start: protocol.Position{
			Line:      lineNum,
			Character: dmlast.UTF16Len(line[:s]),
		},
		End: protocol.Position{
			Line:      lineNum,
			Character: dmlast.UTF16Len(line[:e]),
		},
	}
}

func isTriggerAllowed(
	ctx protocol.CompletionContext,
	cctx completionContext,
) bool {
	if ctx.TriggerKind != protocol.CompletionTriggerKindTriggerCharacter ||
		ctx.TriggerCharacter == nil {
		return true
	}
	switch *ctx.TriggerCharacter {
	case ">":
		return cctx.kind == completionMember && cctx.isArrow
	case `"`, "/":
		return cctx.kind == completionImportPath
	case ".":
		return cctx.kind == completionMember ||
			cctx.kind == completionDesignatedField
	default:
		return true
	}
}

func classifyCompletionContext(
	fsCache *FsCache,
	wf *workspaceFile,
	pos protocol.Position,
	compCtx protocol.CompletionContext,
) completionContext {
	if wf == nil || wf.AST == nil || wf.AST.IsDML12() {
		return completionContext{kind: completionSuppress}
	}
	src := wf.AST.Source()
	if src == nil {
		return completionContext{kind: completionSuppress}
	}
	content := src.Content()

	var byteOffset int
	var ok bool
	if wf.Buf != nil {
		byteOffset, ok = fsCache.byteOffsetForHash(
			wf.CanonPath,
			content,
			wf.Buf.Hash(),
			pos,
		)
	} else {
		byteOffset, ok = fsCache.ByteOffsetAt(wf.CanonPath, content, pos)
	}
	if !ok {
		return completionContext{kind: completionSuppress}
	}

	lineIdx := int(pos.Line)
	if lineIdx < 0 || lineIdx >= src.LineCount() {
		return completionContext{kind: completionSuppress}
	}
	line := src.LineText(lineIdx + 1)
	byteCol := utf16ColToByteCol(line, pos.Character)

	lex := scanLexicalRegion(content, byteOffset)
	switch lex.kind {
	case lexLineComment, lexBlockComment, lexCCodeBlock, lexCharLiteral:
		return completionContext{kind: completionSuppress}
	case lexStringLiteral:
		cctx := classifyImportStringContext(
			wf,
			content,
			line,
			pos.Line,
			byteOffset,
			byteCol,
			lex,
		)
		if !isTriggerAllowed(compCtx, cctx) {
			return completionContext{kind: completionSuppress}
		}
		return cctx
	}

	prefix, startByte, endByte := extractWordPrefix(line, byteCol)
	lineStartOffset := byteOffset - byteCol
	wordStartOffset := lineStartOffset + startByte
	wordEndOffset := lineStartOffset + endByte
	replaceRange := singleLineUTF16Range(line, pos.Line, startByte, endByte)

	// Guard against ellipsis (".." / "...") and float literals ("123.").
	if startByte > 0 && line[startByte-1] == '.' {
		if startByte >= 2 && line[startByte-2] == '.' {
			return completionContext{kind: completionSuppress}
		}
		if startByte >= 2 && isDigitChar(line[startByte-2]) &&
			(startByte == 2 || !isIdentChar(line[startByte-3])) {
			return completionContext{kind: completionSuppress}
		}
	}

	prevToks := collectDefaultTokensBefore(wf.AST.Tokens(), wordStartOffset)

	stack := buildBraceStack(prevToks)
	curBrace := braceTopLevel
	if len(stack) > 0 {
		curBrace = stack[len(stack)-1].kind
	}
	scope := resolveScopeForCompletion(wf, pos, stack)
	enclosingObj := enclosingObjectForCompletion(wf, scope, stack)

	cctx := classifyTokensContext(
		wf,
		prevToks,
		stack,
		curBrace,
		scope,
		enclosingObj,
		prefix,
		replaceRange,
		wordStartOffset,
		wordEndOffset,
		pos,
	)
	if !isTriggerAllowed(compCtx, cctx) {
		return completionContext{kind: completionSuppress}
	}
	return cctx
}

func isDigitChar(ch byte) bool {
	return ch >= '0' && ch <= '9'
}

func classifyImportStringContext(
	wf *workspaceFile,
	content string,
	line string,
	lineNum uint32,
	byteOffset int,
	byteCol int,
	lex lexRegion,
) completionContext {
	if lex.stringOpenOffset < 0 || lex.stringContentStart < 0 {
		return completionContext{kind: completionSuppress}
	}
	prevToks := collectDefaultTokensBefore(
		wf.AST.Tokens(),
		lex.stringOpenOffset,
	)
	if len(prevToks) == 0 ||
		prevToks[len(prevToks)-1].Kind() != dmlast.TokenImport {
		return completionContext{kind: completionSuppress}
	}

	typedPath := ""
	if byteOffset >= lex.stringContentStart && byteOffset <= len(content) {
		typedPath = content[lex.stringContentStart:byteOffset]
	}

	// Keep replacement strictly within the current line segment after the last '/'.
	lineStartOffset := byteOffset - byteCol
	segStartInLine := max(0, lex.stringContentStart-lineStartOffset)
	dirPrefix := ""
	segPrefix := typedPath
	if slashIdx := strings.LastIndexByte(typedPath, '/'); slashIdx >= 0 {
		dirPrefix = typedPath[:slashIdx+1]
		segPrefix = typedPath[slashIdx+1:]
		segStartInLine = max(
			segStartInLine,
			(lex.stringContentStart+slashIdx+1)-lineStartOffset,
		)
	}

	segEndInLine := byteCol
	for segEndInLine < len(line) {
		ch := line[segEndInLine]
		if ch == '"' || ch == '/' {
			break
		}
		if ch == '\\' && segEndInLine+1 < len(line) {
			segEndInLine += 2
			continue
		}
		segEndInLine++
	}

	return completionContext{
		kind:   completionImportPath,
		prefix: segPrefix,
		replaceRange: singleLineUTF16Range(
			line,
			lineNum,
			segStartInLine,
			segEndInLine,
		),
		importTypedPath: typedPath,
		importDirPrefix: dirPrefix,
		importSegPrefix: segPrefix,
		importHasTrailingSlash: segEndInLine < len(line) &&
			line[segEndInLine] == '/',
	}
}

func collectDefaultTokensBefore(
	tokens []dmlast.Token,
	offset int,
) []dmlast.Token {
	var out []dmlast.Token
	for _, tok := range tokens {
		if tok.Kind() <= dmlast.TokenEOF {
			continue
		}
		if tok.Channel() != dmlast.ChannelDefault {
			continue
		}
		if tok.Span().End() > offset {
			break
		}
		out = append(out, tok)
	}
	return out
}

func objectKindFromToken(k dmlast.TokenKind) (dmlast.ObjectKind, bool) {
	switch k {
	case dmlast.TokenBank:
		return dmlast.ObjectBank, true
	case dmlast.TokenRegister:
		return dmlast.ObjectRegister, true
	case dmlast.TokenField:
		return dmlast.ObjectField, true
	case dmlast.TokenGroup:
		return dmlast.ObjectGroup, true
	case dmlast.TokenPort:
		return dmlast.ObjectPort, true
	case dmlast.TokenAttribute:
		return dmlast.ObjectAttribute, true
	case dmlast.TokenConnect:
		return dmlast.ObjectConnect, true
	case dmlast.TokenEvent:
		return dmlast.ObjectEvent, true
	case dmlast.TokenImplement:
		return dmlast.ObjectImplement, true
	case dmlast.TokenInterface:
		return dmlast.ObjectInterface, true
	case dmlast.TokenSubdevice:
		return dmlast.ObjectSubdevice, true
	default:
		return dmlast.ObjectUnknown, false
	}
}

func isStmtBoundaryToken(k dmlast.TokenKind) bool {
	switch k {
	case dmlast.TokenSemi,
		dmlast.TokenLbrace,
		dmlast.TokenLbraceNew,
		dmlast.TokenRbrace:
		return true
	default:
		return false
	}
}

func lastClauseStart(tokens []dmlast.Token) int {
	for i, tok := range slices.Backward(tokens) {
		if isStmtBoundaryToken(tok.Kind()) {
			return i + 1
		}
	}
	return 0
}

func buildBraceStack(tokens []dmlast.Token) []braceFrame {
	var stack []braceFrame
	parenDepth := 0
	brackDepth := 0

	for i, tok := range tokens {
		k := tok.Kind()
		switch k {
		case dmlast.TokenLparen:
			parenDepth++
		case dmlast.TokenRparen:
			if parenDepth > 0 {
				parenDepth--
			}
		case dmlast.TokenLbrack:
			brackDepth++
		case dmlast.TokenRbrack:
			if brackDepth > 0 {
				brackDepth--
			}
		case dmlast.TokenLbrace, dmlast.TokenLbraceNew:
			enclosing := braceTopLevel
			if len(stack) > 0 {
				enclosing = stack[len(stack)-1].kind
			}
			frame := classifyOpenBrace(tokens[:i], tok, enclosing)
			stack = append(stack, frame)
		case dmlast.TokenRbrace:
			if len(stack) > 0 {
				stack = stack[:len(stack)-1]
			}
		}
	}
	return stack
}

func classifyOpenBrace(
	before []dmlast.Token,
	openTok dmlast.Token,
	enclosing braceKind,
) braceFrame {
	clauseStart := lastClauseStart(before)
	clause := before[clauseStart:]
	if len(clause) == 0 {
		if enclosing == braceMethod || enclosing == braceBlockStmt {
			return braceFrame{kind: braceBlockStmt, openTok: openTok}
		}
		return braceFrame{kind: enclosing, openTok: openTok}
	}

	if openTok.Kind() == dmlast.TokenLbraceNew {
		name := findMethodNameInClause(clause)
		return braceFrame{
			kind:      braceMethod,
			openTok:   openTok,
			ownerName: name,
		}
	}

	first := clause[0].Kind()
	if first == dmlast.TokenHashIf || first == dmlast.TokenHashElse {
		return braceFrame{kind: enclosing, openTok: openTok}
	}

	if enclosing == braceMethod || enclosing == braceBlockStmt {
		// Check for local composite type body: `local struct { ... }`
		for _, t := range clause {
			switch t.Kind() {
			case dmlast.TokenStruct,
				dmlast.TokenUnion,
				dmlast.TokenLayout,
				dmlast.TokenBitfields:
				if !hasTokenKind(clause, dmlast.TokenAssign) {
					return braceFrame{
						kind:    braceCompositeType,
						openTok: openTok,
					}
				}
			}
		}
		last := clause[len(clause)-1].Kind()
		if last == dmlast.TokenAssign ||
			last == dmlast.TokenComma ||
			last == dmlast.TokenLbrace ||
			last == dmlast.TokenLparen {
			return braceFrame{kind: braceInitializer, openTok: openTok}
		}
		return braceFrame{kind: braceBlockStmt, openTok: openTok}
	}

	// Top-level, template, object, or in-each enclosing scope.
	if isMethodDefHeaderClause(clause) {
		return braceFrame{
			kind:      braceMethod,
			openTok:   openTok,
			ownerName: findMethodNameInClause(clause),
		}
	}
	if first == dmlast.TokenTemplate {
		name := ""
		if len(clause) >= 2 {
			name = clause[1].Text()
		}
		return braceFrame{
			kind:      braceTemplate,
			openTok:   openTok,
			ownerName: name,
		}
	}
	if len(clause) >= 2 && first == dmlast.TokenIn &&
		clause[1].Kind() == dmlast.TokenEach {
		return braceFrame{
			kind:     braceInEach,
			openTok:  openTok,
			isInEach: true,
		}
	}
	for idx, t := range clause {
		if okKind, isObj := objectKindFromToken(t.Kind()); isObj {
			name := ""
			if idx+1 < len(clause) {
				name = clause[idx+1].Text()
			}
			return braceFrame{
				kind:       braceObject,
				openTok:    openTok,
				ownerName:  name,
				objectKind: okKind,
			}
		}
	}
	for _, t := range clause {
		switch t.Kind() {
		case dmlast.TokenStruct,
			dmlast.TokenUnion,
			dmlast.TokenLayout,
			dmlast.TokenBitfields:
			if !hasTokenKind(clause, dmlast.TokenAssign) &&
				!hasTokenKind(clause, dmlast.TokenNewAssign) {
				return braceFrame{
					kind:    braceCompositeType,
					openTok: openTok,
				}
			}
		}
	}
	if hasTokenKind(clause, dmlast.TokenAssign) ||
		hasTokenKind(clause, dmlast.TokenNewAssign) {
		return braceFrame{kind: braceInitializer, openTok: openTok}
	}
	return braceFrame{kind: enclosing, openTok: openTok}
}

func findMethodNameInClause(clause []dmlast.Token) string {
	for i, t := range clause {
		if t.Kind() == dmlast.TokenMethod && i+1 < len(clause) {
			return clause[i+1].Text()
		}
	}
	return ""
}

func hasTokenKind(tokens []dmlast.Token, k dmlast.TokenKind) bool {
	for _, t := range tokens {
		if t.Kind() == k {
			return true
		}
	}
	return false
}

func resolveScopeForCompletion(
	wf *workspaceFile,
	pos protocol.Position,
	stack []braceFrame,
) *Scope {
	if wf == nil || wf.Symbols == nil || wf.Symbols.GlobalScope == nil {
		return nil
	}
	scope := wf.Symbols.GlobalScope.EnclosingScope(pos)
	if scope == nil {
		scope = wf.Symbols.GlobalScope
	}
	src := wf.AST.Source()
	if src == nil {
		return scope
	}
	// When an unclosed '{' causes ANTLR to terminate a scope before pos,
	// descend along the open brace stack into the exact child scope
	// containing each brace's opening token.
	for _, frame := range stack {
		if !frame.openTok.Span().IsValid() {
			continue
		}
		openPos := toProtoRange(src, frame.openTok.Span()).Start
		var best *Scope
		for _, child := range scope.Children {
			if frameMatchesChildScope(frame, openPos, child) {
				best = child
			}
		}
		if best != nil {
			scope = best
			// ForStmt / IterStmt / AfterStmt wrap a body BlockStmt inside an
			// outer header ScopeBlock; descend into the body block as well.
			if frame.kind == braceBlockStmt {
				for _, sub := range scope.Children {
					if sub != nil && sub.Kind == ScopeBlock &&
						sub.Range.Start == openPos &&
						positionLess(openPos, sub.Range.End) {
						scope = sub
						break
					}
				}
			}
		}
	}
	return scope
}

func frameMatchesChildScope(
	frame braceFrame,
	openPos protocol.Position,
	child *Scope,
) bool {
	if child == nil ||
		!positionLessOrEqual(child.Range.Start, openPos) ||
		!positionLess(openPos, child.Range.End) {
		return false
	}
	switch frame.kind {
	case braceObject, braceTemplate:
		if child.Kind != ScopeObject || child.Owner == nil ||
			child.Owner.IsInEach {
			return false
		}
		return frame.ownerName == "" || child.Owner.Name == frame.ownerName
	case braceInEach:
		return child.Kind == ScopeObject &&
			child.Owner != nil && child.Owner.IsInEach
	case braceMethod:
		if child.Kind != ScopeMethod {
			return false
		}
		return child.Owner == nil || frame.ownerName == "" ||
			child.Owner.Name == frame.ownerName
	case braceBlockStmt:
		return child.Kind == ScopeBlock
	default:
		return false
	}
}

func isAncestorSymbol(anc, desc *Symbol) bool {
	if anc == nil || desc == nil {
		return false
	}
	for p := desc.Parent; p != nil; p = p.Parent {
		if p == anc {
			return true
		}
	}
	return false
}

func enclosingObjectForCompletion(
	wf *workspaceFile,
	scope *Scope,
	stack []braceFrame,
) *Symbol {
	var scopeObj *Symbol
	for sc := scope; sc != nil; sc = sc.Parent {
		if sc.Kind == ScopeObject && sc.Owner != nil {
			scopeObj = sc.Owner
			break
		}
	}

	var stackObj *Symbol
	if wf != nil && wf.Symbols != nil && wf.Symbols.GlobalScope != nil {
		var cur *Symbol
		for _, f := range stack {
			switch f.kind {
			case braceTemplate:
				if f.ownerName == "" {
					continue
				}
				if sym, ok := wf.Symbols.GlobalScope.Symbols[f.ownerName]; ok &&
					sym != nil {
					cur = sym
					stackObj = sym
				}
			case braceObject:
				if f.ownerName == "" {
					continue
				}
				var next *Symbol
				if cur != nil && cur.Children != nil {
					next = cur.Children[f.ownerName]
				}
				if next == nil && cur == nil {
					next = wf.Symbols.GlobalScope.Symbols[f.ownerName]
				}
				if next != nil {
					cur = next
					stackObj = next
				}
			}
		}
	}

	if scopeObj != nil {
		if stackObj != nil && isAncestorSymbol(scopeObj, stackObj) {
			return stackObj
		}
		return scopeObj
	}
	if stackObj != nil {
		return stackObj
	}
	if wf != nil && wf.Symbols != nil {
		return wf.Symbols.DeviceOrGlobalSymbol()
	}
	return nil
}

func classifyTokensContext(
	wf *workspaceFile,
	prevToks []dmlast.Token,
	stack []braceFrame,
	curBrace braceKind,
	scope *Scope,
	enclosingObj *Symbol,
	prefix string,
	replaceRange protocol.Range,
	wordStartOffset int,
	wordEndOffset int,
	pos protocol.Position,
) completionContext {
	base := completionContext{
		prefix:       prefix,
		replaceRange: replaceRange,
		scope:        scope,
		enclosingObj: enclosingObj,
	}

	clauseStart := lastClauseStart(prevToks)
	clause := prevToks[clauseStart:]
	if curBrace == braceMethod || curBrace == braceBlockStmt {
		clause = stripLeadingSwitchOrLabelPrefixes(clause)
	}
	var prev dmlast.Token
	hasPrev := len(prevToks) > 0
	if hasPrev {
		prev = prevToks[len(prevToks)-1]
	}

	// 1. Designated initializer field: `{ .` or `, .` inside initializer
	// or AST DesignatedInit/CompoundLit.
	if hasPrev && prev.Kind() == dmlast.TokenDot {
		beforeDot := prevToks[:len(prevToks)-1]
		if len(beforeDot) > 0 {
			beforeKind := beforeDot[len(beforeDot)-1].Kind()
			if beforeKind == dmlast.TokenLbrace ||
				beforeKind == dmlast.TokenComma {
				return buildDesignatedContext(
					wf,
					base,
					prev,
					beforeDot,
					wordStartOffset,
					wordEndOffset,
				)
			}
		}
		// 2. Member access: `<expr>.`
		return buildMemberContext(wf, base, prev, beforeDot, false)
	}
	if hasPrev && prev.Kind() == dmlast.TokenArrow {
		if isMethodOutArrow(clause, curBrace) {
			base.kind = completionSuppress
			return base
		}
		beforeArrow := prevToks[:len(prevToks)-1]
		return buildMemberContext(wf, base, prev, beforeArrow, true)
	}

	// 3. Header directives before/at top level.
	if len(clause) > 0 {
		if ctx, handled := classifyClauseContext(
			wf,
			base,
			clause,
			curBrace,
			stack,
			pos,
		); handled {
			return ctx
		}
	}

	// 4. Statement / declaration / expression start based on enclosing brace.
	switch curBrace {
	case braceTopLevel:
		if len(clause) == 0 {
			base.kind = completionTopLevelDecl
			return base
		}
		if isOnlyMethodQualifiers(clause) {
			base.kind = completionObjectDecl
			return base
		}
		base.kind = completionExpr
		return base
	case braceTemplate, braceObject, braceInEach:
		if len(clause) == 0 || isOnlyMethodQualifiers(clause) {
			base.kind = completionObjectDecl
			return base
		}
		base.kind = completionExpr
		return base
	case braceCompositeType:
		base.kind = completionType
		return base
	case braceInitializer:
		base.kind = completionExpr
		return base
	case braceMethod, braceBlockStmt:
		if len(clause) == 0 {
			base.kind = completionStmt
			return base
		}
		base.kind = completionExpr
		return base
	default:
		base.kind = completionExpr
		return base
	}
}

func isMethodDefHeaderClause(clause []dmlast.Token) bool {
	if len(clause) < 2 {
		return false
	}
	i := 0
	for i < len(clause) && isMethodQualifierToken(clause[i].Kind()) {
		i++
	}
	return i < len(clause) && clause[i].Kind() == dmlast.TokenMethod
}

func isMethodQualifierToken(k dmlast.TokenKind) bool {
	switch k {
	case dmlast.TokenShared,
		dmlast.TokenIndependent,
		dmlast.TokenStartup,
		dmlast.TokenMemoized,
		dmlast.TokenInline:
		return true
	default:
		return false
	}
}

func isOnlyMethodQualifiers(clause []dmlast.Token) bool {
	if len(clause) == 0 {
		return false
	}
	for _, t := range clause {
		if !isMethodQualifierToken(t.Kind()) {
			return false
		}
	}
	return true
}

func isMethodOutArrow(clause []dmlast.Token, curBrace braceKind) bool {
	if curBrace != braceTopLevel && curBrace != braceObject &&
		curBrace != braceTemplate && curBrace != braceInEach {
		return false
	}
	if len(clause) < 5 || clause[len(clause)-1].Kind() != dmlast.TokenArrow {
		return false
	}
	beforeArrow := clause[:len(clause)-1]
	if beforeArrow[len(beforeArrow)-1].Kind() != dmlast.TokenRparen {
		return false
	}
	depth := 0
	openIdx := -1
	for i, tok := range slices.Backward(beforeArrow) {
		switch tok.Kind() {
		case dmlast.TokenRparen:
			depth++
		case dmlast.TokenLparen:
			depth--
			if depth == 0 {
				openIdx = i
				goto matchedParen
			}
		}
	}
matchedParen:
	if openIdx < 2 {
		return false
	}
	// Expect `[methodQualifiers...] method <objident>` immediately before `(`.
	return isMethodDeclHeaderPrefix(beforeArrow[:openIdx-1])
}

func stripLeadingSwitchOrLabelPrefixes(
	clause []dmlast.Token,
) []dmlast.Token {
	for len(clause) > 0 {
		switch clause[0].Kind() {
		case dmlast.TokenCase:
			colonIdx := findTopLevelCaseColon(clause[1:])
			if colonIdx < 0 {
				return clause
			}
			clause = clause[1+colonIdx+1:]
		case dmlast.TokenDefault:
			if len(clause) >= 2 && clause[1].Kind() == dmlast.TokenColon {
				clause = clause[2:]
				continue
			}
			return clause
		default:
			if len(clause) >= 2 &&
				isNavigableToken(clause[0]) &&
				!clause[0].Kind().IsKeyword() &&
				clause[1].Kind() == dmlast.TokenColon {
				clause = clause[2:]
				continue
			}
			return clause
		}
	}
	return clause
}

func findTopLevelCaseColon(toks []dmlast.Token) int {
	depth := 0
	ternaryDepth := 0
	for i, t := range toks {
		switch t.Kind() {
		case dmlast.TokenLparen, dmlast.TokenLbrack, dmlast.TokenLbrace:
			depth++
		case dmlast.TokenRparen, dmlast.TokenRbrack, dmlast.TokenRbrace:
			if depth > 0 {
				depth--
			}
		case dmlast.TokenQuestion, dmlast.TokenAltQuestion:
			if depth == 0 {
				ternaryDepth++
			}
		case dmlast.TokenColon, dmlast.TokenAltColon:
			if depth == 0 {
				if ternaryDepth > 0 {
					ternaryDepth--
				} else if t.Kind() == dmlast.TokenColon {
					return i
				}
			}
		}
	}
	return -1
}

func findInnermostOpenBraceIndex(beforeDot []dmlast.Token) int {
	depth := 0
	for i, tok := range slices.Backward(beforeDot) {
		switch tok.Kind() {
		case dmlast.TokenRbrace:
			depth++
		case dmlast.TokenLbrace:
			if depth == 0 {
				return i
			}
			depth--
		}
	}
	return -1
}

func buildDesignatedContext(
	wf *workspaceFile,
	base completionContext,
	dotTok dmlast.Token,
	beforeDot []dmlast.Token,
	wordStartOffset int,
	wordEndOffset int,
) completionContext {
	base.kind = completionDesignatedField
	openIdx := findInnermostOpenBraceIndex(beforeDot)
	base.existingFields = collectExistingDesignatedFields(
		beforeDot,
		openIdx,
		wf.AST.Tokens(),
		wordEndOffset,
	)
	base.designatedBaseToks = beforeDot

	if wf.Inspector != nil && openIdx >= 0 &&
		beforeDot[openIdx].Span().IsValid() {
		openBraceStart := beforeDot[openIdx].Span().Start()
		findCompoundLit := func(offset int) (dmlast.Cursor, bool) {
			cur, ok := wf.Inspector.Root().FindByPos(offset)
			if !ok {
				return dmlast.Cursor{}, false
			}
			for cur.Valid() {
				if cl, isCL := cur.Node().(dmlast.CompoundLit); isCL &&
					cl.Span().IsValid() &&
					cl.Span().Start() == openBraceStart {
					return cur, true
				}
				p, hasP := cur.Parent()
				if !hasP {
					break
				}
				cur = p
			}
			return dmlast.Cursor{}, false
		}
		if clCur, ok := findCompoundLit(wordStartOffset); ok {
			base.designatedCur = clCur
		} else if dotTok.Span().IsValid() {
			if clCur, ok := findCompoundLit(dotTok.Span().Start()); ok {
				base.designatedCur = clCur
			}
		}
	}
	return base
}

func collectExistingDesignatedFields(
	beforeDot []dmlast.Token,
	openIdx int,
	allTokens []dmlast.Token,
	wordEndOffset int,
) map[string]struct{} {
	if openIdx < 0 {
		return nil
	}
	fields := make(map[string]struct{})
	bDepth := 0
	for i := openIdx + 1; i+2 < len(beforeDot); i++ {
		switch beforeDot[i].Kind() {
		case dmlast.TokenLbrace:
			bDepth++
		case dmlast.TokenRbrace:
			if bDepth > 0 {
				bDepth--
			}
		case dmlast.TokenDot:
			if bDepth == 0 &&
				beforeDot[i+2].Kind() == dmlast.TokenAssign {
				fields[beforeDot[i+1].Text()] = struct{}{}
			}
		}
	}

	// Also scan remaining fields after wordEndOffset within the same `{ ... }`.
	var afterToks []dmlast.Token
	for _, tok := range allTokens {
		if tok.Kind() <= dmlast.TokenEOF ||
			tok.Channel() != dmlast.ChannelDefault {
			continue
		}
		if tok.Span().Start() < wordEndOffset {
			continue
		}
		afterToks = append(afterToks, tok)
	}
	aDepth := 0
	for i := range afterToks {
		switch afterToks[i].Kind() {
		case dmlast.TokenLbrace:
			aDepth++
		case dmlast.TokenRbrace:
			if aDepth == 0 {
				return fields
			}
			aDepth--
		case dmlast.TokenDot:
			if aDepth == 0 && i+2 < len(afterToks) &&
				afterToks[i+2].Kind() == dmlast.TokenAssign {
				fields[afterToks[i+1].Text()] = struct{}{}
			}
		}
	}
	return fields
}

func buildMemberContext(
	wf *workspaceFile,
	base completionContext,
	opTok dmlast.Token,
	beforeOp []dmlast.Token,
	isArrow bool,
) completionContext {
	base.kind = completionMember
	base.isArrow = isArrow

	if len(beforeOp) > 0 {
		last := beforeOp[len(beforeOp)-1].Kind()
		switch last {
		case dmlast.TokenIdentifier,
			dmlast.TokenThis,
			dmlast.TokenDefault,
			dmlast.TokenTemplate,
			dmlast.TokenRparen,
			dmlast.TokenRbrack:
		default:
			if !last.IsKeyword() {
				base.kind = completionSuppress
				return base
			}
		}
	} else {
		base.kind = completionSuppress
		return base
	}

	if wf.Inspector != nil && opTok.Span().IsValid() {
		cur, found := wf.Inspector.Root().FindByPos(opTok.Span().Start())
		if found {
			for cur.Valid() {
				if me, ok := cur.Node().(dmlast.MemberExpr); ok &&
					me.X() != nil &&
					me.X().Span().End() <= opTok.Span().Start() {
					base.memberExpr = me.X()
					break
				}
				p, ok := cur.Parent()
				if !ok {
					break
				}
				cur = p
			}
		}
		if base.memberExpr == nil && len(beforeOp) > 0 {
			prevTok := beforeOp[len(beforeOp)-1]
			sp := prevTok.Span()
			if sp.IsValid() && sp.End() > sp.Start() {
				if pCur, ok := wf.Inspector.Root().FindByPos(sp.End() - 1); ok {
					for pCur.Valid() {
						if ex, isExpr := pCur.Node().(dmlast.Expr); isExpr {
							if _, isBad := ex.(dmlast.BadNode); !isBad &&
								ex.Span().End() == sp.End() {
								base.memberExpr = ex
							}
						}
						p, hasP := pCur.Parent()
						if !hasP {
							break
						}
						pCur = p
					}
				}
			}
		}
	}

	if base.memberExpr == nil {
		base.memberFallbackSteps = extractMemberStepsFromTokens(beforeOp)
	}
	return base
}

func extractMemberStepsFromTokens(toks []dmlast.Token) []memberStep {
	var rev []memberStep
	i := len(toks) - 1
	for i >= 0 {
		indexed := false
		called := false

		for i >= 0 {
			k := toks[i].Kind()
			if k == dmlast.TokenRbrack {
				indexed = true
				depth := 1
				i--
				for i >= 0 && depth > 0 {
					if toks[i].Kind() == dmlast.TokenRbrack {
						depth++
					} else if toks[i].Kind() == dmlast.TokenLbrack {
						depth--
					}
					i--
				}
				continue
			}
			if k == dmlast.TokenRparen {
				// Could be a call `foo(...)` or parenthesized expr `(a.b)`.
				closeIdx := i
				depth := 1
				i--
				for i >= 0 && depth > 0 {
					if toks[i].Kind() == dmlast.TokenRparen {
						depth++
					} else if toks[i].Kind() == dmlast.TokenLparen {
						depth--
					}
					i--
				}
				if i >= 0 && toks[i].Kind() == dmlast.TokenCast {
					castType := extractCastTypeFromTokens(toks[i+2 : closeIdx])
					if castType != "" {
						rev = append(rev, memberStep{
							castType: castType,
							indexed:  indexed,
						})
						slices.Reverse(rev)
						return rev
					}
					return nil
				}
				if i >= 0 && (toks[i].Kind() == dmlast.TokenIdentifier ||
					toks[i].Kind() == dmlast.TokenDefault ||
					toks[i].Kind().IsKeyword()) {
					called = true
					continue
				}
				// Parenthesized expression `(expr)`: unwrap inner tokens when outermost.
				if len(rev) == 0 && closeIdx-1 > i+1 {
					return extractMemberStepsFromTokens(toks[i+2 : closeIdx])
				}
				return nil
			}
			break
		}

		if i < 0 {
			break
		}
		tok := toks[i]
		if !isNavigableToken(tok) && tok.Kind() != dmlast.TokenThis &&
			tok.Kind() != dmlast.TokenDefault &&
			tok.Kind() != dmlast.TokenTemplate {
			break
		}
		rev = append(rev, memberStep{
			name:    tok.Text(),
			indexed: indexed,
			called:  called,
		})
		i--

		if i >= 0 && (toks[i].Kind() == dmlast.TokenDot ||
			toks[i].Kind() == dmlast.TokenArrow) {
			i--
			continue
		}
		break
	}

	if len(rev) == 0 {
		return nil
	}
	slices.Reverse(rev)
	return rev
}

func extractCastTypeFromTokens(inner []dmlast.Token) string {
	depth := 0
	commaIdx := -1
	for idx, t := range inner {
		switch t.Kind() {
		case dmlast.TokenLparen, dmlast.TokenLbrack, dmlast.TokenLbrace:
			depth++
		case dmlast.TokenRparen, dmlast.TokenRbrack, dmlast.TokenRbrace:
			if depth > 0 {
				depth--
			}
		case dmlast.TokenComma:
			if depth == 0 {
				commaIdx = idx
			}
		}
	}
	if commaIdx < 0 || commaIdx+1 >= len(inner) {
		return ""
	}
	return findTypeNameInDeclTokens(inner[commaIdx+1:])
}

func classifyClauseContext(
	wf *workspaceFile,
	base completionContext,
	clause []dmlast.Token,
	curBrace braceKind,
	stack []braceFrame,
	pos protocol.Position,
) (completionContext, bool) {
	first := clause[0].Kind()
	last := clause[len(clause)-1].Kind()

	// 1. Inside parentheses/brackets: dispatch to whichever delimiter is innermost.
	openParenIdx := findInnermostOpenDelim(
		clause,
		dmlast.TokenLparen,
		dmlast.TokenRparen,
	)
	openBrackIdx := findInnermostOpenDelim(
		clause,
		dmlast.TokenLbrack,
		dmlast.TokenRbrack,
	)
	if openBrackIdx > openParenIdx {
		return classifyOpenBracketContext(base, clause, openBrackIdx), true
	}
	if openParenIdx >= 0 {
		if parenCtx, ok := classifyOpenParenContext(
			wf,
			base,
			clause,
			openParenIdx,
			curBrace,
			stack,
		); ok {
			return parenCtx, true
		}
	}

	// 2. Simple directive headers.
	if len(clause) == 1 {
		switch first {
		case dmlast.TokenDml:
			base.kind = completionVersion
			return base, true
		case dmlast.TokenBitorder:
			base.kind = completionBitorder
			return base, true
		case dmlast.TokenProvisional:
			base.kind = completionProvisional
			return base, true
		case dmlast.TokenDevice,
			dmlast.TokenTemplate,
			dmlast.TokenConstant,
			dmlast.TokenLoggroup,
			dmlast.TokenHeader,
			dmlast.TokenHeader2,
			dmlast.TokenFooter:
			base.kind = completionSuppress
			return base, true
		case dmlast.TokenIn:
			base.kind = completionInDirective
			return base, true
		case dmlast.TokenImplement:
			base.kind = completionImplement
			return base, true
		case dmlast.TokenLog:
			base.kind = completionLogKind
			return base, true
		case dmlast.TokenParam:
			base.kind = completionOverride
			base.overrideKind = overrideParam
			return base, true
		case dmlast.TokenMethod:
			base.kind = completionOverride
			base.overrideKind = overrideMethod
			return base, true
		case dmlast.TokenLocal,
			dmlast.TokenSession,
			dmlast.TokenSaved,
			dmlast.TokenStatic,
			dmlast.TokenTypedef,
			dmlast.TokenExtern,
			dmlast.TokenNew,
			dmlast.TokenSizeoftype:
			base.kind = completionType
			return base, true
		case dmlast.TokenStruct:
			base.kind = completionStructTag
			base.structTagKind = "struct"
			return base, true
		case dmlast.TokenUnion:
			base.kind = completionStructTag
			base.structTagKind = "union"
			return base, true
		case dmlast.TokenIs:
			base.kind = completionTemplate
			if curBrace == braceTemplate {
				base.selfTemplateName = enclosingTemplateName(
					stack,
					base.enclosingObj,
				)
			}
			return base, true
		case dmlast.TokenEach:
			base.kind = completionTemplate
			return base, true
		}
		if okKind, isObj := objectKindFromToken(first); isObj {
			base.kind = completionOverride
			base.overrideKind = overrideObject
			base.overrideObjKind = okKind
			return base, true
		}
	}

	// 3. `provisional a, <cursor>`
	if first == dmlast.TokenProvisional && last == dmlast.TokenComma {
		base.kind = completionProvisional
		return base, true
	}

	// 4. `template <name> ...`
	if first == dmlast.TokenTemplate {
		if len(clause) == 2 && isNavigableToken(clause[1]) {
			// `template foo <cursor>` -> `is`
			base.kind = completionIsOnly
			return base, true
		}
		if last == dmlast.TokenIs {
			base.kind = completionTemplate
			if len(clause) >= 2 {
				base.selfTemplateName = clause[1].Text()
			}
			return base, true
		}
		if hasTokenKind(clause, dmlast.TokenIs) {
			base.kind = completionSuppress
			return base, true
		}
	}

	// 5. `in each <tmpl>` / `in <objKind> <name>`
	if first == dmlast.TokenIn {
		if len(clause) == 2 && clause[1].Kind() == dmlast.TokenEach {
			base.kind = completionTemplate
			return base, true
		}
		if len(clause) == 2 {
			if okKind, isObj := objectKindFromToken(clause[1].Kind()); isObj {
				base.kind = completionOverride
				base.overrideKind = overrideObject
				base.overrideObjKind = okKind
				base.isInObjectExt = true
				return base, true
			}
		}
	}

	// 6. Template references after `is` or `each`.
	if last == dmlast.TokenIs {
		base.kind = completionTemplate
		if curBrace == braceTemplate && clause[0].Kind() == dmlast.TokenIs {
			base.selfTemplateName = enclosingTemplateName(
				stack,
				base.enclosingObj,
			)
		}
		return base, true
	}
	if last == dmlast.TokenEach {
		base.kind = completionTemplate
		return base, true
	}

	// 7. `log kind, level, <loggroup> : ...`
	if first == dmlast.TokenLog && !hasTokenKind(clause, dmlast.TokenColon) {
		commas := countTopCommas(clause)
		if commas == 2 && last == dmlast.TokenComma {
			base.kind = completionLogGroup
			return base, true
		}
	}

	// 8. Method declaration with qualifiers: `shared independent method <name>`
	if isMethodDeclHeaderPrefix(clause) {
		base.kind = completionOverride
		base.overrideKind = overrideMethod
		return base, true
	}
	if isMethodDefHeaderClause(clause) &&
		!hasTokenKind(clause, dmlast.TokenLbrace) &&
		!hasTokenKind(clause, dmlast.TokenLbraceNew) {
		if last == dmlast.TokenRparen || last == dmlast.TokenThrows ||
			last == dmlast.TokenDefault {
			base.kind = completionMethodHeader
			return base, true
		}
	}

	// 9. `param <name> : <type>` or `param <name> <headerKw>`
	if first == dmlast.TokenParam {
		if len(clause) == 2 && last != dmlast.TokenColon {
			base.kind = completionParamHeader
			return base, true
		}
		if last == dmlast.TokenColon {
			base.kind = completionType
			return base, true
		}
	}

	// 10. Struct / union tag anywhere before `{` or declarator.
	if last == dmlast.TokenStruct {
		base.kind = completionStructTag
		base.structTagKind = "struct"
		return base, true
	}
	if last == dmlast.TokenUnion {
		base.kind = completionStructTag
		base.structTagKind = "union"
		return base, true
	}

	if curBrace == braceCompositeType {
		if isTypeModifierOrPrefixToken(last) {
			base.kind = completionType
			return base, true
		}
		base.kind = completionSuppress
		return base, true
	}

	// 11. Type contexts (`new`, `sizeoftype`, `extern typedef`, `local const`, etc.).
	if last == dmlast.TokenNew || last == dmlast.TokenSizeoftype {
		base.kind = completionType
		return base, true
	}
	if isTypeDeclPrefix(clause, curBrace) {
		base.kind = completionType
		return base, true
	}
	if isDeclaratorNameSlot(clause, curBrace) {
		base.kind = completionSuppress
		return base, true
	}

	// 12. Object header (`register r <size/is>`, `bank b <is>`, `@ <expr>`).
	if kind, ok := classifyObjectHeaderContinuation(clause); ok {
		base.kind = kind
		return base, true
	}

	// 13. `constant X <cursor>` (before `=`) suppresses; `constant X = <expr>`
	// falls through to `completionExpr`.
	if first == dmlast.TokenConstant && len(clause) == 2 {
		base.kind = completionSuppress
		return base, true
	}
	_ = pos
	return base, false
}

func enclosingTemplateName(
	stack []braceFrame,
	enclosingObj *Symbol,
) string {
	if enclosingObj != nil && enclosingObj.Kind == SymbolKindTemplate &&
		enclosingObj.Name != "" {
		return enclosingObj.Name
	}
	for _, f := range slices.Backward(stack) {
		if f.kind == braceTemplate && f.ownerName != "" {
			return f.ownerName
		}
	}
	return ""
}

func findInnermostOpenDelim(
	clause []dmlast.Token,
	openKind dmlast.TokenKind,
	closeKind dmlast.TokenKind,
) int {
	depth := 0
	for i, tok := range slices.Backward(clause) {
		switch tok.Kind() {
		case closeKind:
			depth++
		case openKind:
			if depth == 0 {
				return i
			}
			depth--
		}
	}
	return -1
}

func classifyOpenBracketContext(
	base completionContext,
	clause []dmlast.Token,
	openIdx int,
) completionContext {
	before := clause[:openIdx]
	inner := clause[openIdx+1:]

	// Object array dimension: `[in]? <objKind> <name>[<index> < <bound>]`.
	if isObjectArrayBracket(before) {
		if hasTokenKind(inner, dmlast.TokenLt) {
			base.kind = completionExpr
			return base
		}
		base.kind = completionSuppress
		return base
	}

	base.kind = completionExpr
	return base
}

func isObjectArrayBracket(before []dmlast.Token) bool {
	if len(before) < 2 {
		return false
	}
	if before[len(before)-1].Kind() == dmlast.TokenAt {
		return false
	}
	idx := 0
	if before[0].Kind() == dmlast.TokenIn {
		idx = 1
	}
	if idx+1 >= len(before) {
		return false
	}
	if _, isObj := objectKindFromToken(before[idx].Kind()); !isObj {
		return false
	}
	return !hasTokenKind(before, dmlast.TokenSize) &&
		!hasTokenKind(before, dmlast.TokenAt) &&
		!hasTokenKind(before, dmlast.TokenIs)
}

func classifyOpenParenContext(
	wf *workspaceFile,
	base completionContext,
	clause []dmlast.Token,
	openIdx int,
	curBrace braceKind,
	stack []braceFrame,
) (completionContext, bool) {
	if openIdx < 0 {
		return base, false
	}

	// Tokens inside this open `(` at paren depth 0.
	inner := clause[openIdx+1:]
	if openIdx > 0 {
		opener := clause[openIdx-1].Kind()
		switch opener {
		case dmlast.TokenSequence:
			base.kind = completionTemplate
			return base, true
		case dmlast.TokenSizeoftype:
			base.kind = completionType
			return base, true
		case dmlast.TokenCast:
			if countTopCommas(inner) == 1 &&
				(len(inner) == 0 ||
					isTypePrefixAfterComma(inner)) {
				base.kind = completionType
				return base, true
			}
		case dmlast.TokenHook:
			if isAtParamTypePosition(inner) {
				base.kind = completionType
				return base, true
			}
			base.kind = completionSuppress
			return base, true
		}

		// `is (t1, <tmpl>)` or `in each (t1, <tmpl>)`
		if opener == dmlast.TokenIs ||
			(openIdx >= 2 && clause[openIdx-2].Kind() == dmlast.TokenIn &&
				opener == dmlast.TokenEach) {
			base.kind = completionTemplate
			existing := make(map[string]struct{})
			for _, t := range inner {
				if t.Kind() != dmlast.TokenComma {
					existing[t.Text()] = struct{}{}
				}
			}
			base.existingTemplates = existing
			if opener == dmlast.TokenIs {
				if len(clause) >= 2 &&
					clause[0].Kind() == dmlast.TokenTemplate {
					base.selfTemplateName = clause[1].Text()
				} else if curBrace == braceTemplate {
					base.selfTemplateName = enclosingTemplateName(
						stack,
						base.enclosingObj,
					)
				}
			}
			return base, true
		}

		// `method foo(<params>)` or `method foo(...) -> (<results>)`
		if isMethodDefHeaderClause(clause[:openIdx]) &&
			(curBrace == braceTopLevel || curBrace == braceObject ||
				curBrace == braceTemplate || curBrace == braceInEach) {
			if isAtParamTypePosition(inner) {
				base.kind = completionType
				return base, true
			}
			base.kind = completionSuppress
			return base, true
		}
	}

	// `-> (<results>)` in method header
	if openIdx >= 1 && clause[openIdx-1].Kind() == dmlast.TokenArrow &&
		isMethodDefHeaderClause(clause[:openIdx]) {
		if isAtParamTypePosition(inner) {
			base.kind = completionType
			return base, true
		}
		base.kind = completionSuppress
		return base, true
	}

	// Tuple local/session/saved/static declaration: `local (int a, <type> b)`
	if openIdx == 1 {
		switch clause[0].Kind() {
		case dmlast.TokenLocal,
			dmlast.TokenSession,
			dmlast.TokenSaved,
			dmlast.TokenStatic:
			if isAtParamTypePosition(inner) {
				base.kind = completionType
				return base, true
			}
			base.kind = completionSuppress
			return base, true
		}
	}

	// Parenthesized type expression inside method/block e.g. `(local ...)` won't occur,
	// default to expression inside parens.
	_ = wf
	_ = stack
	base.kind = completionExpr
	return base, true
}

func isAtParamTypePosition(inner []dmlast.Token) bool {
	if len(inner) == 0 {
		return true
	}
	lastComma := -1
	depth := 0
	for i, t := range inner {
		switch t.Kind() {
		case dmlast.TokenLparen:
			depth++
		case dmlast.TokenRparen:
			if depth > 0 {
				depth--
			}
		case dmlast.TokenComma:
			if depth == 0 {
				lastComma = i
			}
		}
	}
	seg := inner[lastComma+1:]
	if len(seg) == 0 {
		return true
	}
	last := seg[len(seg)-1].Kind()
	return isTypeModifierOrPrefixToken(last)
}

func isTypePrefixAfterComma(inner []dmlast.Token) bool {
	lastComma := -1
	for i, t := range inner {
		if t.Kind() == dmlast.TokenComma {
			lastComma = i
		}
	}
	if lastComma < 0 {
		return false
	}
	seg := inner[lastComma+1:]
	if len(seg) == 0 {
		return true
	}
	return isTypeModifierOrPrefixToken(seg[len(seg)-1].Kind())
}

func countTopCommas(tokens []dmlast.Token) int {
	depth := 0
	commas := 0
	for _, t := range tokens {
		switch t.Kind() {
		case dmlast.TokenLparen, dmlast.TokenLbrack, dmlast.TokenLbrace:
			depth++
		case dmlast.TokenRparen, dmlast.TokenRbrack, dmlast.TokenRbrace:
			if depth > 0 {
				depth--
			}
		case dmlast.TokenComma:
			if depth == 0 {
				commas++
			}
		}
	}
	return commas
}

func isMethodDeclHeaderPrefix(clause []dmlast.Token) bool {
	if len(clause) == 0 {
		return false
	}
	if clause[len(clause)-1].Kind() != dmlast.TokenMethod {
		return false
	}
	for _, t := range clause[:len(clause)-1] {
		if !t.Kind().IsModifier() {
			return false
		}
	}
	return true
}

func isTypeModifierOrPrefixToken(k dmlast.TokenKind) bool {
	switch k {
	case dmlast.TokenConst,
		dmlast.TokenSigned,
		dmlast.TokenUnsigned,
		dmlast.TokenVolatile,
		dmlast.TokenRestrict,
		dmlast.TokenLong,
		dmlast.TokenShort:
		return true
	default:
		return false
	}
}

func isTypeDeclPrefix(clause []dmlast.Token, curBrace braceKind) bool {
	if len(clause) == 0 {
		return false
	}
	first := clause[0].Kind()
	last := clause[len(clause)-1].Kind()

	if isTypeModifierOrPrefixToken(last) {
		return true
	}

	if curBrace == braceCompositeType {
		// Start of a field declarator inside struct/union/layout/bitfields.
		return len(clause) == 0
	}

	switch first {
	case dmlast.TokenLocal,
		dmlast.TokenSession,
		dmlast.TokenSaved,
		dmlast.TokenStatic,
		dmlast.TokenTypedef:
		return len(clause) == 1
	case dmlast.TokenExtern:
		return len(clause) == 1 ||
			(len(clause) == 2 && last == dmlast.TokenTypedef)
	}
	return false
}

func isDeclaratorNameSlot(clause []dmlast.Token, curBrace braceKind) bool {
	if len(clause) < 2 {
		return false
	}
	if hasTokenKind(clause, dmlast.TokenAssign) ||
		hasTokenKind(clause, dmlast.TokenNewAssign) {
		return false
	}
	first := clause[0].Kind()
	last := clause[len(clause)-1].Kind()
	if isTypeModifierOrPrefixToken(last) {
		return false
	}
	if curBrace == braceCompositeType {
		// Inside composite type body, after at least one type token, user is typing field name.
		return true
	}
	switch first {
	case dmlast.TokenLocal,
		dmlast.TokenSession,
		dmlast.TokenSaved,
		dmlast.TokenStatic,
		dmlast.TokenTypedef:
		return len(clause) >= 2 && last != dmlast.TokenLparen &&
			last != dmlast.TokenComma
	case dmlast.TokenExtern:
		if len(clause) >= 2 && clause[1].Kind() == dmlast.TokenTypedef {
			return len(clause) >= 3
		}
		return len(clause) >= 2
	}
	return false
}

func classifyObjectHeaderContinuation(
	clause []dmlast.Token,
) (completionContextKind, bool) {
	if len(clause) < 2 {
		return completionSuppress, false
	}
	idx := 0
	if clause[0].Kind() == dmlast.TokenIn {
		idx = 1
	}
	if idx+1 >= len(clause) {
		return completionSuppress, false
	}
	objKind, isObj := objectKindFromToken(clause[idx].Kind())
	if !isObj {
		return completionSuppress, false
	}
	last := clause[len(clause)-1].Kind()
	if last == dmlast.TokenSize || last == dmlast.TokenAt ||
		isExprContinuationOp(last) {
		return completionExpr, true
	}
	if hasTokenKind(clause, dmlast.TokenIs) {
		return completionSuppress, true
	}
	if objKind == dmlast.ObjectRegister &&
		!hasTokenKind(clause, dmlast.TokenSize) &&
		!hasTokenKind(clause, dmlast.TokenAt) {
		return completionObjectHeader, true
	}
	return completionIsOnly, true
}

func isExprContinuationOp(k dmlast.TokenKind) bool {
	if !k.IsOperator() {
		return false
	}
	return k != dmlast.TokenInc && k != dmlast.TokenDec &&
		k != dmlast.TokenEllipsis
}
