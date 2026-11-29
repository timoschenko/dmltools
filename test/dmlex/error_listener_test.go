// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package test_dmlex

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/antlr4-go/antlr/v4"
	"github.com/timoschenko/dmltools/pkg/dmlex"
)

func TestNewSyntaxErrorInfo_GettersAndFormatting(t *testing.T) {
	t.Parallel()

	info := dmlex.NewSyntaxErrorInfo(
		"dev.dml",
		12,
		5,
		3,
		"foo",
		"syntax error at 'foo'",
		nil,
	)

	if info.Filename() != "dev.dml" {
		t.Errorf("Filename() = %q, want %q", info.Filename(), "dev.dml")
	}
	if info.Line() != 12 {
		t.Errorf("Line() = %d, want 12", info.Line())
	}
	if info.Column() != 5 {
		t.Errorf("Column() = %d, want 5", info.Column())
	}
	if info.Length() != 3 {
		t.Errorf("Length() = %d, want 3", info.Length())
	}
	if info.Symbol() != "foo" {
		t.Errorf("Symbol() = %q, want %q", info.Symbol(), "foo")
	}
	if info.Message() != "syntax error at 'foo'" {
		t.Errorf(
			"Message() = %q, want %q",
			info.Message(),
			"syntax error at 'foo'",
		)
	}
	if info.Code() != "ESYNTAX" {
		t.Errorf("Code() = %q, want %q", info.Code(), "ESYNTAX")
	}

	want := "dev.dml:12:5: error ESYNTAX: syntax error at 'foo'"
	if info.String() != want {
		t.Errorf("String() = %q, want %q", info.String(), want)
	}
	if info.Error() != want {
		t.Errorf("Error() = %q, want %q", info.Error(), want)
	}
	if fmt.Sprint(info) != want {
		t.Errorf("fmt.Sprint(info) = %q, want %q", fmt.Sprint(info), want)
	}
	if !errors.Is(info, dmlex.ESYNTAX) || !errors.Is(info, dmlex.ErrSyntax) {
		t.Errorf("expected errors.Is(info, ESYNTAX/ErrSyntax) to be true")
	}
	if errors.Unwrap(info) != dmlex.ESYNTAX {
		t.Errorf(
			"errors.Unwrap(info) = %v, want %v",
			errors.Unwrap(info),
			dmlex.ESYNTAX,
		)
	}
}

func TestNewSyntaxErrorInfo_NonCodedCause(t *testing.T) {
	t.Parallel()

	cause := errors.New("custom cause")
	info := dmlex.NewSyntaxErrorInfo(
		"dev.dml",
		4,
		2,
		1,
		";",
		"syntax error at ';'",
		cause,
	)

	if info.Code() != "ESYNTAX" {
		t.Errorf("Code() = %q, want %q", info.Code(), "ESYNTAX")
	}
	if !errors.Is(info, dmlex.ESYNTAX) {
		t.Errorf("expected errors.Is(info, dmlex.ESYNTAX) to be true")
	}
	if !errors.Is(info, cause) {
		t.Errorf("expected errors.Is(info, cause) to be true")
	}
	if !strings.HasPrefix(info.String(), "dev.dml:4:2: error ESYNTAX: ") {
		t.Errorf("unexpected String() = %q", info.String())
	}
}

func TestSyntaxErrorInfo_EmptyFilenameAndSentinels(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name     string
		sentinel error
		wantCode string
		msg      string
	}{
		{
			name:     "ESYNTAX",
			sentinel: dmlex.ESYNTAX,
			wantCode: "ESYNTAX",
			msg:      "syntax error at ';'",
		},
		{
			name:     "EUNIMPL",
			sentinel: dmlex.EUNIMPL,
			wantCode: "EUNIMPL",
			msg:      "dml 1.2 syntax is not supported yet",
		},
		{
			name:     "EDEVICE",
			sentinel: dmlex.EDEVICE,
			wantCode: "EDEVICE",
			msg:      "missing device declaration",
		},
		{
			name:     "EDEVIMP",
			sentinel: dmlex.EDEVIMP,
			wantCode: "EDEVIMP",
			msg:      "cannot import a device file",
		},
		{
			name:     "EIMPORT",
			sentinel: dmlex.EIMPORT,
			wantCode: "EIMPORT",
			msg:      "cannot find file to import: missing.dml",
		},
		{
			name:     "FFORMAT",
			sentinel: dmlex.FFORMAT,
			wantCode: "FFORMAT",
			msg: "additional formatting detected " +
				"(formatting is not idempotent)",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			info := dmlex.NewSyntaxErrorInfo(
				"",
				3,
				7,
				1,
				"",
				tc.msg,
				tc.sentinel,
			)
			if info.Code() != tc.wantCode {
				t.Errorf("Code() = %q, want %q", info.Code(), tc.wantCode)
			}
			want := fmt.Sprintf("3:7: error %s: %s", tc.wantCode, tc.msg)
			if info.String() != want {
				t.Errorf("String() = %q, want %q", info.String(), want)
			}
			if info.Error() != want {
				t.Errorf("Error() = %q, want %q", info.Error(), want)
			}
			if !errors.Is(info, tc.sentinel) {
				t.Errorf("expected errors.Is(info, %s) to be true", tc.name)
			}
		})
	}
}

func TestErrorListener_OffsetOneBasedColumnAndUnwrap(t *testing.T) {
	t.Parallel()

	t.Run("syntax_error_with_lineno_offset", func(t *testing.T) {
		t.Parallel()

		code := "dml 1.4;\ndevice dev;\nparam x = ;"
		el := dmlex.NewErrorListener("snippet.dml", 10)
		file := dmlex.ParseStream(antlr.NewInputStream(code), el)
		_ = file.Parser.Dml()

		if len(el.Errors) != 1 {
			t.Fatalf("expected 1 error, got %d: %v", len(el.Errors), el.Errors)
		}
		errInfo := el.Errors[0]
		if errInfo.Filename() != "snippet.dml" {
			t.Errorf(
				"Filename() = %q, want %q",
				errInfo.Filename(),
				"snippet.dml",
			)
		}
		if errInfo.Line() != 13 {
			t.Errorf("Line() = %d, want 13", errInfo.Line())
		}
		if errInfo.Column() != 11 {
			t.Errorf("Column() = %d, want 11", errInfo.Column())
		}
		if errInfo.Code() != "ESYNTAX" {
			t.Errorf("Code() = %q, want %q", errInfo.Code(), "ESYNTAX")
		}
		if !el.HasError(dmlex.ESYNTAX) {
			t.Errorf("expected HasError(ESYNTAX) to be true")
		}
		if el.HasError(dmlex.EUNIMPL) {
			t.Errorf("expected HasError(EUNIMPL) to be false")
		}
		if !strings.HasPrefix(
			errInfo.String(),
			"snippet.dml:13:11: error ESYNTAX: ",
		) {
			t.Errorf("unexpected String() = %q", errInfo.String())
		}
	})

	t.Run("unimplemented_version_unwrap", func(t *testing.T) {
		t.Parallel()

		code := "dml 1.2;\ndevice dev;\n"
		el := dmlex.NewErrorListener("legacy.dml", 0)
		file := dmlex.ParseStream(antlr.NewInputStream(code), el)
		_ = file.Parser.Dml()

		if len(el.Errors) != 1 {
			t.Fatalf("expected 1 error, got %d: %v", len(el.Errors), el.Errors)
		}
		errInfo := el.Errors[0]
		if errInfo.Code() != "EUNIMPL" {
			t.Errorf("Code() = %q, want %q", errInfo.Code(), "EUNIMPL")
		}
		if !errors.Is(errInfo, dmlex.EUNIMPL) {
			t.Errorf("expected errors.Is(errInfo, EUNIMPL) to be true")
		}
		if verErr, ok := errors.AsType[*dmlex.UnimplementedVersionError](
			errInfo,
		); !ok || verErr.Version != "1.2" {
			t.Errorf(
				"expected errors.AsType[*UnimplementedVersionError] with Version=1.2, got ok=%v verErr=%v",
				ok,
				verErr,
			)
		}
		if !el.HasError(dmlex.EUNIMPL) {
			t.Errorf("expected HasError(EUNIMPL) to be true")
		}
		if el.UnimplementedVersion() != "1.2" {
			t.Errorf(
				"UnimplementedVersion() = %q, want %q",
				el.UnimplementedVersion(),
				"1.2",
			)
		}
		want := "legacy.dml:1:5: error EUNIMPL: dml 1.2 syntax is not supported yet"
		if errInfo.String() != want {
			t.Errorf("String() = %q, want %q", errInfo.String(), want)
		}
	})
}

func TestDeviceDeclarationCategory(t *testing.T) {
	t.Parallel()

	el := dmlex.NewErrorListener("test.dml", 0)
	file := dmlex.ParseStream(
		antlr.NewInputStream("else param p = 1;"),
		el,
	)
	_ = file.Parser.DeviceStatement()

	if len(el.Errors) != 1 {
		t.Fatalf("expected 1 error, got %d: %v", len(el.Errors), el.Errors)
	}
	want := "extraneous input 'else' expecting <declaration>"
	if el.Errors[0].Message() != want {
		t.Errorf("Message() = %q, want %q", el.Errors[0].Message(), want)
	}
}

func TestTopLevelHeaderTokensCollapsedIntoDeclaration(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name string
		code string
	}{
		{
			name: "before_dml_tag",
			code: "struct x { int i; }",
		},
		{
			name: "after_dml_tag",
			code: "dml 1.4;\nstruct x { int i; }",
		},
		{
			name: "after_device_tag",
			code: "dml 1.4;\ndevice test;\nstruct x { int i; }",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			el := dmlex.NewErrorListener("test.dml", 0)
			file := dmlex.ParseStream(antlr.NewInputStream(tc.code), el)
			_ = file.Parser.Dml()

			if len(el.Errors) != 1 {
				t.Fatalf(
					"expected 1 error, got %d: %v",
					len(el.Errors),
					el.Errors,
				)
			}
			want := "syntax error at 'struct' expecting <declaration>"
			if el.Errors[0].Message() != want {
				t.Errorf(
					"Message() = %q, want %q",
					el.Errors[0].Message(),
					want,
				)
			}
		})
	}
}
