import { BookOpen, ChartColumn, Library, LibraryBig, ShieldCheck, User, Users } from "lucide-react";
import type { ComponentType } from "react";

export type AdminNavItem = {
  href: "/admin/users" | "/admin/roles" | "/admin/masters";
  labelKey: "users" | "roles" | "masters";
  icon: ComponentType<{ className?: string }>;
};

export const ADMIN_NAV_ITEMS: readonly AdminNavItem[] = [
  { href: "/admin/users", labelKey: "users", icon: Users },
  { href: "/admin/roles", labelKey: "roles", icon: ShieldCheck },
  { href: "/admin/masters", labelKey: "masters", icon: Library },
] as const;

export type CoreNavItem = {
  href: "/cardgroups" | "/catalog" | "/stats";
  labelKey: "cardgroups" | "catalog" | "progress";
  icon: ComponentType<{ className?: string }>;
};

export const CORE_NAV_ITEMS: readonly CoreNavItem[] = [
  { href: "/cardgroups", labelKey: "cardgroups", icon: BookOpen },
  { href: "/catalog", labelKey: "catalog", icon: LibraryBig },
  { href: "/stats", labelKey: "progress", icon: ChartColumn },
] as const;

export type FooterNavItem = {
  href: "/profile";
  labelKey: "profile";
  icon: ComponentType<{ className?: string }>;
};

export const FOOTER_NAV_ITEMS: readonly FooterNavItem[] = [
  { href: "/profile", labelKey: "profile", icon: User },
] as const;

export type ActiveItem = "cardgroups" | "catalog" | "progress" | null;

export function matchesRoute(pathname: string, route: string): boolean {
  return pathname === route || pathname.startsWith(`${route}/`);
}

// Use an allowlist so future top-level routes do not silently match an existing nav item.
export function resolveActiveItem(pathname: string): ActiveItem {
  if (
    pathname === "/cardgroups" ||
    pathname.startsWith("/cardgroups/") ||
    pathname.startsWith("/cards/") ||
    pathname.startsWith("/learn/")
  ) {
    return "cardgroups";
  }
  if (matchesRoute(pathname, "/catalog")) {
    return "catalog";
  }
  if (matchesRoute(pathname, "/stats")) {
    return "progress";
  }
  return null;
}
