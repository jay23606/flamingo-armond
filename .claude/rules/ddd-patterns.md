---
paths:
  - "backend/**"
---

# DDD patterns

- Validate value objects at boundaries and document zero values. Preserve missing, cleared and supplied values in patches.
- Define narrow interfaces at the consumer. Keep aggregate invariants in domain methods.
- Return the same not-found outcome for missing and hidden resources where existence is private.
- Keep client-managed collections out of mutation responses.
