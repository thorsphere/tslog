# tslog

[![Go Reference](https://pkg.go.dev/badge/github.com/thorsphere/tslog.svg)](https://pkg.go.dev/github.com/thorsphere/tslog)
![GitHub go.mod Go version](https://img.shields.io/github/go-mod/go-version/thorsphere/tslog)
![GitHub release (latest by date)](https://img.shields.io/github/v/release/thorsphere/tslog)
![GitHub Top Language](https://img.shields.io/github/languages/top/thorsphere/tslog)
[![CodeFactor](https://www.codefactor.io/repository/github/thorsphere/tslog/badge)](https://www.codefactor.io/repository/github/thorsphere/tslog)
![OSS Lifecycle](https://img.shields.io/osslifecycle/thorsphere/tslog)

`tslog` is a Go package for severity-filtered, newline-delimited JSON logging built on [`log/slog`](https://pkg.go.dev/log/slog). Use the shared logger without configuration, or create independent loggers that write to stdout, append to a named file, write to a temporary file, or discard records.

---

## Quick start

This checkout requires Go 1.27 or later. From your Go module, add the package:

```sh
go get github.com/thorsphere/tslog
```

```go
package main

import (
    "log"

    "github.com/thorsphere/tslog"
)

func main() {
    tslog.Info("service started")

    workerLog := tslog.New()
    if err := workerLog.SetLevel(tslog.DebugLevel); err != nil {
        log.Fatal(err)
    }
    workerLog.Debug("worker ready")
}
```

Example output (timestamps vary):

```jsonl
{"time":"2026-12-07T12:00:00Z","level":"info","msg":"service started"}
{"time":"2026-12-07T12:00:00Z","level":"debug","msg":"worker ready"}
```

The package-level functions (`Trace`, `Debug`, `Info`, `Warn`, `Error`, and `Fatal`) use the shared logger returned by `tslog.Default()`. `tslog.New()` returns an independent logger; the zero value of `tslog.Logger` is not ready to use. Both the shared logger and new loggers initially write to stdout at `InfoLevel` and above.

---

## Configuration

### Severity threshold

Use `SetLevel` to log events at or above a threshold. The named levels, from lowest to highest, are `TraceLevel`, `DebugLevel`, `InfoLevel`, `WarnLevel`, `ErrorLevel`, and `FatalLevel`. Thresholds between named levels are valid. Values outside `TraceLevel` through `FatalLevel` return an error and clamp the threshold to the nearest endpoint.

### Output destination

`SetOutput` takes a [`tsfio.Filename`](https://pkg.go.dev/github.com/thorsphere/tsfio#Filename). The following names are reserved:

| Constant | Value | Destination |
| --- | --- | --- |
| `tslog.StdoutLogger` | `stdout` | Standard output (default) |
| `tslog.TmpLogger` | `tmp` | A new `tslog_*` file in the system temporary directory |
| `tslog.DiscardLogger` | `discard` | No output |

Any other value is treated as a file path. For example, `workerLog.SetOutput("worker.log")` directs records to a named file opened for append.

Switching closes the previous logger-owned file without deleting it. If a switch fails, `SetOutput` returns an error and falls back to stdout. Neither a successful switch nor a fallback changes the severity threshold. Do not call `SetOutput` concurrently with logging or another output change on the same logger.

Use `tslog.SetLevel` and `tslog.SetOutput` to configure the shared logger, or call the corresponding methods on a logger returned by `tslog.New()`. Check the errors returned by these configuration calls.

---

## Output

Each record is a newline-terminated JSON object with a `time` timestamp in `time.RFC3339Nano` format, a lowercase `level`, and a `msg` string. Source metadata is not included.

`Error` and `Fatal` require a non-nil error and use its `Error()` string as the message. Unlike `log.Fatal` from the standard library, `tslog.Fatal` does not terminate the program. Logging calls do not return write errors.

---

## Documentation & Resources

- [Go Package Documentation](https://pkg.go.dev/github.com/thorsphere/tslog) — Complete API reference
- [Open Source Insights](https://deps.dev/go/github.com%2Fthorsphere%2Ftslog) — Dependency analysis

---

## ⚖️ License & Commercial Usage

Required Notice: Copyright (c) 2023-2026 thorsphere (https://thorsphere.com)

This project is publicly available under the [PolyForm Noncommercial License 1.0.0](LICENSE.md) (`PolyForm-Noncommercial-1.0.0`). That license permits noncommercial purposes and certain uses by qualifying organizations. If your intended use is not permitted by the public license, contact thorsphere for a separate license.

### 💼 Commercial Licensing & Inquiries

To purchase a commercial license or discuss custom terms, please reach out directly:

- 📩 **Contact:** business at thorsphere dot com
- 💬 **Response Time:** Usually within a couple of business days.

*Please include your company name and a brief overview of your use case so I can provide the right licensing details.*