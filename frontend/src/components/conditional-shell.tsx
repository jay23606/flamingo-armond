"use client";

import { usePathname } from "next/navigation";
import type { ReactNode } from "react";
import { AppShell } from "@/components/nav/app-shell";
import { Toaster } from "@/components/ui/sonner";
import { AppleInstallHint } from "./pwa/apple-install-hint";

// Keep the root redirect bare to avoid flashing the navigation rail before onboarding.
// Unknown paths render the 404 at the requested pathname, so allowlisting avoids exposing navigation before onboarding.
// A 404 under a content prefix keeps navigation available as an escape hatch.
const SHELL_ROUTE_PREFIXES = [
  "/admin",
  "/cardgroups",
  "/cards",
  "/catalog",
  "/learn",
  "/profile",
  "/stats",
] as const;

function isShellRoute(pathname: string): boolean {
  return SHELL_ROUTE_PREFIXES.some(
    (prefix) => pathname === prefix || pathname.startsWith(`${prefix}/`),
  );
}

interface ConditionalShellProps {
  user: { email: string | null } | null;
  // UI hint only. Admin authorization is enforced by app/admin/layout.tsx.
  isAdmin: boolean;
  children: ReactNode;
}

// The root server layout does not re-render on soft navigations, so the shell decision must track the client pathname.
export function ConditionalShell({ user, isAdmin, children }: ConditionalShellProps) {
  const pathname = usePathname();

  if (!isShellRoute(pathname)) {
    return <>{children}</>;
  }

  return (
    <>
      <AppShell user={user} isAdmin={isAdmin}>
        {children}
        <Toaster />
      </AppShell>
      {/* AppleInstallHint requires NextIntlClientProvider for translations and must avoid covering sign-in or onboarding screens. */}
      <AppleInstallHint />
    </>
  );
}
