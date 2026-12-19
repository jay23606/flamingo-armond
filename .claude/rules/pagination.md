---
paths:
  - "backend/**"
  - "frontend/**"
---

# Pagination

- Use Relay connections with edges, pageInfo and totalCount. Deprecate old fields until all consumers migrate.
- Order by the sort field and ID. Use v2 cursors for mutable ordering and validate hydrated cursor scope. Encode once at the resolver boundary.
- Fetch one extra row for hasNextPage. Cap requests at 100 and repository reads at 101. Apply identical filters to counts and pages.
- Seed SSR data synchronously. Match query variables across reads, writes and rollback. Use readQuery and writeQuery for cold caches.
- Match edges by node ID. Update affected counts and restore only removed edges on undo. Omit optimisticResponse for typed-error mutations.
- Let `useConnectionPagination` own the observer. Skip inactive views, guard concurrent fetches with a ref and pause on error until retry.
- Localize fetch errors in the listed entity's namespace.
