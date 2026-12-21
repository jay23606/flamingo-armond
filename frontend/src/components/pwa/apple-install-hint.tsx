"use client";

import { useTranslations } from "next-intl";
import { useEffect, useState } from "react";

const DISMISSED_KEY = "pwa-ios-install-hint-dismissed";

// IE and Edge can expose MSStream even when the user agent matches iOS.
function shouldShowHint(): boolean {
  try {
    const ua = navigator.userAgent;
    const isIOS = /iphone|ipad|ipod/i.test(ua) && !(window as { MSStream?: unknown }).MSStream;
    if (!isIOS) return false;

    const isStandaloneMedia = window.matchMedia("(display-mode: standalone)").matches;
    const isStandaloneNavigator = (navigator as { standalone?: boolean }).standalone === true;
    if (isStandaloneMedia || isStandaloneNavigator) return false;

    const dismissed = localStorage.getItem(DISMISSED_KEY) === "true";
    if (dismissed) return false;

    return true;
  } catch {
    return false;
  }
}

export function AppleInstallHint() {
  const t = useTranslations("Pwa");
  // The server cannot detect iOS or prior dismissal, so showing the hint risks a hydration mismatch.
  const [visible, setVisible] = useState<boolean>(false);

  useEffect(() => {
    setVisible(shouldShowHint());
  }, []);

  if (!visible) return null;

  function handleDismiss() {
    try {
      localStorage.setItem(DISMISSED_KEY, "true");
    } catch {
      // Private or restricted contexts can block localStorage.
    }
    setVisible(false);
  }

  return (
    <section
      aria-label={t("hintLabel")}
      className="fixed inset-x-0 bottom-0 z-50 mx-auto max-w-md rounded-t-2xl bg-brand-primary px-4 pb-[env(safe-area-inset-bottom,1rem)] pt-4 shadow-lg"
    >
      <div className="flex items-start justify-between gap-3 pb-4">
        <div className="flex flex-col gap-1">
          <p className="font-semibold text-brand-primary-foreground text-sm leading-snug">
            {t("installHeading", { brand: "flamingo" })}
          </p>
          <p className="text-brand-primary-foreground text-xs opacity-90">
            {t("installInstruction")}
          </p>
        </div>
        <button
          type="button"
          aria-label={t("dismissLabel")}
          onClick={handleDismiss}
          className="mt-0.5 flex-shrink-0 rounded-full p-1 text-brand-primary-foreground opacity-80 hover:opacity-100 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-brand-primary-foreground"
        >
          {/* Avoid an icon library dependency. */}
          <svg
            aria-hidden="true"
            width="16"
            height="16"
            viewBox="0 0 16 16"
            fill="none"
            xmlns="http://www.w3.org/2000/svg"
          >
            <path
              d="M12 4L4 12M4 4l8 8"
              stroke="currentColor"
              strokeWidth="1.75"
              strokeLinecap="round"
              strokeLinejoin="round"
            />
          </svg>
        </button>
      </div>
    </section>
  );
}
