// Required Notice: Copyright (c) 2023-2026 thorsphere (https://thorsphere.com)
//
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
// Use is governed by the PolyForm Noncommercial License 1.0.0 that can be
// found in the LICENSE.md file. Any use not permitted by the license requires a separate license.

// Package tslog provides severity-filtered, newline-delimited JSON logging.
//
// The package-level logging functions use the shared logger returned by
// [Default]. Use [New] for an independently configured logger. Both start
// at [InfoLevel] and write to standard output.
//
// Each record has a time in RFC3339Nano format, a lowercase level, and a msg.
// Configuration operations return errors; logging calls do not report write
// errors. Logging at [FatalLevel] does not terminate the program.
package tslog

// Import packages.
import (
	"log/slog" // Import the slog package for the underlying severity levels.
	"time"     // Import the time package for the record timestamp format.

	"github.com/thorsphere/tsfio" // Import the tsfio package for the Filename type.
)

// Level represents the severity of a logging event.
// Thresholds can use any value from [TraceLevel] through [FatalLevel].
type Level slog.Level

// StdoutLogger, DiscardLogger, and TmpLogger are reserved output names.
const (
	StdoutLogger  tsfio.Filename = "stdout"  // Write to standard output.
	DiscardLogger tsfio.Filename = "discard" // Discard all records.
	TmpLogger     tsfio.Filename = "tmp"     // Write to a new temporary file.
)

// TraceLevel through FatalLevel are the named severities, in increasing order.
const (
	TraceLevel Level = Level(slog.LevelDebug - 4) // Fine-grained execution traces.
	DebugLevel Level = Level(slog.LevelDebug)     // Diagnostic details.
	InfoLevel  Level = Level(slog.LevelInfo)      // Normal application events.
	WarnLevel  Level = Level(slog.LevelWarn)      // Unexpected but recoverable conditions.
	ErrorLevel Level = Level(slog.LevelError)     // Operation failures.
	FatalLevel Level = Level(slog.LevelError + 4) // Critical failures; logging does not exit.
)

// traceString through fatalString are the severity labels used in JSON records.
const (
	traceString string = "trace" // Trace level as string
	debugString string = "debug" // Debug level as string
	infoString  string = "info"  // Info level as string
	warnString  string = "warn"  // Warn level as string
	errorString string = "error" // Error level as string
	fatalString string = "fatal" // Fatal level as string
)

// timeLayout, defaultPattern, and defaultMinLvl define the logging defaults.
const (
	timeLayout     string = time.RFC3339Nano // JSON timestamp format.
	defaultPattern string = "tslog"          // Temporary file name prefix.
	defaultMinLvl  Level  = InfoLevel        // Initial logging threshold.
)

// globalLogger is the shared logger used by the package-level functions.
var globalLogger = New()

// Default returns the shared logger used by the package-level functions.
func Default() *Logger {
	// Return the shared instance so configuration changes affect package-level logging.
	return globalLogger
}

// SetLevel sets the default logger's minimum severity to level. Events at level
// or higher are eligible for logging. Values between named levels are valid.
// If level is outside [TraceLevel] through [FatalLevel], SetLevel clamps it to
// the nearest endpoint and returns an error.
func SetLevel(level Level) error {
	// Apply the threshold to the shared logger.
	return globalLogger.SetLevel(level)
}

// SetOutput sets the default logger's destination to fn without changing its
// severity threshold. Use [StdoutLogger] to write to standard output,
// [DiscardLogger] to discard records, or [TmpLogger] to write to a new tslog_*
// file in the system temporary directory. Other values are treated as file paths.
//
// Switching closes the previous logger-owned file without deleting it. If
// SetOutput returns an error, the logger falls back to standard output. Do not
// call SetOutput concurrently with logging or another output change on [Default].
func SetOutput(fn tsfio.Filename) error {
	// Apply the destination to the shared logger.
	return globalLogger.SetOutput(fn)
}

// Trace logs msg at [TraceLevel] on the default logger.
func Trace(msg string) {
	// Send the event to the shared logger.
	globalLogger.Trace(msg)
}

// Debug logs msg at [DebugLevel] on the default logger.
func Debug(msg string) {
	// Send the event to the shared logger.
	globalLogger.Debug(msg)
}

// Info logs msg at [InfoLevel] on the default logger.
func Info(msg string) {
	// Send the event to the shared logger.
	globalLogger.Info(msg)
}

// Warn logs msg at [WarnLevel] on the default logger.
func Warn(msg string) {
	// Send the event to the shared logger.
	globalLogger.Warn(msg)
}

// Error logs the message from err at [ErrorLevel] on the default logger.
// The caller must provide a non-nil err.
func Error(err error) {
	// Send the error to the shared logger.
	globalLogger.Error(err)
}

// Fatal logs the message from err at [FatalLevel] on the default logger
// without terminating the program. The caller must provide a non-nil err.
func Fatal(err error) {
	// Send the error to the shared logger.
	globalLogger.Fatal(err)
}
