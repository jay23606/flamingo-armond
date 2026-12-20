---
paths:
  - "backend/**"
---

# Go library gotchas (backend)

- Propagate `uuid.NewV7` failures. Never substitute a different UUID version.
- Use `*echo.Context` in Echo v5 handlers. Restrict JWT algorithms with `WithValidMethods`.
- Guard empty slices before GORM IN queries or deletes.
- Use the `tx` handle for all reads and writes in transactional read-modify-write operations. Never use the repository's `db` handle within them.
- Escape `%`, `_` and backslash in user input for `LIKE` and `ILIKE` patterns.
- Write files containing personal data with mode `0o600`.
- Never run tests that change the global slog logger in parallel. Restore it during cleanup.
