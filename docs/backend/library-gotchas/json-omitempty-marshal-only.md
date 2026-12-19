# `json:",omitempty"` controls marshal output, never the decode path

> Part of the [Go library gotchas](../../../.claude/rules/go-library-gotchas.md) rules.

`omitempty` is a *marshal-side* directive: it tells `encoding/json.Marshal` to skip the field when its value is the zero value. It does **not** affect `Unmarshal`. A missing boolean claim in a fresh destination leaves the field false without a decoding error, regardless of the tag. Rely on this only for a deliberate default-deny decision.

If the design requires distinguishing "claim absent" from "claim present and false", use `*bool` instead and check for nil. Either choice is fine; what is **not** fine is assuming `omitempty` does anything for the receiving direction. Default-deny on an absent claim also means a gate keyed on a claim the issuer never sends is silently always closed; confirm the issuer actually emits the claim (for example, Supabase access tokens carry no top-level `email_verified`) before building a gate on it.
