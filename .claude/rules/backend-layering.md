---
paths:
  - "backend/**"
---

# Backend layering

- Follow [the dependency graph](../../backend/.go-arch-lint.yml). Keep domain independent of outer layers and restrict domain services to domain dependencies.
- Add matching `components` and `deps` entries in `backend/.go-arch-lint.yml` for every new backend package.
- Usecases may import infrastructure through narrow consumer-defined interfaces. Never import presentation or `gqlerr` into usecases.
- Infrastructure must not import usecases or presentation.
- Restrict `gqlerr` to presentation and the server composition root. Declare each allowed dependency explicitly.
- Keep seed and schema-lint commands independent of transport. Reserve common components for generated packages.
