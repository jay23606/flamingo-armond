# Widening a prop from `string` to `string | ReactNode` breaks string-concatenation fallbacks

> Part of [`docs/frontend/typescript-conventions.md`](../typescript-conventions.md). See the index for related rules.

When a title prop widens from `string` to `React.ReactNode`, existing callers still type-check. Concatenating a React element with a suffix can produce `"[object Object] form"` at runtime.

The resulting computed value is not a useful accessible description, and the bug only surfaces at runtime.

## The fix

Prefer an explicit `description`. Otherwise, check `typeof` before appending “form” to a string title. Use “Form” for a non-string title.

## Why the type-check alone does not catch this

`ReactNode` includes `string` as one of its members. From the TypeScript compiler's perspective, `${title}` is valid when `title: string | ReactNode` because the template literal calls `.toString()` on its operands. The compiler trusts that `.toString()` returns a useful value; it does not know that a React element's `.toString()` produces `"[object Object]"`. The bug is a semantic trap, not a type error.

## Testing

Render `FormSheet` with an element as its title and no explicit description. Assert that the dialog’s accessible description is “Form”.

An assertion against `toHaveAccessibleDescription("[object Object] form")` would catch the broken state, but the test should assert the correct value — if it passes with `"[object Object] form"`, the fallback is still broken.

See `a11yDescription` in `frontend/src/components/ui/form-sheet.tsx` and its fallback test in `frontend/src/components/ui/form-sheet.test.tsx`.
