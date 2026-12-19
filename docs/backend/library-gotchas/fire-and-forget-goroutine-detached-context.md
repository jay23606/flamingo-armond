# Fire-and-forget goroutine: detach context from request lifecycle

> Part of the [Go library gotchas](../../../.claude/rules/go-library-gotchas.md) rules.

When launching a goroutine from inside an HTTP handler or GraphQL resolver for a side effect that must outlive the request, derive the goroutine's context from `context.Background()` with an explicit `WithTimeout` — never from the request context. The request context is cancelled the moment the handler returns; any in-flight network call inside the goroutine would fail with `context canceled` before it completes.

## Pattern

For a notification, capture the payload, item ID and notifier before starting the goroutine. Inside it, create the detached timeout context and defer cancellation. If delivery fails, log a warning with the item ID and error.

## Why capture before `go func()`

Copying the relevant fields into local variables before the goroutine starts prevents data races. If the receiver (`s`) is later mutated — by a test, a hot-reload, or concurrent use — the goroutine still holds the values that were current at launch time. The Go race detector flags closure captures of struct fields that are written after the goroutine starts; the local-copy idiom eliminates the race at the source.

## Timeout budget

The timeout must be short enough to avoid leaking goroutines under sustained request load, and long enough for the side-effect call to succeed under normal network conditions. A notification might have a 15-second budget. Size the timeout for the specific downstream call; do not reuse this constant across unrelated goroutines.

## Panic policy

An unrecovered panic in a detached goroutine crashes the process. This is intentional — detached goroutines do not have a caller that can handle the panic, so crashing is the safest failure mode. Do not add a blanket `recover()` to the goroutine body. For background on the recover policy applied to third-party-generated code (parsers, etc.) where a blanket recover is used, see [`defer-recover-must-rethrow-runtime-error.md`](defer-recover-must-rethrow-runtime-error.md).
