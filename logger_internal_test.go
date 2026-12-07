// Required Notice: Copyright (c) 2023-2026 thorsphere (https://thorsphere.com)
//
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
// Use is governed by the PolyForm Noncommercial License 1.0.0 that can be
// found in the LICENSE.md file. Any use not permitted by the license requires a separate license.

package tslog

// Import packages.
import (
	"errors"        // Import the errors package to inspect wrapped close errors.
	"log/slog"      // Import the slog package to construct attributes for formatting tests.
	"os"            // Import the os package to inspect files and closed handles.
	"path/filepath" // Import the filepath package to scope fixture paths.
	"strings"       // Import the strings package to check the operation error text.
	"testing"       // Import the testing package for regression tests.

	"github.com/thorsphere/tsfio" // Import the tsfio package for named output paths.
)

// TestOwnedOutputClose verifies that output switches release but retain owned
// files and report the actual previous path when closing fails.
func TestOwnedOutputClose(t *testing.T) {
	// Cover successful closes for both kinds of files and a failed close for a temporary file.
	cases := []struct {
		name      string // Subtest name.
		temporary bool   // Whether to use TmpLogger.
		failClose bool   // Whether to force a close failure.
	}{
		{name: "named file"},
		{name: "temporary file", temporary: true},
		{name: "already closed temporary file", temporary: true, failClose: true},
	}
	// Run each case with independent output and cleanup.
	for _, tc := range cases {
		// Keep the owned file and assertions local to each subtest.
		t.Run(tc.name, func(t *testing.T) {
			// Use a dedicated fixture path for named output.
			fn := tsfio.Filename(filepath.Join(t.TempDir(), "owned.jsonl"))
			// Ask the logger to choose a temporary path in the temporary case.
			if tc.temporary {
				// Preserve the reserved temporary destination.
				fn = TmpLogger
			}
			// Create a logger that owns its output.
			l := New()
			// Require a successful switch before inspecting the file.
			if err := l.SetOutput(fn); err != nil {
				// Stop if no output was opened.
				t.Fatal(err)
			}
			// Save the handle to check that it was actually closed, not just detached.
			f := l.outFile
			// Require ownership of both named and temporary files.
			if f == nil {
				// Stop if there is no owned handle to verify.
				t.Fatal("logger does not own its output file")
			}
			// Clean up the test file even if the destination switch fails.
			t.Cleanup(func() {
				// Ensure the handle is closed before removing the fixture.
				_ = f.Close()
				// Remove the file only after the test has checked that it was retained.
				if err := os.Remove(f.Name()); err != nil {
					// Report fixture cleanup failures.
					t.Error(err)
				}
			})
			// Force a close error only in the failure case.
			if tc.failClose {
				// Close the file while the logger still owns it.
				if err := f.Close(); err != nil {
					// Stop if the failure fixture could not be prepared.
					t.Fatal(err)
				}
			}
			// Switch away from the owned file.
			err := l.SetOutput(DiscardLogger)
			// Verify the expected outcome for each kind of switch.
			if tc.failClose {
				// Read the formatted message beneath tserr's JSON envelope.
				diagnostic := errors.Unwrap(err)
				// Require the original error and the real file name, not a reserved destination name.
				if !errors.Is(err, os.ErrClosed) || diagnostic == nil || !strings.HasPrefix(diagnostic.Error(), "close log output "+f.Name()+" failed:") {
					// Report a misleading operation or lost cause.
					t.Fatalf("SetOutput error = %v, want close error for %q", err, f.Name())
				}
				// Verify that the following switch does not retry the failed close.
				if err := l.SetOutput(DiscardLogger); err != nil {
					// Report stale ownership after the failed close.
					t.Fatal(err)
				}
			} else if err != nil {
				// Report an unexpected close failure.
				t.Fatal(err)
			}
			// Require a closed handle even though the path remains valid.
			if _, err := f.Stat(); !errors.Is(err, os.ErrClosed) {
				// Report if the switch leaked the file handle.
				t.Fatalf("Stat on previous handle = %v, want closed file", err)
			}
			// Verify that switching does not remove the previous file.
			if _, err := os.Stat(f.Name()); err != nil {
				// Report a missing or inaccessible file.
				t.Fatalf("previous output %q was not retained: %v", f.Name(), err)
			}
		})
	}
}

// TestOpenTemporaryOutputFailure verifies that a failed temporary file creation
// reports the requested pattern and preserves the filesystem error.
func TestOpenTemporaryOutputFailure(t *testing.T) {
	// Use a directory that does not exist rather than relying on permissions.
	missing := filepath.Join(t.TempDir(), "missing")
	// Override the system temporary directory for this non-parallel test.
	t.Setenv("TMPDIR", missing)
	// Skip on platforms that do not honor TMPDIR.
	if os.TempDir() != missing {
		// Avoid creating a real output if the override did not take effect.
		t.Skip("os.TempDir does not use TMPDIR on this platform")
	}
	// Attempt to open a file in the missing temporary directory.
	f, err := openOutputFile(TmpLogger)
	// Close and remove any unexpected file before reporting the failure.
	if f != nil {
		// Register removal before closing so closing runs first.
		t.Cleanup(func() { _ = os.Remove(f.Name()) })
		// Release the file before fixture cleanup.
		t.Cleanup(func() { _ = f.Close() })
		// A failed open must not return a handle.
		t.Fatalf("openOutputFile(%q) returned a file with error %v", TmpLogger, err)
	}
	// Require the original filesystem error to remain inspectable.
	var pathErr *os.PathError
	// Check both the missing-directory cause and the attempted file location.
	if !errors.Is(err, os.ErrNotExist) || !errors.As(err, &pathErr) || filepath.Dir(pathErr.Path) != missing {
		// Report the missing or incorrect cause.
		t.Fatalf("openOutputFile(%q) error = %v, want a path error under %q", TmpLogger, err, missing)
	}
	// Inspect the operation context beneath tserr's JSON envelope.
	diagnostic := errors.Unwrap(err)
	// Require the temporary file pattern in the operation diagnostic.
	if diagnostic == nil || !strings.HasPrefix(diagnostic.Error(), "create temp file tslog_* failed:") {
		// Report incorrect operation context.
		t.Fatalf("openOutputFile(%q) error = %v, want create error for tslog_*", TmpLogger, err)
	}
}

// TestReplaceLevel verifies that non-severity attributes keep their original values.
func TestReplaceLevel(t *testing.T) {
	// Cover a different key, a same-named string, and a grouped severity value.
	cases := []struct {
		name   string    // Subtest name.
		groups []string  // Groups containing the attribute.
		attr   slog.Attr // Attribute to preserve.
	}{
		{name: "message", attr: slog.String(slog.MessageKey, "message")},
		{name: "string level", attr: slog.String(slog.LevelKey, "custom")},
		{name: "grouped level", groups: []string{"details"}, attr: slog.Any(slog.LevelKey, slog.LevelWarn)},
	}
	// Check each attribute independently.
	for _, tc := range cases {
		// Keep the input and diagnostic local to the case.
		t.Run(tc.name, func(t *testing.T) {
			// Require the formatter to return the original key and value.
			if got := replaceLevel(tc.groups, tc.attr); !got.Equal(tc.attr) {
				// Report any unexpected rewrite.
				t.Fatalf("replaceLevel(%v, %v) = %v, want unchanged", tc.groups, tc.attr, got)
			}
		})
	}
}
