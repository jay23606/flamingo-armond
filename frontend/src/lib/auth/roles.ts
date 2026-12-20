// Keep these names in sync with backend/internal/domain/role.go, which prohibits renaming or deleting system roles.
export const ADMIN_ROLE_NAME = "admin" as const;
export const GENERAL_ROLE_NAME = "general" as const;
const SYSTEM_ROLE_NAMES: ReadonlySet<string> = new Set([ADMIN_ROLE_NAME, GENERAL_ROLE_NAME]);

export function isSystemRoleName(name: string): boolean {
  return SYSTEM_ROLE_NAMES.has(name);
}
