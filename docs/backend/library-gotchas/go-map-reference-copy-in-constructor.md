# Go `map` is a reference type — copy in the constructor when accepting one

> Part of the [Go library gotchas](../../../.claude/rules/go-library-gotchas.md) rules.

A constructor that stashes a caller-supplied `map` directly leaves the invariant under the caller's control: any later deletion or insertion mutates the constructed object's internal state without going through any of its methods. This is silent and almost impossible to track down because the receiver has no API surface that names the violation. `slice` has the same property; the fix shape is the same.

For an allowlist, allocate a fresh map sized to the input, copy every key and store only that copy. Later additions and deletions by the caller then affect only the original map.

The copy is `O(n)` once at construction and the receiver's invariants are now tamper-proof. Apply to any constructor whose stored field is a reference type (`map`, `slice`, `chan`) and whose correctness depends on the contents being stable.
