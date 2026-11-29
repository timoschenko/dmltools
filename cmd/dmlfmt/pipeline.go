// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package main

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"

	"github.com/timoschenko/dmltools/pkg/dmlex"
	"github.com/timoschenko/dmltools/pkg/fs"
	"github.com/timoschenko/dmltools/pkg/fs/lookup"
	"github.com/timoschenko/dmltools/pkg/fs/stream"
	"github.com/timoschenko/dmltools/pkg/printer"

	"github.com/antlr4-go/antlr/v4"
)

const copyTextIntoTokenOnParse = true

func init() {
	// NOTE: Enable "writing" all token content inside AST during parsing.
	//       It is expected that ANTLR runtime will call HashedBuffer.GetText()
	//       and save a pointer to string from the buffer instead of copying it.
	antlr.CommonTokenFactoryDEFAULT = antlr.NewCommonTokenFactory(
		copyTextIntoTokenOnParse,
	)
}

// InputJob represents a file read into memory and ready for parsing and formatting.
type InputJob struct {
	Path      string
	OrigMode  os.FileMode
	Size      int
	Buffer    *stream.HashedBuffer
	InputHash stream.Hash
}

// OutputJob represents the formatting result of an InputJob.
type OutputJob struct {
	Path          string
	OrigMode      os.FileMode
	InputHash     stream.Hash
	OutputHash    stream.Hash
	OutputBuffer  []byte
	SyntaxErrors  bool
	Err           error
	WouldReformat bool
	Ignored       bool
	IgnoreReason  string
	HasDeviceTag  bool
	DeviceLine    int
	DeviceColumn  int
	Imports       []ImportRef
}

// parseDmlStream parses input into a DmlFile and AST tree using an ErrorListener configured for path.
func parseDmlStream(
	input antlr.CharStream,
	path string,
) (*dmlex.File, antlr.ParseTree, *dmlex.ErrorListener) {
	// TODO: AI slop
	errorListener := dmlex.NewErrorListener(path, 0)
	file := dmlex.ParseStream(input, errorListener)
	tree := file.Parser.Dml()
	return file, tree, errorListener
}

// parseInput parses the job buffer, records token stats, and checks for unsupported versions or syntax errors.
// If the job cannot or should not be formatted, an early OutputJob is returned.
func parseInput(
	job InputJob,
	ui *UI,
	stats StatsCollector,
) (*dmlex.File, antlr.ParseTree, *OutputJob) {
	// TODO: AI slop
	startTime := time.Now()
	file, tree, errorCounter := parseDmlStream(job.Buffer, job.Path)
	stats.RecordTokenize(time.Since(startTime))

	if cts, ok := file.Parser.GetTokenStream().(*antlr.CommonTokenStream); ok {
		stats.RecordTokensAndLines(cts.GetAllTokens())
	}
	stats.SnapshotMemory("after_parse")

	if errorCounter.HasError(dmlex.EUNIMPL) {
		ver := errorCounter.UnimplementedVersion()
		if ver == "" {
			ver = "1.2"
		}
		return nil, nil, &OutputJob{
			Path:         job.Path,
			Ignored:      true,
			IgnoreReason: ver,
		}
	}

	if len(errorCounter.Errors) > 0 || file.Parser.HasError() {
		for _, e := range errorCounter.Errors {
			ui.SyntaxError(e)
		}
		return nil, nil, &OutputJob{
			Path:         job.Path,
			SyntaxErrors: true,
		}
	}

	return file, tree, nil
}

// formatAST formats an AST tree to buf and calculates its stream hash.
// It catches any printer panics and formats them using panicPrefix.
func formatAST(
	buf *bytes.Buffer,
	tree antlr.ParseTree,
	file *dmlex.File,
	lineCap int,
	panicPrefix string,
) (stream.Hash, error) {
	// TODO: AI slop
	hasher := stream.NewFileHasher()
	writer := bufio.NewWriter(io.MultiWriter(buf, hasher))

	var printErr error
	func() {
		defer func() {
			if r := recover(); r != nil {
				printErr = fmt.Errorf("%s: %v", panicPrefix, r)
			}
		}()
		printErr = printer.PrinterWriteTo(tree, file, writer, lineCap)
	}()

	if printErr == nil {
		printErr = writer.Flush()
	}
	if printErr != nil {
		return stream.Hash{}, printErr
	}

	return hasher.Sum(), nil
}

// validateFormatting performs a safety check by re-parsing and re-formatting the output
// to ensure the formatting introduced no syntax errors and is idempotent.
func validateFormatting(
	path string,
	formatted *bytes.Buffer,
	expectedHash stream.Hash,
	lineCap int,
) error {
	// TODO: AI slop
	valInputStream := stream.NewHashedBufferFromString(path, formatted.String())
	valFile, valTree, valErrorCounter := parseDmlStream(valInputStream, path)

	if len(valErrorCounter.Errors) > 0 || valFile.Parser.HasError() {
		if len(valErrorCounter.Errors) > 0 {
			first := valErrorCounter.Errors[0]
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
	valBuf.Grow(formatted.Len())
	valOutputHash, valPrintErr := formatAST(
		&valBuf,
		valTree,
		valFile,
		lineCap,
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

// processFormattingJob performs ANTLR parsing and printer layout formatting on an InputJob.
func processFormattingJob(
	job InputJob,
	lineCap int,
	safe bool,
	ui *UI,
	stats StatsCollector,
) OutputJob {
	// TODO: AI slop
	stats.StartFile(job.Path)
	defer func() {
		stats.SnapshotMemory("end")
		stats.EndFile()
	}()
	stats.SnapshotMemory("start")

	file, tree, earlyJob := parseInput(job, ui, stats)
	if earlyJob != nil {
		return *earlyJob
	}

	if lineCap <= 0 {
		lineCap = DefaultMaxLineCap
	}

	formatingStartTime := time.Now()
	var outBuf bytes.Buffer
	outBuf.Grow(job.Size)

	outputHash, printErr := formatAST(
		&outBuf,
		tree,
		file,
		lineCap,
		"printer panic",
	)
	stats.RecordPrinting(time.Since(formatingStartTime))
	stats.SnapshotMemory("after_format")

	if printErr != nil {
		return OutputJob{
			Path: job.Path,
			Err: fmt.Errorf(
				"formatting file %s: %w",
				job.Path,
				printErr,
			),
		}
	}

	wouldReformat := outputHash != job.InputHash
	if !wouldReformat {
		outBuf.Reset()
	} else if safe {
		validationStartTime := time.Now()
		defer func() {
			stats.RecordValidate(time.Since(validationStartTime))
		}()

		if err := validateFormatting(
			job.Path,
			&outBuf,
			outputHash,
			lineCap,
		); err != nil {
			return OutputJob{
				Path: job.Path,
				Err:  err,
			}
		}
	}

	hasDevice, devLine, devCol, imports := extractDmlFileMeta(tree)

	return OutputJob{
		Path:          job.Path,
		OrigMode:      job.OrigMode,
		InputHash:     job.InputHash,
		OutputHash:    outputHash,
		OutputBuffer:  outBuf.Bytes(),
		WouldReformat: wouldReformat,
		HasDeviceTag:  hasDevice,
		DeviceLine:    devLine,
		DeviceColumn:  devCol,
		Imports:       imports,
	}
}

// ErrFileTooLarge indicates a file exceeds the MaxFileSize limit.
var ErrFileTooLarge = errors.New("file size exceeds 50 MiB limit")

// readInputJob opens a file, reads its contents into a HashingStream, and closes
// the file handle before returning.
func readInputJob(path string, stats StatsCollector) (InputJob, error) {
	openTime := time.Now()

	//nolint:gosec // path is cleaned during the walk&collect
	f, err := os.Open(filepath.Clean(path))
	if err != nil {
		return InputJob{}, fmt.Errorf("opening file %s: %w", path, err)
	}
	defer func() {
		_ = f.Close()
	}()

	info, err := f.Stat()
	if err != nil {
		return InputJob{}, fmt.Errorf(
			"reading stat for file %s: %w",
			path,
			err,
		)
	}
	if info.Size() > MaxFileSize {
		return InputJob{}, ErrFileTooLarge
	}

	size := int(info.Size())
	buf, err := stream.NewHashedBufferFromStream(path, f, size)
	if err != nil {
		return InputJob{}, fmt.Errorf("reading file %s: %w", path, err)
	}

	stats.RecordReadIo(time.Since(openTime))
	stats.RecordReadBytes(int64(size))

	return InputJob{
		Path:      path,
		OrigMode:  info.Mode().Perm(),
		Size:      size,
		Buffer:    buf,
		InputHash: buf.Hash(),
	}, nil
}

// runPipeline executes file discovery, single-worker IO reading/writing,
// and parallel processing (-W workers).
func runPipeline(
	cfg *CLIConfig,
	finder lookup.Finder,
	ui *UI,
	stats StatsCollector,
) int {
	if cfg.Verbose {
		finder.SetOnIgnore(func(path string, isDir bool, filterName string) {
			if isDir || strings.HasSuffix(path, ".dml") {
				ui.IgnoredFilter(path, isDir, filterName)
			}
		})
	}

	var (
		paths    []string
		resolver *deviceImportResolver
	)
	startTime := time.Now()
	if cfg.DeviceSet {
		var err error
		resolver, err = newDeviceImportResolver(cfg, finder, ui)
		stats.RecordWalkIo(time.Since(startTime))
		if err != nil {
			ui.PrintError("Error: %v", err)
			return ExitCodeInternalError
		}
		paths = resolver.initialPaths()
	} else {
		var err error
		paths, err = finder.Collect(cfg.Sources)
		stats.RecordWalkIo(time.Since(startTime))
		if err != nil {
			ui.PrintError("Error: %v", err)
			return ExitCodeInternalError
		}
	}
	if len(paths) == 0 {
		ui.PrintNoFiles()
		return ExitCodeOK
	}

	report := NewReport(cfg.Check)

	workers := cfg.Workers
	if workers <= 0 {
		workers = runtime.NumCPU()
	}

	processChan := make(chan InputJob, workers*2)
	writeChan := make(chan OutputJob, workers*2)

	// Processing Pool (CPU bound, workers concurrency)
	var processWg sync.WaitGroup
	for range max(workers, 1) {
		processWg.Go(func() {
			for job := range processChan {
				writeChan <- processFormattingJob(
					job,
					cfg.LineLength,
					cfg.Safe,
					ui,
					stats,
				)
			}
		})
	}

	go func() {
		processWg.Wait()
		close(writeChan)
	}()

	// Single IO Worker: interleaves file reading and atomic file writing
	hasErrors := false
	wouldReformat := false

	var (
		pathIdx       int
		nextJob       InputJob
		hasPending    bool
		inFlight      int
		processClosed bool
	)
	writeOut := writeChan

	for writeOut != nil {
		if !hasPending && pathIdx < len(paths) {
			path := paths[pathIdx]
			pathIdx++
			if cfg.Verbose {
				ui.Processing(path)
			}
			job, readErr := readInputJob(path, stats)
			if readErr != nil {
				if errors.Is(readErr, ErrFileTooLarge) {
					ui.IgnoredReason(
						path,
						readErr.Error(),
					)
					hasErrors = true
					report.IncrementFailed()
					continue
				}
				ui.PrintError("Error: %v", readErr)
				hasErrors = true
				report.IncrementFailed()
				continue
			}
			nextJob = job
			hasPending = true
		}

		if !hasPending && pathIdx == len(paths) && inFlight == 0 &&
			!processClosed {
			close(processChan)
			processClosed = true
		}

		var processIn chan<- InputJob
		if hasPending {
			processIn = processChan
		}

		select {
		case job, ok := <-writeOut:
			if !ok {
				writeOut = nil
				continue
			}
			inFlight--
			if job.SyntaxErrors {
				hasErrors = true
				report.IncrementFailed()
				continue
			}
			if job.Err != nil {
				emitJobError(ui, job.Err)
				hasErrors = true
				report.IncrementFailed()
				continue
			}
			if job.Ignored {
				ui.Ignored(job.Path, job.IgnoreReason)
				if job.IgnoreReason == "1.2" || job.IgnoreReason == "" {
					report.IncrementIgnoredDml12()
				}
				continue
			}
			if cfg.DeviceSet &&
				handleDeviceJobResult(&job, resolver, cfg, ui, &paths) {
				hasErrors = true
				report.IncrementFailed()
				continue
			}
			if !job.WouldReformat {
				if cfg.Verbose {
					ui.Unchanged(job.Path)
				}
				report.IncrementUnchanged()
				continue
			}
			if cfg.Check {
				ui.WouldReformat(job.Path)
				wouldReformat = true
				report.IncrementReformatted()
				continue
			}

			if err := flushReformattedFile(ui, &job, stats); err != nil {
				ui.PrintError("Error: %v", err)
				hasErrors = true
				report.IncrementFailed()
				continue
			}
			report.IncrementReformatted()
		case processIn <- nextJob:
			inFlight++
			hasPending = false
			nextJob = InputJob{}
		}
	}

	ui.PrintReport(report)

	if hasErrors {
		return ExitCodeInternalError
	}
	if wouldReformat {
		return ExitCodeWouldReformat
	}
	return ExitCodeOK
}

func emitJobError(ui *UI, err error) {
	if synErr, ok := errors.AsType[dmlex.SyntaxErrorInfo](err); ok {
		ui.SyntaxError(synErr)
		return
	}
	ui.PrintError("Error: %v", err)
}

func flushReformattedFile(
	ui *UI,
	job *OutputJob,
	stats StatsCollector,
) error {
	// TODO: AI Slop
	startTime := time.Now()

	if job == nil {
		panic("unreachable: flushReformattedFile job == nil")
	}

	dir := filepath.Dir(job.Path)
	tempFile, err := os.CreateTemp(dir, ".dmlfmt-*.tmp")
	if err != nil {
		return fmt.Errorf(
			"cannot create temp file in %s: %w",
			dir,
			err,
		)
	}
	closed := false
	replaced := false
	tempPath := tempFile.Name()
	defer func() {
		if !closed {
			if err := tempFile.Close(); err != nil {
				ui.PrintError("Error closing temp file: %v",
					err,
				)
			}
		}
		if !replaced {
			if err := os.Remove(tempPath); err != nil && !os.IsNotExist(err) {
				ui.PrintError("Error removing temp file: %v",
					err,
				)
			}
		}
	}()

	if _, err := tempFile.Write(job.OutputBuffer); err != nil {
		return fmt.Errorf(
			"cannot write to temp file %s: %w",
			tempPath,
			err,
		)
	}
	if err := tempFile.Close(); err != nil {
		return fmt.Errorf(
			"cannot close temp file %s: %w",
			tempPath,
			err,
		)
	}
	closed = true

	if err := fs.ReplaceFileAtomically(
		job.Path, tempPath, job.OrigMode,
	); err != nil {
		return fmt.Errorf(
			"cannot replace file %s: %w",
			job.Path,
			err,
		)
	}
	replaced = true
	stats.RecordWriteIo(time.Since(startTime))

	ui.Reformatted(job.Path)

	return nil
}
