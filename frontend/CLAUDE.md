# Frontend

- Use pnpm from the repository root. Follow [layer dependencies](../.claude/rules/frontend-layering.md).
- Run `pnpm --filter frontend codegen`, `pnpm --filter frontend lint` and `pnpm --filter frontend typecheck`.
- Run `pnpm --filter frontend test`, `pnpm --filter frontend build` and [E2E tests](../docs/e2e.md) with `pnpm --filter frontend test:e2e`.
