// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package main

import (
	"bytes"
	"errors"
	"fmt"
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

// InputJob represents a file read into memory and ready for parsing and formatting.
type InputJob struct {
	Index     int
	Path      string
	OrigMode  os.FileMode
	ModTime   time.Time
	Size      int
	Buffer    *stream.HashedBuffer
	InputHash stream.Hash
}

// OutputJob represents the formatting result of an InputJob.
type OutputJob struct {
	Index         int
	Path          string
	OrigMode      os.FileMode
	InputHash     stream.Hash
	OutputHash    stream.Hash
	OutputBuffer  []byte
	DiffOutput    string
	SyntaxErrors  bool
	Err           error
	WouldReformat bool
	Ignored       bool
	IgnoreReason  string
	DeviceFailed  bool
	HasDeviceTag  bool
	DeviceLine    int
	DeviceColumn  int
	Imports       []ImportRef
}

type formattingJobOptions struct {
	LineCap  int
	Safe     bool
	DiffMode bool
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
			Index:        job.Index,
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
			Index:        job.Index,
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
	return printer.FormatAST(
		buf,
		tree,
		file,
		printer.DefaultSettings(lineCap),
		panicPrefix,
	)
}

// validateFormatting performs a safety check by re-parsing and re-formatting the output
// to ensure the formatting introduced no syntax errors and is idempotent.
func validateFormatting(
	path string,
	formatted *bytes.Buffer,
	expectedHash stream.Hash,
	lineCap int,
) error {
	return printer.ValidateFormatting(
		path,
		formatted.Bytes(),
		expectedHash,
		printer.DefaultSettings(lineCap),
	)
}

// processFormattingJob performs ANTLR parsing and printer layout formatting on an InputJob.
func processFormattingJob(
	job InputJob,
	lineCap int,
	safe bool,
	ui *UI,
	stats StatsCollector,
) OutputJob {
	return processFormattingJobWithOptions(
		job,
		formattingJobOptions{
			LineCap: lineCap,
			Safe:    safe,
		},
		ui,
		stats,
	)
}

func processFormattingJobWithOptions(
	job InputJob,
	opts formattingJobOptions,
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

	lineCap := opts.LineCap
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
			Index: job.Index,
			Path:  job.Path,
			Err: fmt.Errorf(
				"formatting file %s: %w",
				job.Path,
				printErr,
			),
		}
	}

	var diffOutput string
	wouldReformat := outputHash != job.InputHash
	if !wouldReformat {
		outBuf.Reset()
	} else {
		if opts.Safe {
			validationStartTime := time.Now()
			err := validateFormatting(
				job.Path,
				&outBuf,
				outputHash,
				lineCap,
			)
			stats.RecordValidate(time.Since(validationStartTime))
			if err != nil {
				return OutputJob{
					Index: job.Index,
					Path:  job.Path,
					Err:   err,
				}
			}
		}
		if printer.DiffEnabled && opts.DiffMode {
			diffOutput = printer.UnifiedDiff(
				job.Buffer.GetRawString(),
				outBuf.String(),
				printer.UnifiedDiffOptions{
					FromFile: job.Path,
					FromDate: printer.FormatDiffTimestamp(job.ModTime),
					ToFile:   job.Path,
					ToDate:   printer.FormatDiffTimestamp(time.Now()),
				},
			)
			outBuf.Reset()
		}
	}

	// TODO(dmlast): Migrate extractDmlFileMeta metadata extraction onto
	// pkg/dmlast once dmlfmt pipeline shares the dmlast parse representation.
	hasDevice, devLine, devCol, imports := extractDmlFileMeta(tree)

	return OutputJob{
		Index:         job.Index,
		Path:          job.Path,
		OrigMode:      job.OrigMode,
		InputHash:     job.InputHash,
		OutputHash:    outputHash,
		OutputBuffer:  outBuf.Bytes(),
		DiffOutput:    diffOutput,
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
		ModTime:   info.ModTime(),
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

	diffMode := printer.DiffEnabled && cfg.Diff
	report := NewReport(cfg.Check || diffMode)

	workers := cfg.Workers
	if workers <= 0 {
		workers = runtime.NumCPU()
	}

	jobOpts := formattingJobOptions{
		LineCap:  cfg.LineLength,
		Safe:     cfg.Safe,
		DiffMode: diffMode,
	}

	processChan := make(chan InputJob, workers*2)
	writeChan := make(chan OutputJob, workers*2)

	// Processing Pool (CPU bound, workers concurrency)
	var processWg sync.WaitGroup
	for range max(workers, 1) {
		processWg.Go(func() {
			for job := range processChan {
				writeChan <- processFormattingJobWithOptions(
					job,
					jobOpts,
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
		dispatchIdx   int
		nextEmitIdx   int
		nextJob       InputJob
		hasPending    bool
		inFlight      int
		processClosed bool
	)
	var pending map[int]OutputJob
	if diffMode {
		pending = make(map[int]OutputJob)
	}
	writeOut := writeChan

	handleResult := func(job *OutputJob) {
		if job.SyntaxErrors {
			hasErrors = true
			report.IncrementFailed()
			return
		}
		if job.Err != nil {
			emitJobError(ui, job.Err)
			hasErrors = true
			report.IncrementFailed()
			return
		}
		if job.Ignored {
			ui.Ignored(job.Path, job.IgnoreReason)
			if job.IgnoreReason == "1.2" || job.IgnoreReason == "" {
				report.IncrementIgnoredDml12()
			}
			return
		}
		if job.DeviceFailed {
			hasErrors = true
			report.IncrementFailed()
			return
		}
		if !job.WouldReformat {
			if cfg.Verbose {
				ui.Unchanged(job.Path)
			}
			report.IncrementUnchanged()
			return
		}
		if printer.DiffEnabled && diffMode {
			ui.WriteDiff(job.DiffOutput)
			ui.WouldReformat(job.Path)
			if cfg.Check {
				wouldReformat = true
			}
			report.IncrementReformatted()
			return
		}
		if cfg.Check {
			ui.WouldReformat(job.Path)
			wouldReformat = true
			report.IncrementReformatted()
			return
		}

		if err := flushReformattedFile(ui, job, stats); err != nil {
			ui.PrintError("Error: %v", err)
			hasErrors = true
			report.IncrementFailed()
			return
		}
		report.IncrementReformatted()
	}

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
			job.Index = dispatchIdx
			dispatchIdx++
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
			if !job.SyntaxErrors && job.Err == nil && !job.Ignored &&
				cfg.DeviceSet {
				job.DeviceFailed = handleDeviceJobResult(
					&job,
					resolver,
					cfg,
					ui,
					&paths,
				)
			}
			if !diffMode {
				handleResult(&job)
				continue
			}

			pending[job.Index] = job
			for {
				next, ready := pending[nextEmitIdx]
				if !ready {
					break
				}
				delete(pending, nextEmitIdx)
				nextEmitIdx++
				handleResult(&next)
			}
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
