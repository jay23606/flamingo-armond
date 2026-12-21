"use client";

import { useTranslations } from "next-intl";
import { useEffect } from "react";
import { BrandSplash } from "@/components/pwa/brand-splash";

type RootErrorProps = {
  error: Error & { digest?: string };
  reset: () => void;
};

export default function RootError({ error, reset }: RootErrorProps) {
  const t = useTranslations("RootError");

  useEffect(() => {
    // Error messages may contain user input. The digest identifies the full server log entry.
    console.error("[error]", { name: error.name, digest: error.digest });
  }, [error]);

  return (
    <BrandSplash spin={false}>
      <div className="space-y-2">
        <h1 className="text-xl font-semibold tracking-tight">{t("heading")}</h1>
        <p className="mx-auto max-w-xs text-sm text-white/90">{t("message")}</p>
      </div>
      <button
        type="button"
        onClick={reset}
        className="rounded-lg bg-white px-8 py-3 text-sm font-medium text-brand-primary transition-colors hover:bg-white/90 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-white focus-visible:ring-offset-2 focus-visible:ring-offset-brand-primary"
      >
        {t("retry")}
      </button>
    </BrandSplash>
  );
}
