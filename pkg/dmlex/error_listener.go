// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package dmlex

import (
	"errors"
	"fmt"

	"github.com/antlr4-go/antlr/v4"
)

type diagnosticSentinelError struct {
	code string
	msg  string
}

func (e *diagnosticSentinelError) Error() string {
	return e.msg
}

func (e *diagnosticSentinelError) Code() string {
	return e.code
}

// ErrSyntax is the sentinel error for DML syntax and token recognition errors.
var ErrSyntax error = &diagnosticSentinelError{
	code: "ESYNTAX",
	msg:  "syntax error",
}

// ESYNTAX is an alias for ErrSyntax matching the DML error diagnostic code.
//
//nolint:stylecheck,revive
var ESYNTAX = ErrSyntax

// ErrDevice is the sentinel error for a missing device declaration in device mode.
var ErrDevice error = &diagnosticSentinelError{
	code: "EDEVICE",
	msg:  "missing device declaration",
}

// EDEVICE is an alias for ErrDevice matching the DML error diagnostic code.
//
//nolint:stylecheck,revive
var EDEVICE = ErrDevice

// ErrDeviceImport is the sentinel error for importing a DML file with a device declaration.
var ErrDeviceImport error = &diagnosticSentinelError{
	code: "EDEVIMP",
	msg:  "cannot import a device file",
}

// EDEVIMP is an alias for ErrDeviceImport matching the DML error diagnostic code.
//
//nolint:stylecheck,revive
var EDEVIMP = ErrDeviceImport

// ErrImport is the sentinel error for unresolved DML import paths.
var ErrImport error = &diagnosticSentinelError{
	code: "EIMPORT",
	msg:  "cannot find file to import",
}

// EIMPORT is an alias for ErrImport matching the DML error diagnostic code.
//
//nolint:stylecheck,revive
var EIMPORT = ErrImport

// ErrFormat is the sentinel error for non-idempotent or invalid formatter output.
var ErrFormat error = &diagnosticSentinelError{
	code: "FFORMAT",
	msg:  "formatting error",
}

// FFORMAT is an alias for ErrFormat matching the formatter diagnostic code.
//
//nolint:stylecheck,revive
var FFORMAT = ErrFormat

// SyntaxErrorInfo exposes location, symbol, message, diagnostic code, and
// underlying error details for a DML syntax or semantic diagnostic.
type SyntaxErrorInfo interface {
	error
	fmt.Stringer
	Unwrap() error
	Code() string
	Filename() string
	Line() int
	Column() int
	Length() int
	Symbol() string
	Message() string
}

type syntaxErrorInfo struct {
	filename string
	line     int
	column   int
	length   int
	symbol   string
	msg      string
	err      error
}

// NewSyntaxErrorInfo constructs a SyntaxErrorInfo instance with 1-based line
// and column coordinates. When err is nil, ESYNTAX is used as the default.
func NewSyntaxErrorInfo(
	filename string,
	line, column, length int,
	symbol, msg string,
	err error,
) SyntaxErrorInfo {
	if err == nil {
		err = ESYNTAX
	}
	return &syntaxErrorInfo{
		filename: filename,
		line:     line,
		column:   column,
		length:   length,
		symbol:   symbol,
		msg:      msg,
		err:      err,
	}
}

func (e *syntaxErrorInfo) Filename() string {
	return e.filename
}

func (e *syntaxErrorInfo) Line() int {
	return e.line
}

func (e *syntaxErrorInfo) Column() int {
	return e.column
}

func (e *syntaxErrorInfo) Length() int {
	return e.length
}

func (e *syntaxErrorInfo) Symbol() string {
	return e.symbol
}

func (e *syntaxErrorInfo) Message() string {
	return e.msg
}

func (e *syntaxErrorInfo) Unwrap() error {
	return e.err
}

func (e *syntaxErrorInfo) Is(target error) bool {
	return target == ESYNTAX && e.Code() == "ESYNTAX"
}

type codedError interface {
	error
	Code() string
}

func (e *syntaxErrorInfo) Code() string {
	if coded, ok := errors.AsType[codedError](
		e.err,
	); ok && coded.Code() != "" {
		return coded.Code()
	}
	return "ESYNTAX"
}

func (e *syntaxErrorInfo) String() string {
	var loc string
	if e.filename != "" {
		loc = fmt.Sprintf("%s:%d:%d", e.filename, e.line, e.column)
	} else {
		loc = fmt.Sprintf("%d:%d", e.line, e.column)
	}
	return fmt.Sprintf("%s: error %s: %s", loc, e.Code(), e.msg)
}

func (e *syntaxErrorInfo) Error() string {
	return e.String()
}

type ErrorListener struct {
	*antlr.DefaultErrorListener
	Errors       []SyntaxErrorInfo
	Filename     string
	LinenoOffset int
	Handler      func(e SyntaxErrorInfo)
}

func NewErrorListener(filename string, linenoOffset int) *ErrorListener {
	return &ErrorListener{
		DefaultErrorListener: antlr.NewDefaultErrorListener(),
		Errors:               make([]SyntaxErrorInfo, 0),
		Filename:             filename,
		LinenoOffset:         linenoOffset,
	}
}

func (l *ErrorListener) SyntaxError(
	recognizer antlr.Recognizer,
	offendingSymbol any,
	line, column int,
	msg string,
	e antlr.RecognitionException,
) {
	symText := ""
	length := 1
	if tok, ok := offendingSymbol.(antlr.Token); ok && tok != nil {
		symText = tok.GetText()
		if symText != "<EOF>" && len(symText) > 0 {
			length = len(symText)
		}
	}
	msg = formatSyntaxErrorMessage(recognizer, offendingSymbol, msg, e)
	var err error
	if recErr, ok := e.(error); ok {
		err = recErr
	}
	errInfo := NewSyntaxErrorInfo(
		l.Filename,
		l.LinenoOffset+line,
		column+1,
		length,
		symText,
		msg,
		err,
	)
	l.Errors = append(l.Errors, errInfo)
	if l.Handler != nil {
		l.Handler(errInfo)
	}
}

func (l *ErrorListener) HasError(target error) bool {
	for _, e := range l.Errors {
		if errors.Is(e, target) {
			return true
		}
	}
	return false
}
