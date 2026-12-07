// Required Notice: Copyright (c) 2023-2026 thorsphere (https://thorsphere.com)
//
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
// Use is governed by the PolyForm Noncommercial License 1.0.0 that can be
// found in the LICENSE.md file. Any use not permitted by the license requires a separate license.

package tslog_test

// Import packages.
import (
	"encoding/json" // Import the json package to decode log records.
	"errors"        // Import the errors package to construct error messages.
	"os"            // Import the os package to capture stdout.
	"path/filepath" // Import the filepath package to construct fixture paths.
	"testing"       // Import the testing package for helpers and assertions.
	"time"          // Import the time package to validate log timestamps.

	"github.com/thorsphere/tsfio" // Import the tsfio package for output destinations.
	"github.com/thorsphere/tslog" // Import the tslog package to exercise the public API.
)

// testcase represents an expected log record and the message to emit.
type testcase struct {
	level tslog.Level // Severity of the record.
	in    string      // Message of the record.
}

// testcases contains one record per named severity, in ascending order.
var testcases = []*testcase{
	{level: tslog.TraceLevel, in: "test"},        // Trace record.
	{level: tslog.DebugLevel, in: " "},           // Debug record with whitespace.
	{level: tslog.InfoLevel, in: "Hello World!"}, // Info record.
	{level: tslog.WarnLevel, in: "Warning!"},     // Warn record.
	{level: tslog.ErrorLevel, in: "!12345"},      // Error record.
	{level: tslog.FatalLevel, in: "\n"},          // Fatal record with a newline that must be escaped.
}

// levelToString maps named severities to their expected JSON labels.
var levelToString = map[tslog.Level]string{
	tslog.TraceLevel: "trace", // Label for Trace.
	tslog.DebugLevel: "debug", // Label for Debug.
	tslog.InfoLevel:  "info",  // Label for Info.
	tslog.WarnLevel:  "warn",  // Label for Warn.
	tslog.ErrorLevel: "error", // Label for Error.
	tslog.FatalLevel: "fatal", // Label for Fatal.
}

// restoreDefaultLogger registers cleanup that restores the shared logger to
// its documented defaults; tests that use it must not run in parallel.
func restoreDefaultLogger(t *testing.T) {
	// Register restoration even when an assertion stops the test early.
	t.Cleanup(func() {
		// Restore the threshold even if switching destinations later reports an error.
		if err := tslog.Default().SetLevel(tslog.InfoLevel); err != nil {
			// Report a failure to restore the threshold.
			t.Errorf("restore default level: %v", err)
		}
		// Close owned output and restore stdout before the output fixture is removed.
		if err := tslog.Default().SetOutput(tslog.StdoutLogger); err != nil {
			// Report a failure while restoring stdout.
			t.Errorf("restore default output: %v", err)
		}
	})
}

// setPackageTestOutput sets the package logger's output to fn or stops the test.
func setPackageTestOutput(t *testing.T, fn tsfio.Filename) {
	// Attribute failures to the calling test.
	t.Helper()
	// Require the package wrapper to switch destinations successfully.
	if err := tslog.SetOutput(fn); err != nil {
		// Report the destination and original error.
		t.Fatalf("SetOutput(%q): %v", fn, err)
	}
}

// withTestStdout calls run with the path of a file capturing stdout for the
// duration of the call. The calling test must not run in parallel.
func withTestStdout(t *testing.T, run func(path string)) {
	// Attribute setup and cleanup failures to the calling test.
	t.Helper()
	// Use a file to capture output without needing a concurrent pipe reader.
	path := filepath.Join(t.TempDir(), "stdout.jsonl")
	// Open the capture file before changing process-wide state.
	capture, err := os.Create(path)
	// Stop if there is no capture file.
	if err != nil {
		// Report the filesystem error.
		t.Fatal(err)
	}
	// Save the original process stdout.
	stdout := os.Stdout
	// Restore stdout even if run stops the test early.
	defer func() {
		// Restore the original stream before closing the capture.
		os.Stdout = stdout
		// Detect a logger incorrectly closing a stream it does not own.
		if err := capture.Close(); err != nil {
			// Report an unexpected close failure.
			t.Errorf("close stdout capture: %v", err)
		}
	}()
	// Route stdout to the capture while the test exercises the logger.
	os.Stdout = capture
	// Let the test exercise routing and inspect the captured records.
	run(path)
}

// logPackageTestRecords emits one fixture record through each package-level logging function.
func logPackageTestRecords() {
	// Send each message to the wrapper for its severity.
	for _, record := range testcases {
		// Select the matching public wrapper.
		switch record.level {
		case tslog.TraceLevel:
			// Emit the Trace message.
			tslog.Trace(record.in)
		case tslog.DebugLevel:
			// Emit the Debug message.
			tslog.Debug(record.in)
		case tslog.InfoLevel:
			// Emit the Info message.
			tslog.Info(record.in)
		case tslog.WarnLevel:
			// Emit the Warn message.
			tslog.Warn(record.in)
		case tslog.ErrorLevel:
			// Emit the underlying Error message.
			tslog.Error(errors.New(record.in))
		case tslog.FatalLevel:
			// Emit the underlying Fatal message without terminating.
			tslog.Fatal(errors.New(record.in))
		}
	}
}

// testLoggerAll emits each fixture record in records through l at its named severity.
func testLoggerAll(t *testing.T, records []*testcase, l *tslog.Logger) {
	// Attribute fixture failures to the calling test.
	t.Helper()
	// Send each message to the method for its severity.
	for _, record := range records {
		// Select the matching public method.
		switch record.level {
		case tslog.TraceLevel:
			// Emit the Trace message.
			l.Trace(record.in)
		case tslog.DebugLevel:
			// Emit the Debug message.
			l.Debug(record.in)
		case tslog.InfoLevel:
			// Emit the Info message.
			l.Info(record.in)
		case tslog.WarnLevel:
			// Emit the Warn message.
			l.Warn(record.in)
		case tslog.ErrorLevel:
			// Emit the underlying Error message.
			l.Error(errors.New(record.in))
		case tslog.FatalLevel:
			// Emit the underlying Fatal message without terminating.
			l.Fatal(errors.New(record.in))
		default:
			// Fail if a fixture uses an unsupported severity.
			t.Fatalf("unsupported fixture severity %d", record.level)
		}
	}
}

// testMessage checks the exact field names, severity label, message, and timestamp of in.
func testMessage(t *testing.T, in []byte, want *testcase) {
	// Attribute record failures to the assertion site.
	t.Helper()
	// Preserve exact key spelling and distinguish strings from JSON null.
	var fields map[string]*string
	// Stop if the record is malformed or contains a non-string, non-null value.
	if err := json.Unmarshal(in, &fields); err != nil {
		// Report the malformed record rather than comparing incomplete data.
		t.Fatalf("decode log record %q: %v", in, err)
	}
	// Look up the severity, message, and timestamp using the documented keys.
	level, msg, stamp := fields["level"], fields["msg"], fields["time"]
	// Reject missing, null, and extra fields, including source metadata.
	if len(fields) != 3 || level == nil || msg == nil || stamp == nil {
		// Report unexpected keys or null values.
		t.Fatalf("record %q: want exactly the string fields time, level, and msg", in)
	}
	// Require the documented lowercase name for the named severity.
	if label, ok := levelToString[want.level]; !ok || *level != label {
		// Report the unexpected severity and the record that contained it.
		t.Errorf("record %q: level = %q, want %q for severity %d", in, *level, label, want.level)
	}
	// Compare decoded messages, including whitespace and escaped newlines.
	if *msg != want.in {
		// Report a message mismatch.
		t.Errorf("record %q: msg = %q, want %q", in, *msg, want.in)
	}
	// Require a parseable RFC3339Nano timestamp.
	if _, err := time.Parse(time.RFC3339Nano, *stamp); err != nil {
		// Report an invalid timestamp.
		t.Errorf("record %q: invalid RFC3339Nano timestamp: %v", in, err)
	}
}
