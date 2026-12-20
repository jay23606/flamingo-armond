---
paths:
  - "backend/**"
  - "frontend/**"
---

# Comments

- Treat code as the only source of truth. Comment only what the code cannot express: why a non-obvious choice was made, an external constraint, or a link to an issue or specification.
- Never restate names, behaviour, parameters, return values, defaults or callers. Never add section dividers or doc comments that paraphrase a signature.
- Keep a comment to one line. Use more lines only when the reason does not fit in one.
- Keep tool directives such as `//go:embed`, `biome-ignore` and `@vitest-environment`.
- When unsure whether a comment qualifies, leave it out.
- Files with a `Code generated` header, SQL and GraphQL schema descriptions are exempt.
