# Backend

- Follow [layer dependencies](../.claude/rules/backend-layering.md) and [error handling](../.claude/rules/error-wrapping.md).
- Never edit an applied migration. Add a new version and verify its postconditions.
- From `backend/`, run `go tool gqlgen generate` before `go vet ./...` and `go build ./...`.
- Run `go test -v -race -covermode=atomic -coverprofile=coverage.out ./...` and `go tool go-arch-lint check --project-path .`.
- Cover usecase and loader error translation in the [resolver error tables](graph/resolver/error_translation_test.go). Test input mapping and union variants per operation and visibility per field. Keep authorization, validation and database error classification in usecase tests.

## API security

- Authenticate only with the `Authorization: Bearer` header; the server must never read a cookie or other browser-attached credential.
- Add no CORS unless it uses an explicit origin allowlist; never reflect the request `Origin`, and never combine a wildcard origin with credentials.
- If a cookie credential is ever added, CSRF defences are mandatory first: `SameSite` on the cookie plus an anti-CSRF token or an `Origin` / `Sec-Fetch-Site` check on every state-changing route.
- Never register `transport.GET` or any form transport for mutation-capable operations.
- Only `User.roles` and `User.lastSignInAt` call `requireSelfOrAdmin`; `User.lastViewedCardgroup`, `User.learnDisplayMode` and `User.newCardRatio` have no caller check. A resolver that returns a `User` other than the caller must gate itself, or guard those three fields first.

## Migrations

- Wrap each migration file in an explicit `BEGIN; ... COMMIT;`; do not rely on the golang-migrate pgx/v5 driver to do it.
- Put `SECURITY DEFINER` helpers in the `private` schema with a pinned `search_path` and restricted grants; pin `search_path` on trigger functions too.
- Add a sub-test to `backend/internal/database/rls_test.go` for every new RLS policy.
