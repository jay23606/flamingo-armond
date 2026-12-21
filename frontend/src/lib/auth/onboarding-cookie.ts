// The hint avoids a backend round trip on every navigation. Binding the MAC to `sub` prevents account-to-account reuse.

// The `fa-` prefix avoids collisions with Supabase's `sb-` cookies.
export const ONBOARDING_COOKIE_NAME = "fa-onboarded";

// Expiry limits how long a valid cookie can hide a display name cleared by a direct database edit.
export const ONBOARDING_COOKIE_TTL_SECONDS = 60 * 60;

const FORMAT_VERSION = "v1";

const keyCache = new Map<string, Promise<CryptoKey>>();

function hmacKey(secret: string): Promise<CryptoKey> {
  const cached = keyCache.get(secret);
  if (cached !== undefined) return cached;
  const key = crypto.subtle.importKey(
    "raw",
    new TextEncoder().encode(secret),
    { name: "HMAC", hash: "SHA-256" },
    false,
    ["sign"],
  );
  keyCache.set(secret, key);
  return key;
}

async function computeMac(secret: string, sub: string, expSeconds: number): Promise<string> {
  const key = await hmacKey(secret);
  const payload = `${FORMAT_VERSION}:${sub}:${expSeconds}`;
  const signature = await crypto.subtle.sign("HMAC", key, new TextEncoder().encode(payload));
  return Buffer.from(signature).toString("base64url");
}

// An early-exit comparison would leak the recomputed MAC one character at a time to a caller timing the middleware.
function timingSafeEqual(a: string, b: string): boolean {
  if (a.length !== b.length) return false;
  let diff = 0;
  for (let i = 0; i < a.length; i++) {
    diff |= a.charCodeAt(i) ^ b.charCodeAt(i);
  }
  return diff === 0;
}

export async function signOnboardingCookie(
  secret: string,
  sub: string,
  nowMs: number = Date.now(),
): Promise<string> {
  const exp = Math.floor(nowMs / 1000) + ONBOARDING_COOKIE_TTL_SECONDS;
  return `${FORMAT_VERSION}.${exp}.${await computeMac(secret, sub, exp)}`;
}

export async function verifyOnboardingCookie(
  value: string | undefined,
  secret: string,
  sub: string,
  nowMs: number = Date.now(),
): Promise<boolean> {
  if (value === undefined || value === "" || sub === "") return false;

  const parts = value.split(".");
  if (parts.length !== 3) return false;
  const [version, expRaw, mac] = parts;
  if (version !== FORMAT_VERSION || expRaw === undefined || mac === undefined) return false;
  if (!/^\d+$/.test(expRaw)) return false;

  const exp = Number(expRaw);
  const nowSeconds = Math.floor(nowMs / 1000);
  // Shortening the TTL must immediately invalidate cookies that exceed the new window.
  if (exp <= nowSeconds || exp > nowSeconds + ONBOARDING_COOKIE_TTL_SECONDS) return false;

  return timingSafeEqual(mac, await computeMac(secret, sub, exp));
}
