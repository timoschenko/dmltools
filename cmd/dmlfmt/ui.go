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
	mu  sync.Mutex
	out ColoredWriter
	err ColoredWriter
}

// NewUI creates a UI configured with target streams and color mode.
func NewUI(out, err io.Writer, mode ColorMode) *UI {
	if out == nil {
		out = os.Stdout
	}
	if err == nil {
		err = os.Stderr
	}
	u := &UI{
		out: wrapWriter(out),
		err: wrapWriter(err),
	}
	u.SetColorMode(mode)
	return u
}

func (u *UI) Out() ColoredWriter { return u.out }
func (u *UI) Err() ColoredWriter { return u.err }

func (u *UI) SetColorMode(mode ColorMode) {
	u.out.SetColorMode(mode)
	u.err.SetColorMode(mode)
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
	var b strings.Builder
	_, _ = fmt.Fprintf(&b, format, a...)
	u.writeString(u.out, b.String())
}

// PrintError formats and writes an error message to stderr with a trailing newline.
func (u *UI) PrintError(format string, a ...any) {
	var b strings.Builder
	if !u.err.IsColorEnabled() {
		_, _ = fmt.Fprintf(&b, format, a...)
		if !strings.HasSuffix(b.String(), "\n") {
			b.WriteByte('\n')
		}
		u.writeString(u.err, b.String())
		return
	}

	var raw strings.Builder
	_, _ = fmt.Fprintf(&raw, format, a...)
	content := strings.TrimSuffix(raw.String(), "\n")
	writeColoredError(&b, content)
	u.writeString(u.err, b.String())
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
	actionColor, action, name string,
) {
	var b strings.Builder
	if wr.IsColorEnabled() {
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

// Reformatted writes a file reformat success message to stdout.
func (u *UI) Reformatted(filename string) {
	u.writeStatus(u.out, ansiBoldGreen, "reformatted", filename)
}

// ReformattedStdin writes a reformat status message to stderr (to avoid corrupting stdout).
func (u *UI) ReformattedStdin(displayName string) {
	u.writeStatus(u.err, ansiBoldGreen, "reformatted", displayName)
}

// WouldReformat writes a check-mode notice to stdout.
func (u *UI) WouldReformat(filename string) {
	u.writeStatus(u.out, ansiBoldBlue, "would reformat", filename)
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

// IgnoredReason writes an ignored notice with a reason to stdout.
func (u *UI) IgnoredReason(filename, reason string) {
	wr := u.out
	var b strings.Builder
	if wr.IsColorEnabled() {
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

// Verbose writes a dimmed diagnostic message to stdout when color is enabled.
func (u *UI) Verbose(format string, a ...any) {
	var raw strings.Builder
	_, _ = fmt.Fprintf(&raw, format, a...)
	msg := raw.String()
	if !u.out.IsColorEnabled() {
		u.writeString(u.out, msg)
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
	u.writeString(u.out, b.String())
}

// Processing writes a file start processing notice to stdout.
func (u *UI) Processing(path string) {
	color := u.out.IsColorEnabled()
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
	u.writeString(u.out, b.String())
}

// IgnoredFilter writes a filtered-out file or directory notice to stdout.
func (u *UI) IgnoredFilter(path string, isDir bool, filterName string) {
	reason := "regular expression"
	if filterName == lookup.FileGitIgnore || filterName == lookup.FileIgnore {
		reason = "file content"
	}
	color := u.out.IsColorEnabled()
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
	u.writeString(u.out, b.String())
}

// Unchanged writes an unchanged-file notice to stdout.
func (u *UI) Unchanged(path string) {
	color := u.out.IsColorEnabled()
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
	u.writeString(u.out, b.String())
}

// --- Syntax & Diagnostics ---

// SyntaxError outputs a parser or semantic diagnostic to stderr.
func (u *UI) SyntaxError(e dmlex.SyntaxErrorInfo) {
	if e == nil {
		return
	}
	wr := u.err
	color := wr.IsColorEnabled()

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
	printUsage(u.out)
}

// PrintErrorUsage outputs CLI usage to stderr.
func (u *UI) PrintErrorUsage() {
	printUsage(u.err)
}

// PrintVersion outputs CLI version information to stdout.
func (u *UI) PrintVersion() {
	printVersion(u.out)
}

// PrintNoFiles writes the notice when no DML files were found to process.
func (u *UI) PrintNoFiles() {
	u.writeString(
		u.out,
		"No DML files are present to be formatted. Nothing to do.\n",
	)
}

// PrintReport renders and writes the summary line to stdout if there are processed files.
func (u *UI) PrintReport(r *Report) {
	if r == nil || r.IsEmpty() {
		return
	}
	var b strings.Builder
	b.WriteString(r.Render(u.out.IsColorEnabled()))
	b.WriteByte('\n')
	u.writeString(u.out, b.String())
}

// PrintNoSourcesError writes the usage error when neither SRC nor code is provided to stderr.
func (u *UI) PrintNoSourcesError() {
	u.writeString(
		u.err,
		"Usage: dmlfmt [OPTIONS] SRC ...\n\nOne of 'SRC' or 'code' is required.\n",
	)
}
