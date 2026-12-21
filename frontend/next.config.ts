import type { NextConfig } from "next";
import createNextIntlPlugin from "next-intl/plugin";

// Next loads this config before src/env.ts is available.
// Production deployments must set BACKEND_URL to avoid routing requests to localhost.
const backendUrl = process.env.BACKEND_URL ?? "http://localhost:1323";

const htmlSecurityHeaders = [
  {
    key: "Strict-Transport-Security",
    // Preload and subdomain coverage require confirmation that the deployment scope is safe.
    value: "max-age=31536000",
  },
  { key: "Referrer-Policy", value: "strict-origin-when-cross-origin" },
  {
    key: "Permissions-Policy",
    value: "camera=(), geolocation=(), microphone=(), payment=(), usb=()",
  },
  { key: "X-Content-Type-Options", value: "nosniff" },
  { key: "X-Frame-Options", value: "DENY" },
  {
    key: "Reporting-Endpoints",
    value: 'csp-endpoint="/api/csp-report"',
  },
];

const nextConfig: NextConfig = {
  reactStrictMode: true,
  // Google OAuth requires 127.0.0.1 locally, where Next 16 blocks HMR by default (see docs/dev-setup.md).
  allowedDevOrigins: ["127.0.0.1"],
  async rewrites() {
    return [
      {
        source: "/api/graphql",
        destination: `${backendUrl}/query`,
      },
    ];
  },
  // Browsers need fresh sw.js bytes to detect service worker updates.
  async headers() {
    return [
      {
        source: "/((?!api/|_next/|sw\\.js$|offline\\.html$|.*\\.).*)",
        headers: htmlSecurityHeaders,
      },
      {
        source: "/offline.html",
        headers: [
          ...htmlSecurityHeaders,
          {
            key: "Content-Security-Policy",
            value:
              "default-src 'none'; script-src 'none'; style-src 'unsafe-inline'; img-src 'self'; base-uri 'none'; form-action 'none'",
          },
        ],
      },
      {
        source: "/sw.js",
        headers: [
          { key: "Content-Type", value: "application/javascript; charset=utf-8" },
          { key: "Cache-Control", value: "no-cache, no-store, must-revalidate" },
          { key: "X-Content-Type-Options", value: "nosniff" },
        ],
      },
    ];
  },
};

const withNextIntl = createNextIntlPlugin();

export default withNextIntl(nextConfig);
