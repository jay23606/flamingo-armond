"use client";

import { useEffect } from "react";
import { Button } from "@/components/ui/button";

type GlobalErrorProps = {
  error: Error & { digest?: string };
  reset: () => void;
};

// Next.js replaces the root layout on failure, so this boundary needs its own <html> and <body>.
export default function GlobalError({ error, reset }: GlobalErrorProps) {
  useEffect(() => {
    console.error("[global-error]", {
      message: error.message,
      digest: error.digest,
    });
  }, [error]);

  // Replacing the root layout removes NextIntlClientProvider, so useTranslations is unavailable.
  const lang =
    typeof document !== "undefined" &&
    document.cookie
      .split("; ")
      .find((c) => c.startsWith("NEXT_LOCALE="))
      ?.split("=")[1] === "ja"
      ? "ja"
      : "en";

  return (
    <html lang={lang}>
      <body>
        <main className="flex min-h-dvh w-full flex-col items-center justify-center gap-6 p-8 text-center">
          <div className="space-y-2">
            <h1 className="text-2xl font-semibold tracking-tight">Something went wrong</h1>
            <p className="mx-auto max-w-md text-sm text-muted-foreground">
              An unexpected error occurred. Please try again or return to the home page.
            </p>
          </div>
          <div className="flex gap-3">
            <Button onClick={reset} variant="outline">
              Try again
            </Button>
            <Button asChild variant="brand">
              <a href="/">Go to home</a>
            </Button>
          </div>
        </main>
      </body>
    </html>
  );
}
