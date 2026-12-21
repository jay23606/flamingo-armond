"use client";

import { useSyncExternalStore } from "react";

// `navigator.onLine` can be true on captive portals and routeless LANs.
// Server and initial hydrated client renders must agree.
function subscribe(callback: () => void): () => void {
  window.addEventListener("online", callback);
  window.addEventListener("offline", callback);
  return () => {
    window.removeEventListener("online", callback);
    window.removeEventListener("offline", callback);
  };
}

function getSnapshot(): boolean {
  return window.navigator.onLine === false;
}

function getServerSnapshot(): boolean {
  return false;
}

export function useIsOffline(): boolean {
  return useSyncExternalStore(subscribe, getSnapshot, getServerSnapshot);
}
