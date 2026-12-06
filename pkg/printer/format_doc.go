// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package printer

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"io"

	"github.com/antlr4-go/antlr/v4"
	"github.com/timoschenko/dmltools/pkg/dmlex"
	"github.com/timoschenko/dmltools/pkg/fs/stream"
)

// FormatOptions configures high-level DML document formatting.
type FormatOptions struct {
	// LineCap is the maximum line length. Values <= 0 default to
	// DefaultLineCap (99).
	LineCap int
	// TabWidth is the indentation width in spaces. Values <= 0 default to
	// TabSize (4).
	TabWidth int
	// Fast disables post-format safety validation (re-parse and idempotency
	// check). By default (false), safety validation is enabled.
	Fast bool
}

// FormatResult describes the outcome of formatting a DML document.
type FormatResult struct {
	Original string
	// Formatted holds the formatted document bytes only when Changed is true and
	// safety validation succeeds; it is nil otherwise.
	Formatted            []byte
	InputHash            stream.Hash
	OutputHash           stream.Hash
	Changed              bool
	SyntaxErrors         []dmlex.SyntaxErrorInfo
	HasParserError       bool
	UnimplementedVersion string
	File                 *dmlex.File
	Tree                 antlr.ParseTree
}

// LineEdits returns minimal sorted, non-overlapping whole-line edits
// transforming Original into Formatted. Returns nil if the document was not
// changed.
func (r FormatResult) LineEdits() []LineEdit {
	if !r.Changed {
		return nil
	}
	return ComputeLineEdits(r.Original, string(r.Formatted))
}

// UnifiedDiff renders a unified diff between Original and Formatted. Returns an
// empty string if the document was not changed.
func (r FormatResult) UnifiedDiff(opts UnifiedDiffOptions) string {
	if !r.Changed {
		return ""
	}
	return UnifiedDiff(r.Original, string(r.Formatted), opts)
}

// FormatAST formats tree into buf using settings, computing the output hash
// and recovering from printer panics with panicPrefix.
func FormatAST(
	buf *bytes.Buffer,
	tree antlr.ParseTree,
	file *dmlex.File,
	settings Settings,
	panicPrefix string,
) (stream.Hash, error) {
	if settings == nil {
		settings = DefaultSettings(DefaultLineCap)
	}
	hasher := stream.NewFileHasher()
	writer := bufio.NewWriter(io.MultiWriter(buf, hasher))

	var printErr error
	func() {
		defer func() {
			if r := recover(); r != nil {
				printErr = fmt.Errorf("%s: %v", panicPrefix, r)
			}
		}()
		printErr = PrinterWriteToSettings(tree, file, writer, settings)
	}()

	if printErr == nil {
		printErr = writer.Flush()
	}
	if printErr != nil {
		return stream.Hash{}, printErr
	}

	return hasher.Sum(), nil
}

// ValidateFormatting verifies that formatted DML source re-parses without
// syntax errors and formats idempotently under settings.
func ValidateFormatting(
	path string,
	formatted []byte,
	expectedHash stream.Hash,
	settings Settings,
) error {
	if settings == nil {
		settings = DefaultSettings(DefaultLineCap)
	}
	valInputStream := stream.NewHashedBufferFromString(
		path,
		string(formatted),
	)
	valErrorListener := dmlex.NewErrorListener(path, 0)
	valFile := dmlex.ParseStream(valInputStream, valErrorListener)
	valTree := valFile.Parser.Dml()

	if len(valErrorListener.Errors) > 0 || valFile.Parser.HasError() {
		if len(valErrorListener.Errors) > 0 {
			first := valErrorListener.Errors[0]
			return dmlex.NewSyntaxErrorInfo(
				path,
				first.Line(),
				first.Column(),
				first.Length(),
				first.Symbol(),
				fmt.Sprintf(
					"syntax error during safety check: %s",
					first.Message(),
				),
				dmlex.FFORMAT,
			)
		}
		return dmlex.NewSyntaxErrorInfo(
			path,
			1,
			1,
			1,
			"",
			"syntax error during safety check",
			dmlex.FFORMAT,
		)
	}

	var valBuf bytes.Buffer
	valBuf.Grow(len(formatted))
	valOutputHash, valPrintErr := FormatAST(
		&valBuf,
		valTree,
		valFile,
		settings,
		"printer panic during safety check",
	)
	if valPrintErr != nil {
		return dmlex.NewSyntaxErrorInfo(
			path,
			1,
			1,
			1,
			"",
			valPrintErr.Error(),
			errors.Join(dmlex.FFORMAT, valPrintErr),
		)
	}

	if valOutputHash != expectedHash {
		return dmlex.NewSyntaxErrorInfo(
			path,
			1,
			1,
			1,
			"",
			"additional formatting detected (formatting is not idempotent)",
			dmlex.FFORMAT,
		)
	}

	return nil
}

// FormatBuffer parses, formats, and optionally safety-validates buf.
// Callers sharing a HashedBuffer should pass buf.Clone() because parsing
// advances the buffer's stream cursor.
func FormatBuffer(
	path string,
	buf *stream.HashedBuffer,
	opts FormatOptions,
) (FormatResult, error) {
	if buf == nil || buf.Size() == 0 {
		return FormatResult{}, nil
	}

	inputHash := buf.Hash()
	errListener := dmlex.NewErrorListener(path, 0)
	file := dmlex.ParseStream(buf, errListener)
	tree := file.Parser.Dml()

	if errListener.HasError(dmlex.EUNIMPL) {
		ver := errListener.UnimplementedVersion()
		if ver == "" {
			ver = "1.2"
		}
		return FormatResult{
			InputHash:            inputHash,
			UnimplementedVersion: ver,
			File:                 file,
			Tree:                 tree,
		}, nil
	}

	if len(errListener.Errors) > 0 || file.Parser.HasError() {
		return FormatResult{
			InputHash:      inputHash,
			SyntaxErrors:   errListener.Errors,
			HasParserError: true,
			File:           file,
			Tree:           tree,
		}, nil
	}

	settings := NewSettings(opts.LineCap, opts.TabWidth)
	var outBuf bytes.Buffer
	outBuf.Grow(buf.Size())

	outputHash, printErr := FormatAST(
		&outBuf,
		tree,
		file,
		settings,
		"printer panic",
	)
	if printErr != nil {
		return FormatResult{
			InputHash: inputHash,
			File:      file,
			Tree:      tree,
		}, fmt.Errorf("formatting file %s: %w", path, printErr)
	}

	res := FormatResult{
		Original:   buf.GetRawString(),
		InputHash:  inputHash,
		OutputHash: outputHash,
		Changed:    outputHash != inputHash,
		File:       file,
		Tree:       tree,
	}
	if !res.Changed {
		return res, nil
	}

	if !opts.Fast {
		if err := ValidateFormatting(
			path,
			outBuf.Bytes(),
			outputHash,
			settings,
		); err != nil {
			return res, err
		}
	}

	res.Formatted = outBuf.Bytes()
	return res, nil
}

// FormatString parses, formats, and optionally safety-validates content.
func FormatString(
	path string,
	content string,
	opts FormatOptions,
) (FormatResult, error) {
	if content == "" {
		return FormatResult{}, nil
	}
	buf := stream.NewHashedBufferFromString(path, content)
	return FormatBuffer(path, buf, opts)
}
