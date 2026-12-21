import { z } from "zod";
import { toLowerLikeGo, trimLikeGo } from "./go-text";
import { graphemeCount } from "./grapheme";
import { ROLE_NAME_MAX } from "./limits";

// For allowed ASCII characters, grapheme counts match the server's byte counts.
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

// The server applies ParseRoleName to both creation and updates.
export const roleSchema = z.object({
  name: roleNameSchema,
});
