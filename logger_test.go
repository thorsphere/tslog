// Required Notice: Copyright (c) 2023-2026 thorsphere (https://thorsphere.com)
//
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
// Use is governed by the PolyForm Noncommercial License 1.0.0 that can be
// found in the LICENSE.md file. Any use not permitted by the license requires a separate license.

package tslog_test

// Import packages.
import (
	"bytes"         // Import the bytes package to split newline-delimited records.
	"encoding/json" // Import the json package to inspect record fields.
	"os"            // Import the os package to capture stdout and read log files.
	"path/filepath" // Import the filepath package to construct fixture paths.
	"testing"       // Import the testing package for regression tests.

	"github.com/thorsphere/tsfio" // Import the tsfio package for the Filename type.
	"github.com/thorsphere/tslog" // Import the tslog package to test the public API.
)

// TestLoggerThreshold verifies that valid and clamped thresholds survive output changes.
func TestLoggerThreshold(t *testing.T) {
	// Define the index of the first expected record in testcases for each threshold.
	cases := []struct {
		name  string      // Subtest name.
		level tslog.Level // Requested threshold.
		first int         // Index of the first visible record.
		fail  bool        // Whether SetLevel should report clamping.
	}{
		{name: "equal", level: tslog.WarnLevel, first: 3},
		{name: "between", level: tslog.InfoLevel + 1, first: 3},
		{name: "below trace", level: tslog.TraceLevel - 1, first: 0, fail: true},
		{name: "above fatal", level: tslog.FatalLevel + 1, first: 5, fail: true},
	}
	// Exercise every threshold against all six named severities.
	for _, tc := range cases {
		// Isolate the logger and output file for each threshold.
		t.Run(tc.name, func(t *testing.T) {
			// Create a file path that is unique to this subtest.
			path := tsfio.Filename(filepath.Join(t.TempDir(), "records.jsonl"))
			// Create a logger that does not affect the package default.
			l := tslog.New()
			// Enter discard mode before setting the threshold.
			setTestOutput(t, l, tslog.DiscardLogger)
			// Check whether the threshold was accepted or clamped.
			if err := l.SetLevel(tc.level); (err != nil) != tc.fail {
				// Stop if SetLevel reports the wrong outcome.
				t.Fatalf("SetLevel(%d) = %v, want error: %t", tc.level, err, tc.fail)
			}
			// Emit a record that must not appear in the next destination.
			l.Info("discarded record")
			// Switch to the fixture without resetting the threshold.
			setTestOutput(t, l, path)
			// Close the file before fixture removal even if an assertion fails.
			t.Cleanup(func() { setTestOutput(t, l, tslog.DiscardLogger) })
			// Emit all severities, including any that should be filtered out.
			testLoggerAll(t, testcases, l)
			// Check both expected records and the absence of extra records.
			assertLoggerRecords(t, string(path), testcases[tc.first:])
		})
	}
}

// TestLoggerOutputFallback verifies that a failed switch leaves the old output
// untouched and routes subsequent records to stdout at the existing threshold.
func TestLoggerOutputFallback(t *testing.T) {
	// Create an isolated folder for the capture and previous output.
	dir := t.TempDir()
	// Create a regular file to capture standard output without using a pipe.
	capture, err := os.Create(filepath.Join(dir, "stdout.jsonl"))
	// Require a valid capture file before substituting stdout.
	if err != nil {
		// Stop if stdout cannot be captured.
		t.Fatal(err)
	}
	// Save stdout so the process-wide change can be undone.
	stdout := os.Stdout
	// Restore stdout and close the capture before fixture cleanup.
	t.Cleanup(func() {
		// Restore the original stdout even after a failed assertion.
		os.Stdout = stdout
		// Report if stdout was incorrectly closed by the logger.
		if err := capture.Close(); err != nil {
			// Report the unexpected close error.
			t.Error(err)
		}
	})
	// Capture stdout for this non-parallel test.
	os.Stdout = capture
	// Create an isolated logger and owned destination.
	l := tslog.New()
	// Name the previous destination so it can be inspected after the failed switch.
	previous := tsfio.Filename(filepath.Join(dir, "previous.jsonl"))
	// Begin with a valid owned destination.
	setTestOutput(t, l, previous)
	// Release any remaining owned file before restoring stdout.
	t.Cleanup(func() { setTestOutput(t, l, tslog.DiscardLogger) })
	// Set a threshold above the default so a reset would be observable.
	if err := l.SetLevel(tslog.WarnLevel); err != nil {
		// Stop if the test cannot establish its threshold.
		t.Fatal(err)
	}
	// Write one record to the previous destination.
	l.Warn("previous record")
	// Try to switch to a destination that is not a regular file.
	if err := l.SetOutput(tsfio.Filename(dir)); err == nil {
		// Require an error for a directory.
		t.Fatal("SetOutput accepted a directory")
	}
	// Verify that fallback still filters Info and emits Warn.
	l.Info("filtered after fallback")
	// Log a visible record to fallback standard output.
	l.Warn("fallback record")
	// Leave stdout to verify that switching does not close it.
	setTestOutput(t, l, tslog.DiscardLogger)
	// Emit a record that must not reach either file.
	l.Warn("discarded after fallback")
	// Check the previous file and the stdout capture for exactly one record each.
	assertLoggerRecords(t, string(previous), []*testcase{{level: tslog.WarnLevel, in: "previous record"}})
	// Confirm that fallback emitted no filtered or discarded records.
	assertLoggerRecords(t, capture.Name(), []*testcase{{level: tslog.WarnLevel, in: "fallback record"}})
}

// setTestOutput sets l to fn or stops the test if the destination cannot be set.
func setTestOutput(t *testing.T, l *tslog.Logger, fn tsfio.Filename) {
	// Attribute failures to the calling test.
	t.Helper()
	// Require a successful destination change.
	if err := l.SetOutput(fn); err != nil {
		// Report the destination and original error.
		t.Fatalf("SetOutput(%q): %v", fn, err)
	}
}

// assertLoggerRecords checks the exact number and contents of JSON records in path.
func assertLoggerRecords(t *testing.T, path string, want []*testcase) {
	// Attribute failures to the assertion site.
	t.Helper()
	// Read the full output before any fixture is cleared or removed.
	data, err := os.ReadFile(path)
	// Require a readable log file.
	if err != nil {
		// Stop if the records cannot be read.
		t.Fatal(err)
	}
	// Split records at newline boundaries and require the final newline.
	lines := bytes.Split(data, []byte{'\n'})
	// Reject missing or extra records, including additional blank lines.
	if len(lines) != len(want)+1 || len(lines[len(lines)-1]) != 0 {
		// Print the actual output to help diagnose filtering or framing failures.
		t.Fatalf("want %d newline-terminated records in %q, got %q", len(want), path, data)
	}
	// Check each JSON record in order.
	for i, record := range want {
		// Decode the object separately to detect extra fields such as source.
		var fields map[string]json.RawMessage
		// Require exactly the three documented fields; testMessage checks their names and values.
		if err := json.Unmarshal(lines[i], &fields); err != nil || len(fields) != 3 {
			// Stop on malformed or unexpected JSON output.
			t.Fatalf("want three JSON fields in record %d, got %s (decode error: %v)", i, lines[i], err)
		}
		// Compare severity, message, and timestamp with the public format.
		testMessage(t, lines[i], record)
	}
}
