---
paths:
  - "backend/**"
---

# Error wrapping convention

- Use eris for new errors and wrapping in `backend/internal` and `backend/cmd`. Never wrap with `fmt.Errorf` and `%w`. Use `errors.New` for identity sentinels.
- Prefix wraps with the package and operation. Use `usecase: <module>:` in usecases. Shared helpers must preserve caller prefixes.
- Pass cancellation and deadline errors through unchanged. Use typed errors and sentinel identity for classification.
- Use `ucerr.ErrUnauthenticated`, `ucerr.NewValidationError` and `ucerr.NewForbiddenError`. Never construct typed errors with struct literals.
- Convert remaining usecase errors through `gqlerr.FromUsecaseError` at the resolver. Keep wire constructors in resolvers and the converter.
- Use result unions for new mutations with typed business failures. Never expand the schema-lint allowlist.
- Log internal failures with structured error chains. Keep personal data out of logs and internal details out of client responses.
