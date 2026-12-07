# Engineering & AI Collaboration Guidelines

These instructions apply throughout the repository. Prioritize API compatibility, correct severity filtering, safe output ownership, and regression coverage.

---

## Architecture and Scope

`github.com/thorsphere/tslog` is a single Go package for severity-filtered JSON logging built on `log/slog`. It provides a package-wide default logger and independently configurable instances. See the package comment in [`log.go`](log.go) for the overview and [`README.md`](README.md) for usage examples.

| Files | Responsibility |
| --- | --- |
| [`log.go`](log.go) | Package documentation, severity and destination constants, default logger, and package-level wrappers. |
| [`logger.go`](logger.go) | `Logger` construction, threshold and destination configuration, and logging methods. |
| [`logger_internal.go`](logger_internal.go) | Output ownership and cleanup, JSON handler setup, log dispatch, and record formatting. |
| [`log_test.go`](log_test.go), [`log_util_test.go`](log_util_test.go) | External-package API tests, fixtures, and JSON record assertions. |

Use the Go standard library and the existing `tserr` and `tsfio` dependencies. `tserr` provides error constructors and wrapping; `tsfio` validates and opens named log files and supplies the public `Filename` type. Do not add dependencies, executables, CLI entry points, or HTTP wiring. Application integration belongs in consumers.

## API Contracts

- **Initialization:** Use `New()` rather than the zero value of `Logger`. New instances start at `InfoLevel` on stdout. `Default()` returns the shared, mutable logger used by the package-level functions; it starts with the same settings.
- **Filtering:** Log events at or above the configured threshold. `SetLevel` accepts every value from `TraceLevel` to `FatalLevel`, including values between named levels. Out-of-range values return an error and clamp the threshold to the nearest endpoint.
- **Destinations:** `SetOutput` takes a `tsfio.Filename`. Preserve the reserved `StdoutLogger`, `DiscardLogger`, and `TmpLogger` values; all other values are treated as file paths. Output changes preserve the threshold and close the previous logger-owned file, not stdout or stderr. A failed change returns an error and falls back to stdout, not the previous destination. Switching away from temporary output closes the file but does not delete it. Do not assume `SetOutput` can run concurrently with logging or another output change.
- **Records:** Preserve newline-delimited JSON with `time` (RFC3339Nano), `level` (lowercase), and `msg`, without source metadata. `Error` and `Fatal` use the supplied error's `Error()` string and require a non-nil error. `Fatal` only logs; it does not exit or panic as a shutdown mechanism. Logging calls do not return write errors.
- **Configuration errors:** Return errors to callers rather than logging or panicking. Use `tserr` for validation and preserve underlying errors when adding operation context. Do not change the signatures of the existing logging calls to report errors without an explicit API decision.

## Go Style

- **File header:** Every new `.go` file starts with the thorsphere `Required Notice:`
  copyright line and the `PolyForm-Noncommercial-1.0.0` SPDX license header.
  Follow the header format in [`log.go`](log.go).
- **Imports:** Precede the import block with `// Import packages` and annotate
  every import inline, e.g. `"strings" // Import the strings package for string manipulation.`
- **Comments:** Doc comment on every declaration — functions (exported
  and unexported), types, and package-level vars/consts. Narrate defensive
  steps inline: `// If the user cancels, return an error.`,
  `// Return no error to indicate success.`
- **Atomic lines:** Comment every code line that carries behavior of its
  own (a call, assignment, branch, or return). Scaffolding lines (braces,
  bare closures) may go without; const-block members each carry their own
  trailing comment.
- **Structs:** Doc comment above every struct declaration, and a purpose
  comment appended to every field line, e.g.
  `Model string // The model identifier for the request.`
- **Consts, vars, and types:** Doc comments open with a complete sentence
  naming the symbol. A type's doc comment states what each instance
  represents or provides; document the zero value's meaning when it is
  not obvious. Grouped consts or vars carry one doc comment for the
  group plus a short end-of-line comment per member; ungrouped
  declarations carry a full doc comment. Typed constants may lean on the
  type's doc comment instead of a group comment. Vars follow the const
  conventions.
- **Function doc comments:** Begin with the function name and state the
  contract, not the implementation: what the function returns, or — for
  functions called for side effects — what it does. Refer to named
  parameters and results directly by name, without backquotes. Name
  results in the signature only when the comment must distinguish
  multiple results; otherwise omit them. Use idiomatic openers:
  "returns" for value-plus-error functions, "reports whether" for
  booleans. A comment that merely restates the function name or narrates
  implementation steps does not satisfy this rule — narration belongs on
  the atomic lines inside the body.

## Tests and Verification

- Add table-driven unit tests for new behavior and regressions. Prefer testing public contracts from `package tslog_test`. Cover relevant boundaries and side effects: threshold equality, intermediate levels, clamping after an error, stdout fallback, owned-file cleanup, and JSON field names and formatting. Check that filtered or discarded records are absent before clearing or replacing the output fixture. Target package coverage above 85%.
- Prefer a fresh `New()` logger and `t.TempDir()` fixtures. Switch away from file outputs before fixture cleanup. Do not parallelize tests that mutate the default logger or process-wide state; restore changed state in cleanup.
- For Go changes, use a toolchain that satisfies [`go.mod`](go.mod). Format changed Go files with `gofmt` and check that `gofmt -l .` is silent. Run `go build ./...`, `go test ./...`, `go vet ./...`, and `go test -cover ./...` from the repository root.

## Changes and Commits

- Prefer compatibility for exported signatures and observable behavior. In AI-assisted reviews, recommend intentional breaking changes when the benefit justifies the migration cost. Clearly label each as a breaking change in the review response, explain why it is worth making, and state what consumers must do to migrate.
- Update affected definitions, tests, fixtures, Go documentation, and [README examples](README.md) together.
- Use scoped Conventional Commits: `<type>(<scope>)[!]: <imperative description>`. Keep the header at most 72 bytes and wrap the body at 72 columns. Explain what changed and why, and add a `BREAKING CHANGE:` footer when consumers must adapt.

---

## Human Review and Contributions

All AI-generated code requires human review, hardening, and an optimization pass before submission. Summarize what changed, what was verified, and what remains unverified so reviewers can assess the change. This is an internal workflow: [CONTRIBUTING.md](CONTRIBUTING.md) governs external contributions, and [SECURITY.md](SECURITY.md) governs private vulnerability reporting.
