# Resolve a connection edge by `node.id`, never by `edge.cursor`

> Part of the [pagination rules](../../.claude/rules/pagination.md) (§ "Frontend cache patterns").
> Closely related to the [cursor-opaqueness invariant](../../.claude/rules/pagination.md#why-relay-connection-not-offsetlimit)
> and [cursor encoding](cursor-encoding.md).

## Why

A Relay-style `Connection` edge carries two distinct identifiers, and they are
**not interchangeable**:

- `edge.node.id` — the entity's stable primary key (`"01J…"`). This is what the
  rest of the app uses to address the entity (open its editor, delete it, read
  it from the normalized cache as `<Type>:<id>`).
- `edge.cursor` — an **opaque pagination handle**. The backend emits either
  `"v1:" + base64(id)` or, on the connections whose ordering column is mutable,
  `"v2:" + base64(json)` (see [cursor-encoding.md](cursor-encoding.md)).
  Cursor opaqueness is a deliberate Relay invariant: clients treat the cursor as
  a black box and pass it back unchanged via `after`. The server may
  change the encoding at any time without breaking clients.

Because the cursor is an opaque envelope (`"v1:base64(id)"`, or `"v2:base64(json)"`
on the mutable-key connections) and never the raw id, **any client code that
matches an entity by comparing a raw id against `edge.cursor` always misses**.
The two failure shapes:

1. **Edit-target resolution.** `edges.find((e) => e.cursor === editId)` returns
   `undefined` for every edge when `editId` is a raw node id → the editor panel
   renders its not-found state (`"Master not found."`) for *every* row.
2. **Cache-`modify` delete filter.** `conn.edges.filter((edge) => edge.cursor !== id)`
   never removes anything → the deleted edge lingers in the connection and the
   row stays on screen until a full refetch.

Both bugs are silent: the code compiles, the types line up (`string === string`),
and the happy path of *loading* the list works — only the *identity match* fails.

## What

Match the edit target by node ID only when an edit ID is present. On deletion,
`removeConnectionEdgeAcrossVariants` in `frontend/src/lib/apollo/connection-cache.ts`
leaves variants unchanged if edges are missing or no ID matches. When an edge
is removed, decrement the total once and clamp it at zero.

The two sites read the id differently because they operate on different
representations of the same edge:

- The **render path** sees a plain node in live query results and reads `edge.node.id` directly.
- The **cache path** (`cache.modify`) sees the *normalized* store, where
  `edge.node` is an Apollo `Reference` (a pointer into the entity table) — the
  id is read with `readField<string>("id", edge.node)`.

## How to apply

1. Never compare a raw entity id against `edge.cursor`. Use `edge.node.id` in
   render-path code and `readField<string>("id", edge.node)` inside
   `cache.modify`.
2. **Keep the regression-test fixture faithful: the mock edge's `cursor` MUST be
   the opaque encoded value, not the raw id.** A fixture that sets
   `cursor: master.id` lets a (wrong) cursor-based match pass and masks exactly
   the bug this rule prevents. Emit an opaque, prefixed value in the test — the
   `"v1:" + base64(id)` shape is the simplest faithful stand-in and works for a
   `v2:` connection too, because what makes the regression detectable is only
   that the cursor differs from the raw id.

   See `encodeCursor` in `frontend/src/app/admin/masters/admin-masters-client.test.tsx`.
   Use opaque fixtures in broad page tests too. Test that editing opens the
   intended entity and deletion removes its row. A raw-id fixture hides both
   failures even when the list itself loads correctly.

## See also

- [Cursor encoding](cursor-encoding.md) — the opaque `v1:` / `v2:` envelopes this rule depends on.
- [`.claude/rules/pagination.md` § "Frontend cache patterns"](../../.claude/rules/pagination.md#frontend-cache-patterns) — the Connection create/delete/update bullets.
