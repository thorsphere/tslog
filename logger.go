// Required Notice: Copyright (c) 2023-2026 thorsphere (https://thorsphere.com)
//
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
// Use is governed by the PolyForm Noncommercial License 1.0.0 that can be
// found in the LICENSE.md file. Any use not permitted by the license requires a separate license.

package tslog

// Import packages.
import (
	"fmt"      // Import the fmt package to format invalid severity values.
	"log/slog" // Import the slog package for log dispatch and filtering.
	"os"       // Import the os package for logger-owned files and stdout.

	"github.com/thorsphere/tserr" // Import the tserr package for configuration errors.
	"github.com/thorsphere/tsfio" // Import the tsfio package for named log files.
)

// Logger provides severity-filtered JSON logging to a configurable destination.
// Use [New] to construct a Logger; the zero value is not ready for use.
// A Logger must not be copied after construction.
type Logger struct {
	minLvl  *slog.LevelVar // Minimum severity shared by the JSON handlers.
	logger  *slog.Logger   // Logger for the current destination.
	outFile *os.File       // Current owned file, or nil for stdout or discard.
}

// New returns an independent logger that writes to standard output at [InfoLevel]
// and above.
func New() *Logger {
	// Allocate the threshold used by every destination on this logger.
	l := &Logger{minLvl: new(slog.LevelVar)}
	// Set the initial threshold.
	l.minLvl.Set(slog.Level(defaultMinLvl))
	// Use standard output without taking ownership of it.
	l.setWriter(os.Stdout)
	// Return the configured logger.
	return l
}

// SetLevel sets the minimum severity to level. Values between named levels are
// valid. If level is outside [TraceLevel] through [FatalLevel], SetLevel clamps
// it to the nearest endpoint and returns an error.
func (l *Logger) SetLevel(level Level) error {
	// Apply the closest supported threshold, even if level is invalid.
	threshold := min(max(level, TraceLevel), FatalLevel)
	// Update the threshold used by the current and future destinations.
	l.minLvl.Set(slog.Level(threshold))
	// Report an invalid level using the original value.
	if threshold != level {
		// Return an error to indicate that the requested threshold was clamped.
		return tserr.NotExistent(fmt.Sprintf("log level %d", level))
	}
	// Return no error for a supported threshold.
	return nil
}

// SetOutput sets the destination to fn without changing the severity threshold.
// Use [StdoutLogger] for standard output, [DiscardLogger] to discard records,
// or [TmpLogger] for a new tslog_* file in the system temporary directory.
// Other values are treated as file paths.
//
// SetOutput closes the previous owned file without deleting it. On error,
// logging falls back to standard output. Do not call SetOutput concurrently
// with logging or another output change on the same logger.
func (l *Logger) SetOutput(fn tsfio.Filename) error {
	// Release any owned file before changing destinations.
	if err := l.closeOut(); err != nil {
		// Restore standard output before returning the close error.
		l.setWriter(os.Stdout)
		// Return the error with the previous file's path.
		return err
	}

	// Handle destinations that do not use an owned file.
	switch fn {
	case DiscardLogger:
		// Disable log records without encoding them to JSON.
		l.logger = slog.New(slog.DiscardHandler)
		// Return no error for the discard destination.
		return nil
	case StdoutLogger:
		// Use standard output without taking ownership of it.
		l.setWriter(os.Stdout)
		// Return no error for standard output.
		return nil
	}

	// Open the requested named or temporary file.
	f, err := openOutputFile(fn)
	// Fall back to standard output if the file could not be opened.
	if err != nil {
		// Restore standard output without changing the threshold.
		l.setWriter(os.Stdout)
		// Return the original error with operation context.
		return err
	}
	// Take ownership of the file so the next output change closes it.
	l.outFile = f
	// Route JSON records to the new file.
	l.setWriter(f)
	// Return no error for the new destination.
	return nil
}

// Trace logs a message at Trace level.
func (l *Logger) Trace(msg string) {
	// Log msg if the threshold permits Trace.
	l.tryLog(TraceLevel, msg)
}

// Debug logs a message at Debug level.
func (l *Logger) Debug(msg string) {
	// Log msg if the threshold permits Debug.
	l.tryLog(DebugLevel, msg)
}

// Info logs a message at Info level.
func (l *Logger) Info(msg string) {
	// Log msg if the threshold permits Info.
	l.tryLog(InfoLevel, msg)
}

// Warn logs a message at Warn level.
func (l *Logger) Warn(msg string) {
	// Log msg if the threshold permits Warn.
	l.tryLog(WarnLevel, msg)
}

// Error logs the message from non-nil err at [ErrorLevel].
func (l *Logger) Error(err error) {
	// Log the error message if the threshold permits Error.
	l.tryLog(ErrorLevel, err.Error())
}

// Fatal logs the message from non-nil err at [FatalLevel] without terminating
// the program.
func (l *Logger) Fatal(err error) {
	// Log the error message without exiting.
	l.tryLog(FatalLevel, err.Error())
}
