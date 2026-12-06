// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package main

import (
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"sync"

	"github.com/timoschenko/dmltools/pkg/dmlex"
	"github.com/timoschenko/dmltools/pkg/fs/lookup"
)

// ANSI color escape codes
const (
	ansiReset      = "\033[0m"
	ansiBold       = "\033[1m"
	ansiRed        = "\033[31m"
	ansiBoldRed    = "\033[1;31m"
	ansiGreen      = "\033[32m"
	ansiBoldGreen  = "\033[1;32m"
	ansiYellow     = "\033[33m"
	ansiBoldYellow = "\033[1;33m"
	ansiBlue       = "\033[34m"
	ansiBoldBlue   = "\033[1;34m"
	ansiCyan       = "\033[36m"
	ansiDarkGray   = "\033[90m"
)

// isTerminal checks if w is an open character device (terminal).
func isTerminal(w io.Writer) bool {
	f, ok := w.(*os.File)
	if !ok {
		return false
	}
	stat, err := f.Stat()
	if err != nil {
		return false
	}
	return (stat.Mode() & os.ModeCharDevice) != 0
}

// isColorSupported checks whether an output stream supports ANSI colors.
func isColorSupported(w io.Writer) bool {
	if os.Getenv("NO_COLOR") != "" {
		return false
	}
	if os.Getenv("TERM") == "dumb" {
		return false
	}
	return isTerminal(w)
}

type ColoredWriter interface {
	io.Writer

	IsColorEnabled() bool
	SetColorMode(mode ColorMode)
	Unwrap() io.Writer
}

type coloredWriterWrapper struct {
	io.Writer
	hasColor bool
}

func wrapWriter(wr io.Writer) ColoredWriter {
	return &coloredWriterWrapper{
		Writer:   wr,
		hasColor: false,
	}
}

func (cw *coloredWriterWrapper) Unwrap() io.Writer {
	return cw.Writer
}

func (cw *coloredWriterWrapper) IsColorEnabled() bool {
	return cw.hasColor
}

func (cw *coloredWriterWrapper) SetColorMode(mode ColorMode) {
	if mode == ColorAuto {
		cw.hasColor = isColorSupported(cw.Writer)
	} else {
		cw.hasColor = mode == ColorAlways
	}
}

// UI manages user-facing terminal interactions, stream routing, and color styling.
type UI struct {
	mu        sync.Mutex
	out       ColoredWriter
	err       ColoredWriter
	status    ColoredWriter
	colorMode ColorMode
}

// NewUI creates a UI configured with target streams and color mode.
func NewUI(out, err io.Writer, mode ColorMode) *UI {
	if out == nil {
		out = os.Stdout
	}
	if err == nil {
		err = os.Stderr
	}
	outCW := wrapWriter(out)
	errCW := wrapWriter(err)
	u := &UI{
		out:       outCW,
		err:       errCW,
		status:    outCW,
		colorMode: mode,
	}
	u.SetColorMode(mode)
	return u
}

func (u *UI) Out() ColoredWriter { return u.out }
func (u *UI) Err() ColoredWriter { return u.err }

func (u *UI) outSnapshot() (ColoredWriter, bool) {
	u.mu.Lock()
	defer u.mu.Unlock()
	return u.out, u.out.IsColorEnabled()
}

func (u *UI) errSnapshot() (ColoredWriter, bool) {
	u.mu.Lock()
	defer u.mu.Unlock()
	return u.err, u.err.IsColorEnabled()
}

func (u *UI) statusSnapshot() (ColoredWriter, bool) {
	u.mu.Lock()
	defer u.mu.Unlock()
	return u.status, u.status.IsColorEnabled()
}

// SetStatusToErr routes non-diff status, verbose, and summary messages to
// stderr so stdout carries only diff output.
func (u *UI) SetStatusToErr() {
	u.mu.Lock()
	defer u.mu.Unlock()
	u.status = u.err
}

// SetStatusWriter routes non-diff status, verbose, and summary messages to w.
func (u *UI) SetStatusWriter(w io.Writer) {
	if w == nil {
		w = io.Discard
	}
	cw := wrapWriter(w)
	u.mu.Lock()
	defer u.mu.Unlock()
	cw.SetColorMode(u.colorMode)
	u.status = cw
}

// WriteDiff writes a formatted unified diff to stdout atomically.
func (u *UI) WriteDiff(diffText string) {
	if diffText == "" {
		return
	}
	wr, color := u.outSnapshot()
	if color {
		diffText = colorizeUnifiedDiff(diffText)
	}
	u.writeString(wr, diffText)
}

func colorizeUnifiedDiff(diffText string) string {
	var b strings.Builder
	b.Grow(len(diffText) + len(diffText)/8)

	inHunk := false
	for len(diffText) > 0 {
		line := diffText
		if nl := strings.IndexByte(diffText, '\n'); nl >= 0 {
			line = diffText[:nl+1]
			diffText = diffText[nl+1:]
		} else {
			diffText = ""
		}

		body := line
		ending := ""
		if strings.HasSuffix(body, "\r\n") {
			body = body[:len(body)-2]
			ending = "\r\n"
		} else if strings.HasSuffix(body, "\n") {
			body = body[:len(body)-1]
			ending = "\n"
		}

		color := ""
		if !inHunk {
			switch {
			case strings.HasPrefix(body, "--- "),
				strings.HasPrefix(body, "+++ "):
				color = ansiBold
			case strings.HasPrefix(body, "@@ "):
				color = ansiCyan
				inHunk = true
			}
		} else {
			switch {
			case strings.HasPrefix(body, "@@ "):
				color = ansiCyan
			case strings.HasPrefix(body, "-"):
				color = ansiRed
			case strings.HasPrefix(body, "+"):
				color = ansiGreen
			}
		}

		if color != "" {
			b.WriteString(color)
			b.WriteString(body)
			b.WriteString(ansiReset)
		} else {
			b.WriteString(body)
		}
		b.WriteString(ending)
	}
	return b.String()
}

func (u *UI) SetColorMode(mode ColorMode) {
	u.mu.Lock()
	defer u.mu.Unlock()
	u.colorMode = mode
	u.out.SetColorMode(mode)
	u.err.SetColorMode(mode)
	if u.status != nil && u.status != u.out && u.status != u.err {
		u.status.SetColorMode(mode)
	}
}

func (u *UI) SetColor(color bool) {
	if color {
		u.SetColorMode(ColorAlways)
	} else {
		u.SetColorMode(ColorNever)
	}
}

func (u *UI) Write(p []byte) (int, error) {
	u.mu.Lock()
	defer u.mu.Unlock()
	return u.out.Write(p)
}

func (u *UI) writeString(wr ColoredWriter, s string) {
	u.mu.Lock()
	defer u.mu.Unlock()
	_, _ = io.WriteString(wr.Unwrap(), s)
}

// Print formats and writes a message to stdout.
func (u *UI) Print(format string, a ...any) {
	wr, _ := u.outSnapshot()
	var b strings.Builder
	_, _ = fmt.Fprintf(&b, format, a...)
	u.writeString(wr, b.String())
}

// PrintError formats and writes an error message to stderr with a trailing newline.
func (u *UI) PrintError(format string, a ...any) {
	wr, color := u.errSnapshot()
	var b strings.Builder
	if !color {
		_, _ = fmt.Fprintf(&b, format, a...)
		if !strings.HasSuffix(b.String(), "\n") {
			b.WriteByte('\n')
		}
		u.writeString(wr, b.String())
		return
	}

	var raw strings.Builder
	_, _ = fmt.Fprintf(&raw, format, a...)
	content := strings.TrimSuffix(raw.String(), "\n")
	writeColoredError(&b, content)
	u.writeString(wr, b.String())
}

func writeColoredError(b *strings.Builder, content string) {
	b.Grow(len(content) + len(ansiBoldRed) + len(ansiReset) + 1)
	if rest, ok := strings.CutPrefix(content, "Error: "); ok {
		b.WriteString(ansiBoldRed)
		b.WriteString("Error:")
		b.WriteString(ansiReset)
		b.WriteByte(' ')
		b.WriteString(rest)
	} else if rest, ok := strings.CutPrefix(content, "Error "); ok {
		b.WriteString(ansiBoldRed)
		b.WriteString("Error")
		b.WriteString(ansiReset)
		b.WriteByte(' ')
		b.WriteString(rest)
	} else {
		b.WriteString(ansiBoldRed)
		b.WriteString(content)
		b.WriteString(ansiReset)
	}
	b.WriteByte('\n')
}

// --- Formatting Status Messages ---

func (u *UI) writeStatus(
	wr ColoredWriter,
	color bool,
	actionColor, action, name string,
) {
	var b strings.Builder
	if color {
		b.Grow(
			len(actionColor) + len(action) + len(ansiReset) + 1 +
				len(ansiBold) + len(name) + len(ansiReset) + 1,
		)
		b.WriteString(actionColor)
		b.WriteString(action)
		b.WriteString(ansiReset)
		b.WriteByte(' ')
		b.WriteString(ansiBold)
		b.WriteString(name)
		b.WriteString(ansiReset)
	} else {
		b.Grow(len(action) + 1 + len(name) + 1)
		b.WriteString(action)
		b.WriteByte(' ')
		b.WriteString(name)
	}
	b.WriteByte('\n')
	u.writeString(wr, b.String())
}

// Reformatted writes a file reformat success message to the status stream.
func (u *UI) Reformatted(filename string) {
	wr, color := u.statusSnapshot()
	u.writeStatus(wr, color, ansiBoldGreen, "reformatted", filename)
}

// ReformattedStdin writes a reformat status message to stderr (to avoid corrupting stdout).
func (u *UI) ReformattedStdin(displayName string) {
	wr, color := u.errSnapshot()
	u.writeStatus(wr, color, ansiBoldGreen, "reformatted", displayName)
}

// WouldReformat writes a check/diff-mode notice to the status stream.
func (u *UI) WouldReformat(filename string) {
	wr, color := u.statusSnapshot()
	u.writeStatus(wr, color, ansiBoldBlue, "would reformat", filename)
}

// Ignored writes an ignored-file notice to stdout.
func (u *UI) Ignored(filename, version string) {
	if version != "" {
		var b strings.Builder
		b.Grow(len("dml ") + len(version))
		b.WriteString("dml ")
		b.WriteString(version)
		version = b.String()
	}
	u.IgnoredReason(filename, version)
}

// IgnoredReason writes an ignored notice with a reason to the status stream.
func (u *UI) IgnoredReason(filename, reason string) {
	wr, color := u.statusSnapshot()
	var b strings.Builder
	if color {
		b.WriteString(ansiBoldYellow)
		b.WriteString("ignored")
		b.WriteString(ansiReset)
		b.WriteByte(' ')
		b.WriteString(ansiBold)
		b.WriteString(filename)
		b.WriteString(ansiReset)
	} else {
		b.WriteString("ignored ")
		b.WriteString(filename)
	}
	if reason != "" {
		b.WriteString(" (")
		b.WriteString(reason)
		b.WriteByte(')')
	}
	b.WriteByte('\n')

	u.writeString(wr, b.String())
}

// --- Verbose Diagnostics ---

// Verbose writes a dimmed diagnostic message to the status stream when color is enabled.
func (u *UI) Verbose(format string, a ...any) {
	wr, color := u.statusSnapshot()
	var raw strings.Builder
	_, _ = fmt.Fprintf(&raw, format, a...)
	msg := raw.String()
	if !color {
		u.writeString(wr, msg)
		return
	}

	hasNewline := strings.HasSuffix(msg, "\n")
	content := strings.TrimSuffix(msg, "\n")

	var b strings.Builder
	b.Grow(len(ansiDarkGray) + len(content) + len(ansiReset) + 1)
	b.WriteString(ansiDarkGray)
	b.WriteString(content)
	b.WriteString(ansiReset)
	if hasNewline {
		b.WriteByte('\n')
	}
	u.writeString(wr, b.String())
}

// Processing writes a file start processing notice to the status stream.
func (u *UI) Processing(path string) {
	wr, color := u.statusSnapshot()
	var b strings.Builder
	if color {
		b.WriteString(ansiDarkGray)
	}
	b.WriteString("Processing ")
	b.WriteString(path)
	b.WriteString("...")
	if color {
		b.WriteString(ansiReset)
	}
	b.WriteByte('\n')
	u.writeString(wr, b.String())
}

// IgnoredFilter writes a filtered-out file or directory notice to the status stream.
func (u *UI) IgnoredFilter(path string, isDir bool, filterName string) {
	reason := "regular expression"
	if filterName == lookup.FileGitIgnore || filterName == lookup.FileIgnore {
		reason = "file content"
	}
	wr, color := u.statusSnapshot()
	var b strings.Builder
	if color {
		b.WriteString(ansiDarkGray)
	}
	b.WriteString(path)
	if isDir {
		b.WriteString(" directory")
	}
	b.WriteString(" ignored: matches the ")
	b.WriteString(filterName)
	b.WriteByte(' ')
	b.WriteString(reason)
	if color {
		b.WriteString(ansiReset)
	}
	b.WriteByte('\n')
	u.writeString(wr, b.String())
}

// Unchanged writes an unchanged-file notice to the status stream.
func (u *UI) Unchanged(path string) {
	wr, color := u.statusSnapshot()
	var b strings.Builder
	if color {
		b.WriteString(ansiDarkGray)
	}
	b.WriteString(path)
	b.WriteString(" already well formatted, good job.")
	if color {
		b.WriteString(ansiReset)
	}
	b.WriteByte('\n')
	u.writeString(wr, b.String())
}

// --- Syntax & Diagnostics ---

// SyntaxError outputs a parser or semantic diagnostic to stderr.
func (u *UI) SyntaxError(e dmlex.SyntaxErrorInfo) {
	if e == nil {
		return
	}
	wr, color := u.errSnapshot()

	var b strings.Builder
	if color {
		b.WriteString(ansiBold)
	}
	if filename := e.Filename(); filename != "" {
		b.WriteString(filename)
		b.WriteByte(':')
	}
	b.WriteString(strconv.Itoa(e.Line()))
	b.WriteByte(':')
	b.WriteString(strconv.Itoa(e.Column()))
	if color {
		b.WriteString(ansiReset)
	}
	b.WriteString(": ")
	if color {
		b.WriteString(ansiBoldRed)
	}
	b.WriteString("error ")
	b.WriteString(e.Code())
	if color {
		b.WriteString(ansiReset)
	}
	b.WriteString(": ")
	b.WriteString(e.Message())
	b.WriteByte('\n')

	u.writeString(wr, b.String())
}

// NewSyntaxErrorListener creates an antlr error listener that routes syntax errors to the UI.
func (u *UI) NewSyntaxErrorListener(filename string) *dmlex.ErrorListener {
	el := dmlex.NewErrorListener(filename, 0)
	el.Handler = func(e dmlex.SyntaxErrorInfo) {
		u.SyntaxError(e)
	}
	return el
}

// --- Help & Version Info ---

// PrintUsage outputs CLI usage to stdout.
func (u *UI) PrintUsage() {
	wr, _ := u.outSnapshot()
	printUsage(wr)
}

// PrintErrorUsage outputs CLI usage to stderr.
func (u *UI) PrintErrorUsage() {
	wr, _ := u.errSnapshot()
	printUsage(wr)
}

// PrintVersion outputs CLI version information to stdout.
func (u *UI) PrintVersion() {
	wr, _ := u.outSnapshot()
	printVersion(wr)
}

// PrintNoFiles writes the notice when no DML files were found to process.
func (u *UI) PrintNoFiles() {
	wr, _ := u.statusSnapshot()
	u.writeString(
		wr,
		"No DML files are present to be formatted. Nothing to do.\n",
	)
}

// PrintReport renders and writes the summary line if there are processed files.
func (u *UI) PrintReport(r *Report) {
	if r == nil || r.IsEmpty() {
		return
	}
	wr, color := u.statusSnapshot()
	var b strings.Builder
	b.WriteString(r.Render(color))
	b.WriteByte('\n')
	u.writeString(wr, b.String())
}

// PrintNoSourcesError writes the usage error when neither SRC nor code is provided to stderr.
func (u *UI) PrintNoSourcesError() {
	wr, _ := u.errSnapshot()
	u.writeString(
		wr,
		"Usage: dmlfmt [OPTIONS] SRC ...\n\nOne of 'SRC' or 'code' is required.\n",
	)
}
