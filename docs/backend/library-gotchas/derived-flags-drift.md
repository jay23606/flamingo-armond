# Derived flags drift; read the source of truth instead

> Part of the [Go library gotchas](../../../.claude/rules/go-library-gotchas.md) rules.

A field that mirrors a property already derivable from another field on the same struct introduces two states the type system does not enforce to agree. Any future constructor variant, copy, or mutation path that updates one and forgets the other yields a struct whose hot-path branch disagrees with its own data.

If a filter is enabled whenever its item map is nonempty, check the map length on read. A separate enabled flag would require every constructor and mutation to maintain it.

Prefer recomputation unless profiling shows the read is hot enough to matter. For middleware factories or constructors that run once per process (not per request), the cost is rounding-error and not worth the drift risk.
