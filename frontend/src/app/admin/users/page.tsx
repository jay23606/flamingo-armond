import type { Metadata } from "next";
import { requireAuthenticated } from "@/lib/supabase/auth-status";
import { AdminUsersClient } from "./admin-users-client";

export const metadata: Metadata = {
  title: "Users",
  robots: { index: false, follow: false },
};

export default async function AdminUsersPage() {
  // This extra check provides defense in depth alongside the admin layout.
  await requireAuthenticated("/");

  return <AdminUsersClient />;
}
