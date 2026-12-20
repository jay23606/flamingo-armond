import { z } from "zod";
import { toLowerLikeGo, trimLikeGo } from "./go-text";
import { graphemeCount } from "./grapheme";
import { ROLE_NAME_MAX } from "./limits";

// Mirrors the backend `ParseRoleName` rules in backend/internal/domain/role_name.go:
// Check the trimmed name against the ASCII character set before lowercasing.
// For allowed characters, the grapheme count equals the server's byte count.
const roleNameSchema = z
  .string()
  .transform(trimLikeGo)
  .refine((s) => graphemeCount(s) >= 1, { message: "name is required" })
  .refine((s) => graphemeCount(s) <= ROLE_NAME_MAX, {
    message: `name must be at most ${ROLE_NAME_MAX} characters`,
  })
  .refine((s) => /^[A-Za-z0-9_-]+$/.test(s), {
    message: "name must contain only lowercase letters, digits, '_' or '-'",
  })
  .transform(toLowerLikeGo);

// Single object schema serves both create and edit flows: the rules are
// identical (the server applies the same `ParseRoleName` for createRole
// and updateRole), so a parallel "update" schema would be a duplicate.
export const roleSchema = z.object({
  name: roleNameSchema,
});
