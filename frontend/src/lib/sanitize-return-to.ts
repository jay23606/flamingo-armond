const SENTINEL_ORIGIN = "http://internal.invalid";

// WHATWG URL parsing normalizes tabs, LF/CR, backslashes and dot segments before the origin check.
export function sanitizeReturnTo(value: string | undefined): string | null {
  // Without the leading slash check, "evil.com", "?x" and "#h" resolve as relative references.
  // Repeated query keys can produce a string[] at runtime, which has no startsWith method.
  if (typeof value !== "string" || !value.startsWith("/")) return null;
  let url: URL;
  try {
    url = new URL(value, SENTINEL_ORIGIN);
  } catch {
    return null;
  }
  if (url.origin !== SENTINEL_ORIGIN) return null;
  const path = url.pathname + url.search + url.hash;
  // "/..//evil.com" normalizes to "//evil.com", which would be a protocol-relative URL.
  if (path.startsWith("//") || path.startsWith("/\\")) return null;
  return path;
}
