# Dead context-done branch in pass-through helper — collapse to single return

> Part of the [Go library gotchas](../../../.claude/rules/go-library-gotchas.md) rules.

A helper that returns errors unchanged ("raw pass-through") must not also
inspect the error for context cancellation internally. The two responsibilities
contradict each other: a pass-through helper's contract is to return whatever
it received; adding an internal context-done branch implies it will do something
different for that branch — but it doesn't.

## The antipattern

A role lookup that returns an empty role and the original error in both branches gains nothing from checking cancellation. A reader who sees the check infers "when context is cancelled, the
caller handles it specially" — but no such handling exists. The mismatch costs
attention and trust.

## The fix

Return the original error once and leave all classification to the caller.

## When is context inspection appropriate inside a helper?

Context inspection is only warranted when the helper performs **different
behaviour** based on the error type. In `backend/internal/usecase/context.go`,
`wrapInfraErr` passes cancellation and deadline errors through unchanged so
callers can check their identity. Other infrastructure failures receive context
before they propagate or enter a retry policy.

## Self-check

Before adding a context-done check inside a helper, complete this sentence:
"If the error is a context error, this helper will ___; otherwise it will ___."
If the two blanks are identical, the check is dead code — remove it.
