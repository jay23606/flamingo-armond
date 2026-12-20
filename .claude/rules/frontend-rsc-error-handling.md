---
paths:
  - "frontend/**"
---

# Frontend RSC error handling

- Treat `AuthSessionMissingError` by name and absent claims as anonymous. Keep expected session absence silent.
- Gate protected pages with `requireAuthenticated`. Never re-inline the auth header check.
- Use `app/admin/layout.tsx` as the admin authorization boundary. Treat the shell's `isAdmin` as a UI hint only.
- Fail closed when classifying authentication in middleware. Treat missing or malformed auth status headers as unauthenticated.
- Degrade the root layout and header safely on auth failure. Never throw from the header.
- Disable caching for user-dependent fetches with `revalidate: 0`. Treat missing required response fields as failures.
- Inspect `extensions.code` with `isUnauthenticatedGraphQLError`. Never match message substrings.
- Use `redirectIfAuthError` for page redirects. Send unauthenticated users to `/login` and keep forbidden users in-app.
- Redirect both failures to `/` on admin pages that treat them alike. Show a recovery banner for mid-session client failures.
- Log unexpected errors with a scope prefix before throwing to a page boundary. Redact user input, identity, tokens, raw errors and messages. Log only safe names or codes.
