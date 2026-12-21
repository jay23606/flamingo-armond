import type { Metadata } from "next";
import { requireAuthenticated } from "@/lib/supabase/auth-status";
import { AdminMastersClient } from "./admin-masters-client";

export const metadata: Metadata = {
  title: "Masters",
  robots: { index: false, follow: false },
};

export default async function AdminMastersPage() {
  // The admin layout is the primary gate. This extra check covers stale sessions.
  await requireAuthenticated("/");

  return <AdminMastersClient />;
}
