---
paths:
  - "frontend/**"
---

# Frontend TypeScript conventions

- Use generated GraphQL types. Represent mutually exclusive outcomes with discriminated unions and narrow by explicit allowed values.
- Use required nullable properties when callers must supply a value or explicitly clear it.
