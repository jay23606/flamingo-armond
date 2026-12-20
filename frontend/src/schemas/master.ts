import { z } from "zod";
import { hasVisibleText, isStorableText, trimLikeGo } from "./go-text";
import { graphemeCount } from "./grapheme";
import { CARDGROUP_NAME_MAX, DESCRIPTION_MAX } from "./limits";

// TanStack Form requires a Standard Schema with string input for this field.
export const masterNameSchema = z
  .string()
  .transform(trimLikeGo)
  .refine(hasVisibleText, { message: "name is required" })
  .refine(isStorableText, { message: "name contains a character that cannot be saved" })
  .refine((s) => graphemeCount(s) <= CARDGROUP_NAME_MAX, {
    message: `name must be at most ${CARDGROUP_NAME_MAX} characters`,
  });

export const masterDescriptionSchema = z
  .string()
  .transform(trimLikeGo)
  .refine(isStorableText, { message: "description contains a character that cannot be saved" })
  .refine((s) => graphemeCount(s) <= DESCRIPTION_MAX, {
    message: `description must be at most ${DESCRIPTION_MAX} characters`,
  });

// Number() also accepts hexadecimal, scientific notation and leading plus signs.
// PostgreSQL integer is 32-bit, but Go accepts 64-bit values that can cause server errors.
const SORT_ORDER_MIN = -2147483648;
const SORT_ORDER_MAX = 2147483647;

export const masterSortOrderSchema = z.string().refine(
  (s) => {
    const trimmed = trimLikeGo(s);
    if (trimmed === "") return true;
    if (!/^-?\d+$/.test(trimmed)) return false;
    const n = Number(trimmed);
    return n >= SORT_ORDER_MIN && n <= SORT_ORDER_MAX;
  },
  { message: `sort order must be a whole number between ${SORT_ORDER_MIN} and ${SORT_ORDER_MAX}` },
);
