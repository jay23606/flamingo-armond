import { getTranslations } from "next-intl/server";

import { BrandSplash } from "@/components/pwa/brand-splash";

// A backend cold start can leave the PWA blank for tens of seconds after the splash screen.
export default async function Loading() {
  const t = await getTranslations("Common");
  return (
    <BrandSplash label={t("loading")}>
      <p className="text-sm opacity-80">{t("loading")}</p>
    </BrandSplash>
  );
}
