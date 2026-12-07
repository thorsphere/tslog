// Required Notice: Copyright (c) 2023-2026 thorsphere (https://thorsphere.com)
//
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
// Use is governed by the PolyForm Noncommercial License 1.0.0 that can be
// found in the LICENSE.md file. Any use not permitted by the license requires a separate license.

package tslog_test

// Import packages.
import (
	"os"            // Import the os package to discover temporary log files.
	"path/filepath" // Import the filepath package to construct fixture paths.
	"strings"       // Import the strings package to check temporary file names.
	"testing"       // Import the testing package for public API tests.

	"github.com/thorsphere/tsfio" // Import the tsfio package for named log files.
	"github.com/thorsphere/tslog" // Import the tslog package to test its public API.
)

// TestNewDefaults verifies that a fresh logger writes to stdout at Info and above.
func TestNewDefaults(t *testing.T) {
	// Capture the stdout that New sees without changing the default logger.
	withTestStdout(t, func(path string) {
		// Use the new logger without changing its configuration.
		testLoggerAll(t, testcases, tslog.New())
		// Require exactly Info, Warn, Error, and Fatal in order.
		assertLoggerRecords(t, path, testcases[2:])
	})
}

// TestPackageThreshold verifies package-level filtering, threshold equality,
// intermediate levels, and clamping after configuration errors.
func TestPackageThreshold(t *testing.T) {
	// Define the first visible record and expected error for each threshold.
	cases := []struct {
		name  string      // Subtest name.
		level tslog.Level // Requested threshold.
		first int         // Index of the first visible record in testcases.
		fail  bool        // Whether SetLevel should report clamping.
	}{
		{name: "trace", level: tslog.TraceLevel, first: 0},
		{name: "debug", level: tslog.DebugLevel, first: 1},
		{name: "info", level: tslog.InfoLevel, first: 2},
		{name: "warn", level: tslog.WarnLevel, first: 3},
		{name: "error", level: tslog.ErrorLevel, first: 4},
		{name: "fatal", level: tslog.FatalLevel, first: 5},
		{name: "between info and warn", level: tslog.InfoLevel + 1, first: 3},
		{name: "below trace", level: tslog.TraceLevel - 1, first: 0, fail: true},
		{name: "above fatal", level: tslog.FatalLevel + 1, first: 5, fail: true},
	}
	// Exercise all named severities at each threshold.
	for _, tc := range cases {
		// Keep each threshold and its output isolated from other cases.
		t.Run(tc.name, func(t *testing.T) {
			// Use a fresh file so the assertions run before fixture cleanup.
			path := filepath.Join(t.TempDir(), "records.jsonl")
			// Restore the shared logger and close its file before fixture removal.
			restoreDefaultLogger(t)
			// Route the package-level functions to this case's file.
			setPackageTestOutput(t, tsfio.Filename(path))
			// Require the expected SetLevel result before checking its effect.
			if err := tslog.SetLevel(tc.level); (err != nil) != tc.fail {
				// Report an unexpected success or error.
				t.Fatalf("SetLevel(%d) = %v, want error: %t", tc.level, err, tc.fail)
			}
			// Emit all severities, including records that should be filtered.
			logPackageTestRecords()
			// Check the full output, including the absence of extra records.
			assertLoggerRecords(t, path, testcases[tc.first:])
		})
	}
}

// TestPackageStdoutAndDiscard verifies explicit stdout, error fallback, sharing
// with Default, and discard behavior for records that pass the threshold.
func TestPackageStdoutAndDiscard(t *testing.T) {
	// Exercise both ways of routing the package logger to stdout.
	for _, tc := range []struct {
		name     string // Subtest name.
		fallback bool   // Whether to reach stdout through an output error.
	}{
		{name: "explicit stdout"},
		{name: "fallback stdout", fallback: true},
	} {
		// Keep output captures and configuration local to each case.
		t.Run(tc.name, func(t *testing.T) {
			// Reset the shared logger after the stdout capture restores os.Stdout.
			restoreDefaultLogger(t)
			// Establish a threshold above the default to detect resets on output changes.
			if err := tslog.SetLevel(tslog.WarnLevel); err != nil {
				// Stop if the threshold is not usable.
				t.Fatal(err)
			}
			// Capture stdout for routing and discard assertions.
			withTestStdout(t, func(path string) {
				// Start elsewhere so fallback must actually switch destinations.
				setPackageTestOutput(t, tslog.DiscardLogger)
				// Select stdout explicitly or trigger fallback with a directory.
				if !tc.fallback {
					// Require the reserved destination to succeed.
					setPackageTestOutput(t, tslog.StdoutLogger)
				} else if err := tslog.SetOutput(tsfio.Filename(t.TempDir())); err == nil {
					// Require the package wrapper to propagate the error.
					t.Fatal("SetOutput accepted a directory")
				}
				// The threshold must still exclude Info.
				tslog.Info("filtered")
				// Emit through both public paths to the same configured destination.
				tslog.Warn("package logger")
				tslog.Default().Warn("shared logger")
				// Discard a record that would otherwise be visible on stdout.
				setPackageTestOutput(t, tslog.DiscardLogger)
				tslog.Warn("discarded")
				// Require exactly the two records emitted while stdout was selected.
				assertLoggerRecords(t, path, []*testcase{
					{level: tslog.WarnLevel, in: "package logger"},
					{level: tslog.WarnLevel, in: "shared logger"},
				})
			})
		})
	}
}

// TestPackageTmpOutput verifies that TmpLogger writes to a retained temporary file.
func TestPackageTmpOutput(t *testing.T) {
	// Restrict temporary output to a fixture owned by this test.
	dir := t.TempDir()
	// Override TMPDIR only for this non-parallel test.
	t.Setenv("TMPDIR", dir)
	// Skip if the platform would create an output file outside the fixture.
	if os.TempDir() != dir {
		// Avoid leaving an unknown file in the system temporary directory.
		t.Skip("os.TempDir does not use TMPDIR on this platform")
	}
	// Restore the default configuration before the temporary directory is removed.
	restoreDefaultLogger(t)
	// Make the temporary-output assertion independent of the initial threshold.
	if err := tslog.SetLevel(tslog.InfoLevel); err != nil {
		// Stop if the threshold is not usable.
		t.Fatal(err)
	}
	// Open temporary output and write a record through the package API.
	setPackageTestOutput(t, tslog.TmpLogger)
	tslog.Info("temporary record")
	// Close the owned output before checking that the file was retained.
	setPackageTestOutput(t, tslog.DiscardLogger)
	// Locate the file created by TmpLogger.
	entries, err := os.ReadDir(dir)
	// Stop if the fixture cannot be inspected.
	if err != nil {
		// Report the filesystem error.
		t.Fatal(err)
	}
	// Require exactly one regular file with the documented prefix.
	if len(entries) != 1 || !entries[0].Type().IsRegular() || !strings.HasPrefix(entries[0].Name(), "tslog_") {
		// Report missing, extra, or incorrectly named output.
		t.Fatalf("want one tslog_* file in %q, got %v", dir, entries)
	}
	// Verify the retained output rather than just checking that it exists.
	assertLoggerRecords(t, filepath.Join(dir, entries[0].Name()), []*testcase{{level: tslog.InfoLevel, in: "temporary record"}})
}
