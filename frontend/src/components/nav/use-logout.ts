"use client";

import { useRouter } from "next/navigation";
import { useCallback } from "react";
import { createSupabaseBrowserClient } from "@/lib/supabase/client";

// Navigate to /login before refreshing to avoid a sign-in link flash on the protected page before its redirect.
export function useLogout() {
  const router = useRouter();

  return useCallback(async () => {
    const supabase = createSupabaseBrowserClient();
    const { error } = await supabase.auth.signOut();
    if (error) {
      console.error("[logout] signOut failed:", error.message);
      return;
    }
    router.replace("/login");
    router.refresh();
  }, [router]);
}
