// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package main

import (
	"bytes"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/timoschenko/dmltools/pkg/printer"
)

func TestRunDiff_BuildTagGate(t *testing.T) {
	t.Parallel()

	if isFlagImplemented("diff") != printer.DiffEnabled {
		t.Fatalf(
			"isFlagImplemented(\"diff\") = %v, want %v",
			isFlagImplemented("diff"),
			printer.DiffEnabled,
		)
	}
	if printer.DiffEnabled {
		return
	}

	var stdout, stderr bytes.Buffer
	code := run(
		[]string{"--diff", "-c", "dml   1.4;\n"},
		&stdout,
		&stderr,
	)
	if code != ExitCodeInternalError {
		t.Fatalf("expected exit %d, got %d", ExitCodeInternalError, code)
	}
	if stdout.Len() != 0 {
		t.Errorf("expected empty stdout, got %q", stdout.String())
	}
	if !strings.Contains(
		stderr.String(),
		"Error: flag --diff is disabled in this build.",
	) {
		t.Errorf("unexpected stderr: %q", stderr.String())
	}

	tmpDir := t.TempDir()
	dmlPath := filepath.Join(tmpDir, "test.dml")
	orig := "dml   1.4;\n"
	if err := os.WriteFile(dmlPath, []byte(orig), 0600); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}

	stdout.Reset()
	stderr.Reset()
	code = run([]string{"--diff", "-q", dmlPath}, &stdout, &stderr)
	if code != ExitCodeInternalError {
		t.Fatalf("expected exit %d, got %d", ExitCodeInternalError, code)
	}
	if !strings.Contains(
		stderr.String(),
		"Error: flag --diff is disabled in this build.",
	) {
		t.Errorf("unexpected stderr with -q: %q", stderr.String())
	}
	after, err := os.ReadFile(filepath.Clean(dmlPath))
	if err != nil {
		t.Fatalf("ReadFile: %v", err)
	}
	if string(after) != orig {
		t.Fatalf("file was modified: got %q, want %q", string(after), orig)
	}
}

func TestRunDiff_File(t *testing.T) {
	t.Parallel()
	if !printer.DiffEnabled {
		t.Skip("skipping in nodiff build")
	}

	tmpDir := t.TempDir()
	dmlPath := filepath.Join(tmpDir, "test.dml")
	orig := "dml   1.4;\ndevice   test_dev;\n"
	if err := os.WriteFile(dmlPath, []byte(orig), 0600); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}

	t.Run("DiffExitsZeroAndLeavesFileUntouched", func(t *testing.T) {
		var stdout, stderr bytes.Buffer
		code := run([]string{"--diff", dmlPath}, &stdout, &stderr)
		if code != ExitCodeOK {
			t.Fatalf(
				"expected exit %d, got %d (stderr: %s)",
				ExitCodeOK,
				code,
				stderr.String(),
			)
		}

		after, err := os.ReadFile(filepath.Clean(dmlPath))
		if err != nil {
			t.Fatalf("ReadFile: %v", err)
		}
		if string(after) != orig {
			t.Fatalf("file was modified: got %q, want %q", string(after), orig)
		}

		outStr := stdout.String()
		headerRe := regexp.MustCompile(
			`^--- ` + regexp.QuoteMeta(dmlPath) +
				`\t\d{4}-\d{2}-\d{2} \d{2}:\d{2}:\d{2}\.\d{6}\+00:00\n` +
				`\+\+\+ ` + regexp.QuoteMeta(dmlPath) +
				`\t\d{4}-\d{2}-\d{2} \d{2}:\d{2}:\d{2}\.\d{6}\+00:00\n`,
		)
		if !headerRe.MatchString(outStr) {
			t.Fatalf("unexpected diff header:\n%s", outStr)
		}
		if !strings.Contains(
			outStr,
			"@@ -1,2 +1,2 @@\n-dml   1.4;\n-device   test_dev;\n+dml 1.4;\n+device test_dev;\n",
		) {
			t.Fatalf("unexpected diff body:\n%s", outStr)
		}
		if strings.Contains(outStr, "\033[") {
			t.Errorf("expected no ANSI codes in non-TTY ColorAuto mode")
		}

		errStr := stderr.String()
		wantErr := "would reformat " + dmlPath + "\n1 file would be reformatted.\n"
		if errStr != wantErr {
			t.Errorf("stderr = %q, want %q", errStr, wantErr)
		}
	})

	t.Run("DiffWithCheckExitsOne", func(t *testing.T) {
		var stdout, stderr bytes.Buffer
		code := run([]string{"--diff", "--check", dmlPath}, &stdout, &stderr)
		if code != ExitCodeWouldReformat {
			t.Fatalf("expected exit %d, got %d", ExitCodeWouldReformat, code)
		}
		if !strings.Contains(stdout.String(), "+dml 1.4;\n") {
			t.Errorf("expected diff on stdout, got %q", stdout.String())
		}
		if !strings.Contains(stderr.String(), "would reformat "+dmlPath) {
			t.Errorf("expected status on stderr, got %q", stderr.String())
		}
	})

	t.Run("DiffQuietSilencesStderrOnly", func(t *testing.T) {
		var stdout, stderr bytes.Buffer
		code := run([]string{"--diff", "-q", dmlPath}, &stdout, &stderr)
		if code != ExitCodeOK {
			t.Fatalf("expected exit %d, got %d", ExitCodeOK, code)
		}
		if !strings.Contains(stdout.String(), "+dml 1.4;\n") {
			t.Errorf(
				"expected diff on stdout even with -q, got %q",
				stdout.String(),
			)
		}
		if stderr.Len() != 0 {
			t.Errorf("expected empty stderr with -q, got %q", stderr.String())
		}
	})

	t.Run("DiffColorAndNoColor", func(t *testing.T) {
		var stdout, stderr bytes.Buffer
		code := run([]string{"--diff", "--color", dmlPath}, &stdout, &stderr)
		if code != ExitCodeOK {
			t.Fatalf("expected exit %d, got %d", ExitCodeOK, code)
		}
		outStr := stdout.String()
		if !strings.Contains(outStr, "\033[1m--- ") ||
			!strings.Contains(outStr, "\033[36m@@ ") ||
			!strings.Contains(outStr, "\033[31m-dml   1.4;\033[0m\n") ||
			!strings.Contains(outStr, "\033[32m+dml 1.4;\033[0m\n") {
			t.Errorf("expected ANSI diff colors on stdout, got %q", outStr)
		}

		stdout.Reset()
		stderr.Reset()
		code = run(
			[]string{"--diff", "--color", "--no-color", dmlPath},
			&stdout,
			&stderr,
		)
		if code != ExitCodeOK {
			t.Fatalf("expected exit %d, got %d", ExitCodeOK, code)
		}
		if strings.Contains(stdout.String(), "\033[") {
			t.Errorf(
				"expected no ANSI codes with --no-color, got %q",
				stdout.String(),
			)
		}
	})

	t.Run("DiffUnchanged", func(t *testing.T) {
		cleanPath := filepath.Join(tmpDir, "clean.dml")
		if err := os.WriteFile(
			cleanPath,
			[]byte("dml 1.4;\ndevice clean_dev;\n"),
			0600,
		); err != nil {
			t.Fatalf("WriteFile: %v", err)
		}
		var stdout, stderr bytes.Buffer
		code := run([]string{"--diff", cleanPath}, &stdout, &stderr)
		if code != ExitCodeOK {
			t.Fatalf("expected exit %d, got %d", ExitCodeOK, code)
		}
		if stdout.Len() != 0 {
			t.Errorf(
				"expected empty stdout for unchanged file, got %q",
				stdout.String(),
			)
		}
		wantErr := "1 file would be left unchanged.\n"
		if stderr.String() != wantErr {
			t.Errorf("stderr = %q, want %q", stderr.String(), wantErr)
		}
	})

	t.Run("DiffSyntaxError", func(t *testing.T) {
		badPath := filepath.Join(tmpDir, "bad.dml")
		if err := os.WriteFile(
			badPath,
			[]byte("dml 1.4; @@@ bad"),
			0600,
		); err != nil {
			t.Fatalf("WriteFile: %v", err)
		}
		var stdout, stderr bytes.Buffer
		code := run([]string{"--diff", badPath}, &stdout, &stderr)
		if code != ExitCodeInternalError {
			t.Fatalf("expected exit %d, got %d", ExitCodeInternalError, code)
		}
		if stdout.Len() != 0 {
			t.Errorf(
				"expected empty stdout on syntax error, got %q",
				stdout.String(),
			)
		}
		if !strings.Contains(stderr.String(), "error ESYNTAX:") ||
			!strings.Contains(
				stderr.String(),
				"1 file would fail to reformat.",
			) {
			t.Errorf("unexpected stderr on syntax error:\n%s", stderr.String())
		}
	})
}

func TestRunDiff_StdinAndCode(t *testing.T) {
	t.Parallel()
	if !printer.DiffEnabled {
		t.Skip("skipping in nodiff build")
	}

	t.Run("StdinChanged", func(t *testing.T) {
		var stdout, stderr bytes.Buffer
		code := runWithIO(
			[]string{"--diff", "-"},
			strings.NewReader("dml   1.4;\ndevice   dev;\n"),
			&stdout,
			&stderr,
		)
		if code != ExitCodeOK {
			t.Fatalf("expected exit %d, got %d", ExitCodeOK, code)
		}
		if !strings.Contains(stdout.String(), "--- STDIN\t") ||
			!strings.Contains(stdout.String(), "+++ STDIN\t") ||
			!strings.Contains(stdout.String(), "+device dev;\n") {
			t.Errorf("unexpected stdin diff:\n%s", stdout.String())
		}
		if stderr.String() != "would reformat -\n" {
			t.Errorf(
				"stderr = %q, want %q",
				stderr.String(),
				"would reformat -\n",
			)
		}
	})

	t.Run("StdinWithFilenameAndCheck", func(t *testing.T) {
		var stdout, stderr bytes.Buffer
		code := runWithIO(
			[]string{"--diff", "--check", "--stdin-filename", "foo.dml", "-"},
			strings.NewReader("dml   1.4;\n"),
			&stdout,
			&stderr,
		)
		if code != ExitCodeWouldReformat {
			t.Fatalf("expected exit %d, got %d", ExitCodeWouldReformat, code)
		}
		if !strings.Contains(stdout.String(), "--- foo.dml\t") {
			t.Errorf("expected foo.dml header, got %q", stdout.String())
		}
		if stderr.String() != "would reformat foo.dml\n" {
			t.Errorf("stderr = %q", stderr.String())
		}
	})

	t.Run("StdinUnchangedAndSyntaxErrorAndForceExclude", func(t *testing.T) {
		var stdout, stderr bytes.Buffer
		code := runWithIO(
			[]string{"--diff", "-"},
			strings.NewReader("dml 1.4;\ndevice dev;\n"),
			&stdout,
			&stderr,
		)
		if code != ExitCodeOK || stdout.Len() != 0 || stderr.Len() != 0 {
			t.Errorf(
				"unchanged stdin: code=%d out=%q err=%q",
				code,
				stdout.String(),
				stderr.String(),
			)
		}

		stdout.Reset()
		stderr.Reset()
		code = runWithIO(
			[]string{"--diff", "-"},
			strings.NewReader("dml 1.4; @@@"),
			&stdout,
			&stderr,
		)
		if code != ExitCodeInternalError || stdout.Len() != 0 ||
			!strings.Contains(stderr.String(), "error ESYNTAX:") {
			t.Errorf(
				"syntax error stdin: code=%d out=%q err=%q",
				code,
				stdout.String(),
				stderr.String(),
			)
		}

		stdout.Reset()
		stderr.Reset()
		code = runWithIO(
			[]string{
				"--diff",
				"--force-exclude",
				`ignored\.dml$`,
				"--stdin-filename",
				"ignored.dml",
				"-",
			},
			strings.NewReader("dml   1.4;\n"),
			&stdout,
			&stderr,
		)
		if code != ExitCodeOK || stdout.Len() != 0 {
			t.Errorf(
				"force-exclude stdin: code=%d out=%q",
				code,
				stdout.String(),
			)
		}
	})

	t.Run("CodeFlag", func(t *testing.T) {
		var stdout, stderr bytes.Buffer
		code := run(
			[]string{"--diff", "-c", "dml   1.4;\ndevice   dev;\n"},
			&stdout,
			&stderr,
		)
		if code != ExitCodeOK {
			t.Fatalf("expected exit %d, got %d", ExitCodeOK, code)
		}
		if !strings.Contains(stdout.String(), "--- <string>\t") ||
			!strings.Contains(stdout.String(), "+device dev;\n") {
			t.Errorf("unexpected -c diff:\n%s", stdout.String())
		}
		if stderr.Len() != 0 {
			t.Errorf(
				"expected empty stderr for -c --diff, got %q",
				stderr.String(),
			)
		}

		stdout.Reset()
		stderr.Reset()
		code = run(
			[]string{"--diff", "--check", "-c", "dml   1.4;\n"},
			&stdout,
			&stderr,
		)
		if code != ExitCodeWouldReformat {
			t.Fatalf("expected exit %d, got %d", ExitCodeWouldReformat, code)
		}
	})
}

func TestRunDiff_MultiWorkerDeterministicAndDevice(t *testing.T) {
	t.Parallel()
	if !printer.DiffEnabled {
		t.Skip("skipping in nodiff build")
	}

	t.Run("MultiWorkerDeterministicOrder", func(t *testing.T) {
		tmpDir := t.TempDir()
		names := []string{"a.dml", "b.dml", "c.dml", "d.dml"}
		paths := make([]string, 0, len(names))
		for _, name := range names {
			p := filepath.Join(tmpDir, name)
			devName := strings.TrimSuffix(name, ".dml")
			content := "dml   1.4;\ndevice   " + devName + ";\n"
			if err := os.WriteFile(p, []byte(content), 0600); err != nil {
				t.Fatalf("WriteFile: %v", err)
			}
			paths = append(paths, p)
		}

		var stdout, stderr bytes.Buffer
		code := run(
			[]string{"--diff", "-W", "4", tmpDir},
			&stdout,
			&stderr,
		)
		if code != ExitCodeOK {
			t.Fatalf(
				"expected exit %d, got %d (stderr: %s)",
				ExitCodeOK,
				code,
				stderr.String(),
			)
		}

		outStr := stdout.String()
		prevIdx := -1
		for _, p := range paths {
			idx := strings.Index(outStr, "--- "+p+"\t")
			if idx < 0 {
				t.Fatalf("missing diff for %s in:\n%s", p, outStr)
			}
			if idx <= prevIdx {
				t.Fatalf(
					"diff output out of order for %s (idx=%d <= prevIdx=%d)",
					p,
					idx,
					prevIdx,
				)
			}
			prevIdx = idx
		}
		if !strings.Contains(stderr.String(), "4 files would be reformatted.") {
			t.Errorf("unexpected stderr summary: %q", stderr.String())
		}
	})

	t.Run("DeviceModeWithDiff", func(t *testing.T) {
		tmpDir := t.TempDir()
		devPath := filepath.Join(tmpDir, "dev.dml")
		impPath := filepath.Join(tmpDir, "helper.dml")

		devOrig := "dml   1.4;\ndevice   my_dev;\nimport   \"helper.dml\";\n"
		impOrig := "dml   1.4;\nparam   p = 1;\n"
		if err := os.WriteFile(devPath, []byte(devOrig), 0600); err != nil {
			t.Fatalf("WriteFile dev: %v", err)
		}
		if err := os.WriteFile(impPath, []byte(impOrig), 0600); err != nil {
			t.Fatalf("WriteFile helper: %v", err)
		}

		var stdout, stderr bytes.Buffer
		code := run(
			[]string{"--diff", "--device", devPath},
			&stdout,
			&stderr,
		)
		if code != ExitCodeOK {
			t.Fatalf(
				"expected exit %d, got %d (stderr: %s)",
				ExitCodeOK,
				code,
				stderr.String(),
			)
		}
		outStr := stdout.String()
		if !strings.Contains(outStr, "--- "+devPath+"\t") ||
			!strings.Contains(outStr, "--- "+impPath+"\t") {
			t.Errorf("expected diffs for device and import, got:\n%s", outStr)
		}
		gotDev, _ := os.ReadFile(filepath.Clean(devPath))
		if string(gotDev) != devOrig {
			t.Errorf("dev.dml was modified")
		}
		gotImp, _ := os.ReadFile(filepath.Clean(impPath))
		if string(gotImp) != impOrig {
			t.Errorf("helper.dml was modified")
		}
	})
}
