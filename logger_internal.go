// Required Notice: Copyright (c) 2023-2026 thorsphere (https://thorsphere.com)
//
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
// Use is governed by the PolyForm Noncommercial License 1.0.0 that can be
// found in the LICENSE.md file. Any use not permitted by the license requires a separate license.

package tslog

// Import packages.
import (
	"context"  // Import the context package for log dispatch.
	"io"       // Import the io package for JSON output writers.
	"log/slog" // Import the slog package for JSON record handling.
	"os"       // Import the os package for named and temporary files.

	"github.com/thorsphere/tserr" // Import the tserr package to wrap file errors.
	"github.com/thorsphere/tsfio" // Import the tsfio package to validate and open named files.
)

// closeOut releases the current owned file and returns any close error.
// It does nothing when the current destination is not owned by the logger.
func (l *Logger) closeOut() error {
	// Save the file so its name is available even after clearing ownership.
	f := l.outFile
	// Leave stdout and discard alone because neither is owned.
	if f == nil {
		// Return no error when there is nothing to close.
		return nil
	}

	// Clear ownership so a failed close is not retried on a later switch.
	l.outFile = nil
	// Close the file before changing destinations.
	if err := f.Close(); err != nil {
		// Report the actual file path and preserve the underlying error.
		return tserr.Op(&tserr.OpArgs{Op: "close log output", Fn: f.Name(), Err: err})
	}
	// Return no error after closing the file.
	return nil
}

// openOutputFile returns an owned log file for fn or an error. The caller
// handles the stdout and discard destinations before calling openOutputFile.
func openOutputFile(fn tsfio.Filename) (*os.File, error) {
	// Create a new file in the system temporary directory for the reserved name.
	if fn == TmpLogger {
		// Construct the pattern for temporary log files.
		pattern := defaultPattern + "_*"
		// Open a new temporary file using the system default location.
		f, err := os.CreateTemp("", pattern)
		// Report temporary file creation failures with the requested pattern.
		if err != nil {
			// Preserve the original filesystem error.
			return nil, tserr.Op(&tserr.OpArgs{Op: "create temp file", Fn: pattern, Err: err})
		}
		// Return the new temporary file for logging.
		return f, nil
	}
	// Let tsfio validate the name and open the file for append.
	return tsfio.OpenFile(fn)
}

// setWriter routes JSON records to w without changing the threshold or ownership.
func (l *Logger) setWriter(w io.Writer) {
	// Keep slog's JSON timestamp encoding and customize the severity label.
	h := slog.NewJSONHandler(w, &slog.HandlerOptions{Level: l.minLvl, ReplaceAttr: replaceLevel})
	// Use the new handler for subsequent logging calls.
	l.logger = slog.New(h)
}

// tryLog logs msg at lvl if the current destination and threshold allow it.
func (l *Logger) tryLog(lvl Level, msg string) {
	// Let the current handler decide whether to emit the record.
	l.logger.Log(context.Background(), slog.Level(lvl), msg)
}

// replaceLevel returns the built-in severity attribute with a lowercase label,
// leaving other attributes unchanged.
func replaceLevel(groups []string, a slog.Attr) slog.Attr {
	// Ignore grouped attributes and keys other than the built-in severity key.
	if len(groups) != 0 || a.Key != slog.LevelKey {
		// Keep the original attribute.
		return a
	}
	// Recognize slog's severity value without assuming that every level key holds one.
	severity, ok := a.Value.Any().(slog.Level)
	// Leave same-named attributes of other types unchanged.
	if !ok {
		// Keep the original value rather than failing the log call.
		return a
	}
	// Map the severity to the corresponding lowercase label.
	switch lvl := Level(severity); {
	case lvl <= TraceLevel:
		// Emit the lowercase trace label.
		a.Value = slog.StringValue(traceString)
	case lvl <= DebugLevel:
		// Emit the lowercase debug label.
		a.Value = slog.StringValue(debugString)
	case lvl <= InfoLevel:
		// Emit the lowercase info label.
		a.Value = slog.StringValue(infoString)
	case lvl <= WarnLevel:
		// Emit the lowercase warn label.
		a.Value = slog.StringValue(warnString)
	case lvl <= ErrorLevel:
		// Emit the lowercase error label.
		a.Value = slog.StringValue(errorString)
	default:
		// Emit the lowercase fatal label.
		a.Value = slog.StringValue(fatalString)
	}
	// Return the formatted severity attribute.
	return a
}
