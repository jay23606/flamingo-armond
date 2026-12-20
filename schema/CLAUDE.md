# GraphQL schema

- After editing `schema/*.graphql`, run `make codegen` and `pnpm lint:schema` at the root, then `go run ./cmd/schema-lint` from `backend/`.
- Keep both clients in sync. Never hand-edit generated output.
