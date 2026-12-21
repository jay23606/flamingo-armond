// scripts/stamp-sw-version.mjs overwrites public/sw.js before dev and production builds.

const SW_VERSION = "__SW_VERSION__";
const PRECACHE = `flamingo-precache-${SW_VERSION}`;
const RUNTIME = "flamingo-runtime";
// One failed fetch aborts cache.addAll, so omit dynamic routes such as the manifest.
const PRECACHE_URLS = ["/offline.html", "/icon-192.png", "/icon-512.png"];

self.addEventListener("install", (event) => {
  event.waitUntil(
    (async () => {
      const cache = await caches.open(PRECACHE);
      await cache.addAll(PRECACHE_URLS);
      await self.skipWaiting();
    })(),
  );
});

self.addEventListener("activate", (event) => {
  event.waitUntil(
    (async () => {
      const names = await caches.keys();
      await Promise.all(
        names
          .filter((name) => name !== PRECACHE && name !== RUNTIME)
          .map((name) => caches.delete(name)),
      );
      await self.clients.claim();
    })(),
  );
});

self.addEventListener("fetch", (event) => {
  const request = event.request;
  const url = new URL(request.url);

  // Caching or replaying mutations is unsafe.
  if (request.method !== "GET") return;

  // Supabase auth and storage requests must bypass the service worker.
  if (url.origin !== self.location.origin) return;

  // Caching GraphQL responses could expose one user's data to another.
  if (url.pathname === "/api/graphql") return;

  // Auth callbacks carry one-time codes and set session cookies.
  if (url.pathname.startsWith("/auth/")) return;

  // A URL like /learn/abc.js can serve private HTML, so navigations must precede asset checks.
  if (request.mode === "navigate") {
    event.respondWith(
      (async () => {
        try {
          return await fetch(request);
        } catch {
          // On first install the precache may be incomplete, and respondWith rejects undefined.
          const offline = await caches.match("/offline.html");
          return (
            offline ??
            new Response("You are offline. Please reload when connected.", {
              status: 503,
              headers: { "Content-Type": "text/plain; charset=utf-8" },
            })
          );
        }
      })(),
    );
    return;
  }

  // Next.js hashes static URLs, while public assets at stable URLs change rarely enough to cache.
  const isStaticAsset =
    url.pathname.startsWith("/_next/static/") ||
    [".png", ".svg", ".ico", ".woff2", ".css", ".js"].some((ext) => url.pathname.endsWith(ext));
  if (isStaticAsset) {
    event.respondWith(
      (async () => {
        const cached = await caches.match(request);
        if (cached) return cached;
        const response = await fetch(request);
        if (response.ok) {
          const cache = await caches.open(RUNTIME);
          // A response body can only be read once.
          cache.put(request, response.clone());
        }
        return response;
      })(),
    );
    return;
  }
});
