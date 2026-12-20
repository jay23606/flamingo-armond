# Logging: `LogError` / `LogWarn` helpers

> Part of the [error wrapping convention](../../../.claude/rules/error-wrapping.md) rules.

All error sites that produce a structured log entry must attach the eris chain as the `error_chain` attribute using `eris.ToJSON` with stack information. The `LogError` and `LogWarn` helpers in `backend/internal/logging/error.go` do this, so ERROR and WARN sites share one shape. Both:

- attach `error_chain` automatically,
- emit at the obvious level (`slog.LevelError` / `slog.LevelWarn`),
- are a no-op when the error is nil.

Use `LogWarn` for any non-ERROR site that needs the `error_chain` attribute; do not hand-roll `slog.Warn` calls.

When a wrapper already forwards to a variadic helper (e.g. `logging.LogError`), expose the variadic slot at the wrapper rather than minting a sibling function. `gqlerr.Internal` follows this shape: existing two-arg call sites keep compiling unchanged, and new sites can attach structured triage context (e.g. a cardgroup ID) to the log line without a name-change cascade. The extra attrs appear only in the ERROR log — the wire response is always the same generic `INTERNAL` envelope.

### Don't pass `context.Background()` to context-aware loggers

`slog.Default()` is wired via `NewContextHandler` to extract `request_id` from the
context. Package-level `slog.Warn` and `slog.Error` use a background context and lose request correlation. Pass the incoming context to `slog.WarnContext` or the corresponding context-aware method in resolvers, usecases and request helpers. A background context
is acceptable only in process-level startup or shutdown paths where no request context
exists (e.g. `main()` before the HTTP server starts).

Today's call sites:

1. **`gqlerr.Internal`** — every internal-server error returned through GraphQL (uses `LogError`, ERROR level).
2. **`main` in `backend/cmd/server/main.go`** — terminal error before process exit (uses `LogError`, ERROR level).
3. **`gqlerr.Cancelled`** — client cancellation / server timeout returned through GraphQL (uses `LogWarn`, WARN level).
4. **`reject` in `backend/internal/auth/middleware.go`** — token-rejection log (uses `LogWarn`, WARN level).

### Usecase-layer logger dependency injection

Production code under `backend/internal/usecase/` MUST log through an injected `logger` field — never via the bare package-level `slog.Warn` / `slog.WarnContext` / `slog.Info` / `slog.InfoContext` / `slog.Error` / `slog.ErrorContext` / `slog.Default()` / `slog.LogAttrs` calls. A usecase that logs carries a `logger` field set via its constructor, which panics if the logger is nil (matches the [`constructor-panics-for-non-empty-config`](../library-gotchas/constructor-panics-for-non-empty-config.md) rule); a usecase that does not log takes no logger at all — an unused dependency hides the wiring bug the nil check exists to catch. The composition root in `cmd/server/main.go` passes the application's `*slog.Logger` as the trailing positional argument to each logging usecase's constructor.

The `gqlerr.Internal` / `gqlerr.Cancelled` constructors in `backend/internal/gqlerr/` are deliberately exempt — the transport layer is the correct seam for the process-default logger because it has no upstream caller to inject from. Usecase code does not have that excuse.

Acceptance check (run from the repo root):

```bash
grep -rnE 'slog\.(Default|SetDefault|Warn|WarnContext|Info|InfoContext|Error|ErrorContext|LogAttrs)\(' \
    backend/internal/usecase/ --include='*.go' | grep -v '_test.go'
```

Expected: empty. Any match is a regression.
