"use client";

import { useEffect } from "react";

// Cache-first delivery assumes immutable chunk URLs. Turbopack reuses them
// in development, so stale chunks can cause hydration mismatches.
export function SwRegister() {
  useEffect(() => {
    if (!("serviceWorker" in navigator)) return;

    if (process.env.NODE_ENV !== "production") {
      navigator.serviceWorker
        .getRegistrations()
        .then((registrations) => {
          for (const registration of registrations) registration.unregister();
        })
        .catch((err) => {
          console.warn("[pwa] service worker cleanup failed:", err);
        });
      return;
    }

    if (window.isSecureContext) {
      navigator.serviceWorker.register("/sw.js").catch((err) => {
        console.warn("[pwa] service worker registration failed:", err);
      });
    }
  }, []);

  return null;
}
