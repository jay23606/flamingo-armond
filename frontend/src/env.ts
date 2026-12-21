import { createEnv } from "@t3-oss/env-nextjs";
import { z } from "zod";

export const env = createEnv({
  server: {
    BACKEND_URL: z.string().url(),
    // Without a key, the gate must check the backend because it cannot authenticate the cookie.
    ONBOARDING_GATE_SECRET: z.string().min(32).optional(),
  },
  client: {
    NEXT_PUBLIC_SUPABASE_URL: z.string().url(),
    NEXT_PUBLIC_SUPABASE_ANON_KEY: z.string().min(20),
    NEXT_PUBLIC_SITE_URL: z.string().url().default("http://localhost:3000"),
  },
  runtimeEnv: {
    BACKEND_URL: process.env.BACKEND_URL,
    ONBOARDING_GATE_SECRET: process.env.ONBOARDING_GATE_SECRET,
    NEXT_PUBLIC_SUPABASE_URL: process.env.NEXT_PUBLIC_SUPABASE_URL,
    NEXT_PUBLIC_SUPABASE_ANON_KEY: process.env.NEXT_PUBLIC_SUPABASE_ANON_KEY,
    NEXT_PUBLIC_SITE_URL:
      // Use || because emptyStringAsUndefined runs after the Preview fallback.
      process.env.NEXT_PUBLIC_SITE_URL ||
      (process.env.VERCEL_ENV === "preview" && process.env.VERCEL_URL
        ? `https://${process.env.VERCEL_URL}`
        : undefined),
  },
  emptyStringAsUndefined: true,
});

// The localhost default would leak into production robots.txt, sitemap.xml and Open Graph URLs.
if (
  process.env.NODE_ENV === "production" &&
  process.env.VERCEL_ENV === "production" &&
  !process.env.NEXT_PUBLIC_SITE_URL
) {
  throw new Error(
    "NEXT_PUBLIC_SITE_URL is required in production but is unset. Set it with " +
      "`vercel env add NEXT_PUBLIC_SITE_URL production` or in the Vercel " +
      "dashboard -- see docs/deployment.md.",
  );
}
