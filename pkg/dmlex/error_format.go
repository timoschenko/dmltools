// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package dmlex

import (
	"slices"
	"strconv"
	"strings"

	"github.com/antlr4-go/antlr/v4"
)

const (
	mismatchedInputPrefix = "mismatched input "
	extraneousInputPrefix = "extraneous input "
	noViableAltPrefix     = "no viable alternative at input "
	syntaxErrorAtPrefix   = "syntax error at "
	expectingSeparator    = " expecting "
)

func formatSyntaxErrorMessage(
	recognizer antlr.Recognizer,
	offendingSymbol any,
	msg string,
	e antlr.RecognitionException,
) string {
	if noViable, ok := e.(*antlr.NoViableAltException); ok && noViable != nil {
		return formatNoViableAlt(recognizer, offendingSymbol, msg)
	}
	if after, ok := strings.CutPrefix(msg, mismatchedInputPrefix); ok {
		return syntaxErrorAtPrefix + formatExpectingSuffix(recognizer, after)
	}
	if after, ok := strings.CutPrefix(msg, extraneousInputPrefix); ok {
		return extraneousInputPrefix +
			formatExpectingSuffix(recognizer, after)
	}
	if after, ok := strings.CutPrefix(msg, noViableAltPrefix); ok {
		return syntaxErrorAtPrefix + after
	}
	return msg
}

func formatNoViableAlt(
	recognizer antlr.Recognizer,
	offendingSymbol any,
	fallbackMsg string,
) string {
	rawQuoted, ok := strings.CutPrefix(fallbackMsg, noViableAltPrefix)
	if !ok {
		return fallbackMsg
	}

	if len(rawQuoted) < 2 || rawQuoted[0] != '\'' ||
		rawQuoted[len(rawQuoted)-1] != '\'' {
		return syntaxErrorAtPrefix + rawQuoted
	}
	rawEscapedSpan := rawQuoted[1 : len(rawQuoted)-1]
	if rawEscapedSpan == "" || rawEscapedSpan == "<EOF>" ||
		rawEscapedSpan == "<unknown input>" {
		return syntaxErrorAtPrefix + rawQuoted
	}

	offendingTok, ok := offendingSymbol.(antlr.Token)
	if !ok || offendingTok == nil {
		return syntaxErrorAtPrefix + rawQuoted
	}
	parser, ok := recognizer.(antlr.Parser)
	if !ok || parser == nil || parser.GetTokenStream() == nil {
		return syntaxErrorAtPrefix + rawQuoted
	}

	tokens := parser.GetTokenStream()
	stopIdx := offendingTok.GetTokenIndex()
	if stopIdx < 0 || stopIdx >= tokens.Size() {
		return syntaxErrorAtPrefix + rawQuoted
	}

	startIdx := findNoViableAltStartIndex(tokens, stopIdx, rawEscapedSpan)
	if startIdx < 0 {
		return syntaxErrorAtPrefix + rawQuoted
	}

	var sb strings.Builder
	var prevTok antlr.Token
	for i := startIdx; i <= stopIdx; i++ {
		tok := tokens.Get(i)
		if tok == nil || tok.GetTokenType() == antlr.TokenEOF ||
			tok.GetChannel() != antlr.TokenDefaultChannel {
			continue
		}
		if prevTok != nil && prevTok.GetStop() >= 0 &&
			tok.GetStart() > prevTok.GetStop()+1 {
			sb.WriteByte(' ')
		}
		sb.WriteString(tok.GetText())
		prevTok = tok
	}

	if sb.Len() == 0 {
		return syntaxErrorAtPrefix + rawQuoted
	}
	return syntaxErrorAtPrefix + escapeWSAndQuote(sb.String())
}

func findNoViableAltStartIndex(
	tokens antlr.TokenStream,
	stopIdx int,
	rawEscapedSpan string,
) int {
	remaining := rawEscapedSpan
	for i := stopIdx; i >= 0; i-- {
		tok := tokens.Get(i)
		if tok == nil {
			return -1
		}
		if tok.GetTokenType() == antlr.TokenEOF {
			continue
		}
		escapedTok := escapeWS(tok.GetText())
		if !strings.HasSuffix(remaining, escapedTok) {
			return -1
		}
		remaining = remaining[:len(remaining)-len(escapedTok)]
		if remaining == "" {
			return i
		}
	}
	return -1
}

func escapeWS(s string) string {
	s = strings.ReplaceAll(s, "\t", "\\t")
	s = strings.ReplaceAll(s, "\n", "\\n")
	s = strings.ReplaceAll(s, "\r", "\\r")
	return s
}

func escapeWSAndQuote(s string) string {
	return "'" + escapeWS(s) + "'"
}

type expectedCategory struct {
	label    string
	required []int
	optional []int
}

var (
	// identTokens lists tokens accepted by grammar rule `ident`.
	identTokens = []int{
		dmlParserT__0,
		dmlParserASYNC,
		dmlParserATTRIBUTE,
		dmlParserAUTO,
		dmlParserAWAIT,
		dmlParserBANK,
		dmlParserBITORDER,
		dmlParserCALL,
		dmlParserCLASS,
		dmlParserCONNECT,
		dmlParserCONSTANT,
		dmlParserCRITICAL,
		dmlParserDATA,
		dmlParserDEVICE,
		dmlParserENDIAN,
		dmlParserENUM,
		dmlParserEVENT,
		dmlParserFIELD,
		dmlParserFOOTER,
		dmlParserGROUP,
		dmlParserHEADER,
		dmlParserHEADER2,
		dmlParserIMPLEMENT,
		dmlParserIMPORT,
		dmlParserINDEPENDENT,
		dmlParserINFO,
		dmlParserINTERFACE,
		dmlParserLOGGROUP,
		dmlParserMEMOIZED,
		dmlParserMETHOD,
		dmlParserNAMESPACE,
		dmlParserNOTHROW,
		dmlParserPARAM,
		dmlParserPORT,
		dmlParserPRIVATE,
		dmlParserPROTECTED,
		dmlParserPROVISIONAL,
		dmlParserPUBLIC,
		dmlParserRESTRICT,
		dmlParserSAVED,
		dmlParserSELECT,
		dmlParserSIZE,
		dmlParserSPEC_VIOL,
		dmlParserSTARTUP,
		dmlParserSTATIC,
		dmlParserSUBDEVICE,
		dmlParserTHEN,
		dmlParserTHROWS,
		dmlParserUNIMPL,
		dmlParserUNION,
		dmlParserUSING,
		dmlParserVIRTUAL,
		dmlParserVOLATILE,
		dmlParserWITH,
		dmlParserIDENTIFIER,
	}

	// objidentTokens lists tokens accepted by grammar rule `objident`.
	objidentTokens = slices.Concat(identTokens, []int{
		dmlParserREGISTER,
	})

	// typeidentTokens lists tokens accepted by grammar rule `typeident`.
	typeidentTokens = slices.Concat(objidentTokens, []int{
		dmlParserCHAR,
		dmlParserDOUBLE,
		dmlParserFLOAT,
		dmlParserINT,
		dmlParserLONG,
		dmlParserSHORT,
		dmlParserSIGNED,
		dmlParserUNSIGNED,
		dmlParserVOID,
	})

	// basetypeTokens lists starter tokens for grammar rule `basetype`.
	basetypeTokens = slices.Concat(typeidentTokens, []int{
		dmlParserBITFIELDS,
		dmlParserHOOK,
		dmlParserLAYOUT,
		dmlParserSEQUENCE,
		dmlParserSTRUCT,
		dmlParserTYPEOF,
	})

	// ctypedeclTokens lists starter tokens for grammar rule `ctypedecl`.
	ctypedeclTokens = slices.Concat(basetypeTokens, []int{
		dmlParserCONST,
	})

	// expressionTokens lists starter tokens for grammar rule `expression`.
	expressionTokens = slices.Concat(objidentTokens, []int{
		dmlParserCAST,
		dmlParserDEFAULT,
		dmlParserDEFINED,
		dmlParserEACH,
		dmlParserNEW,
		dmlParserSIZEOF,
		dmlParserSIZEOFTYPE,
		dmlParserSTRINGIFY,
		dmlParserTEMPLATE,
		dmlParserTHIS,
		dmlParserUNDEFINED,
		dmlParserINTEGER_LITERAL,
		dmlParserHEX_LITERAL,
		dmlParserBINARY_LITERAL,
		dmlParserFLOAT_LITERAL,
		dmlParserCHAR_LITERAL,
		dmlParserSTRING_LITERAL,
		dmlParserLPAREN,
		dmlParserLBRACK,
		dmlParserBANG,
		dmlParserTILDE,
		dmlParserINC,
		dmlParserDEC,
		dmlParserADD,
		dmlParserSUB,
		dmlParserMUL,
		dmlParserBITAND,
	})

	// statementTokens lists starter tokens for grammar rule `statement`.
	statementTokens = slices.Concat(expressionTokens, []int{
		dmlParserAFTER,
		dmlParserASSERT,
		dmlParserBREAK,
		dmlParserCONTINUE,
		dmlParserDELETE,
		dmlParserDO,
		dmlParserERROR,
		dmlParserFOR,
		dmlParserFOREACH,
		dmlParserGOTO,
		dmlParserHASH_FOREACH,
		dmlParserHASH_IF,
		dmlParserHASH_SELECT,
		dmlParserIF,
		dmlParserLOCAL,
		dmlParserLOG,
		dmlParserRETURN,
		dmlParserSESSION,
		dmlParserSWITCH,
		dmlParserTHROW,
		dmlParserTRY,
		dmlParserWARNING,
		dmlParserWHILE,
		dmlParserLBRACE,
		dmlParserSEMI,
	})

	// objectDeclarationTokens lists starter tokens for `objectStatement`.
	objectDeclarationTokens = []int{
		dmlParserATTRIBUTE,
		dmlParserBANK,
		dmlParserCONNECT,
		dmlParserERROR,
		dmlParserEVENT,
		dmlParserFIELD,
		dmlParserGROUP,
		dmlParserHASH_IF,
		dmlParserHOOK,
		dmlParserIMPLEMENT,
		dmlParserIN,
		dmlParserINDEPENDENT,
		dmlParserINLINE,
		dmlParserINTERFACE,
		dmlParserIS,
		dmlParserMETHOD,
		dmlParserPARAM,
		dmlParserPORT,
		dmlParserREGISTER,
		dmlParserSAVED,
		dmlParserSESSION,
		dmlParserSHARED,
		dmlParserSUBDEVICE,
	}

	// deviceDeclarationTokens lists starter tokens for `deviceStatement`.
	deviceDeclarationTokens = slices.Concat(objectDeclarationTokens, []int{
		dmlParserCONSTANT,
		dmlParserEXPORT,
		dmlParserEXTERN,
		dmlParserFOOTER,
		dmlParserHEADER,
		dmlParserHEADER2,
		dmlParserIMPORT,
		dmlParserLOGGROUP,
		dmlParserTEMPLATE,
		dmlParserTYPEDEF,
	})

	// topLevelHeaderTokens lists optional file-header directive starter tokens
	// that may appear alongside `deviceDeclarationTokens` before the first
	// device statement.
	topLevelHeaderTokens = []int{
		dmlParserDML,
		dmlParserPROVISIONAL,
		dmlParserDEVICE,
		dmlParserBITORDER,
	}

	expectedCategories = []expectedCategory{
		{label: "<statement>", required: statementTokens},
		{
			label:    "<declaration>",
			required: deviceDeclarationTokens,
			optional: topLevelHeaderTokens,
		},
		{label: "<declaration>", required: objectDeclarationTokens},
		{label: "<expression>", required: expressionTokens},
		{label: "<type>", required: ctypedeclTokens},
		{label: "<type>", required: basetypeTokens},
		{label: "<type>", required: typeidentTokens},
		{label: "<identifier>", required: objidentTokens},
		{label: "<identifier>", required: identTokens},
	}
)

func formatExpectingSuffix(
	recognizer antlr.Recognizer,
	rest string,
) string {
	idx := strings.LastIndex(rest, expectingSeparator)
	if idx < 0 {
		return rest
	}
	parser, ok := recognizer.(antlr.Parser)
	if !ok || parser == nil {
		return rest
	}
	expected := parser.GetExpectedTokens()
	if expected == nil {
		return rest
	}
	formatted := formatExpectedTokens(
		expected,
		parser.GetLiteralNames(),
		parser.GetSymbolicNames(),
	)
	if formatted == "" {
		return rest
	}
	return rest[:idx+len(expectingSeparator)] + formatted
}

func formatExpectedTokens(
	expected *antlr.IntervalSet,
	literalNames []string,
	symbolicNames []string,
) string {
	present := make(map[int]bool)
	var ordered []int
	hasEOF := false
	for _, iv := range expected.GetIntervals() {
		for tok := iv.Start; tok < iv.Stop; tok++ {
			if tok == antlr.TokenEOF {
				hasEOF = true
				continue
			}
			if !present[tok] {
				present[tok] = true
				ordered = append(ordered, tok)
			}
		}
	}

	if len(ordered) == 0 {
		if hasEOF {
			return "<declaration>"
		}
		return ""
	}

	var parts []string
	addedLabels := make(map[string]bool)
	for _, cat := range expectedCategories {
		if containsAll(present, cat.required) {
			if !addedLabels[cat.label] {
				parts = append(parts, cat.label)
				addedLabels[cat.label] = true
			}
			removeTokens(present, cat.required)
			removeTokens(present, cat.optional)
		}
	}

	for _, tok := range ordered {
		if !present[tok] {
			continue
		}
		parts = append(
			parts,
			tokenElementName(tok, literalNames, symbolicNames),
		)
	}

	if len(parts) == 0 {
		return ""
	}
	if len(parts) == 1 {
		return parts[0]
	}
	return "{" + strings.Join(parts, ", ") + "}"
}

func containsAll(present map[int]bool, tokens []int) bool {
	for _, tok := range tokens {
		if !present[tok] {
			return false
		}
	}
	return true
}

func removeTokens(present map[int]bool, tokens []int) {
	for _, tok := range tokens {
		delete(present, tok)
	}
}

func tokenElementName(
	tok int,
	literalNames []string,
	symbolicNames []string,
) string {
	if tok == antlr.TokenEOF {
		return "<EOF>"
	}
	if tok == antlr.TokenEpsilon {
		return "<EPSILON>"
	}
	if tok >= 0 && tok < len(literalNames) && literalNames[tok] != "" {
		return literalNames[tok]
	}
	if tok >= 0 && tok < len(symbolicNames) && symbolicNames[tok] != "" {
		return symbolicNames[tok]
	}
	return strconv.Itoa(tok)
}
