"use client";

import { useEffect, useState } from "react";
import { detectInAppBrowser, type InAppBrowser } from "@/lib/in-app-browser";

// LINE opens the system browser for this parameter. See https://developers.line.biz/en/docs/line-login/using-line-url-scheme/
const LINE_EXTERNAL_BROWSER_PARAM = "openExternalBrowser";

export type InAppBrowserEscape = {
  browser: InAppBrowser | null;
  copied: boolean;
  openInExternalBrowser: () => void;
  copyPageLink: () => Promise<void>;
};

// The server lacks the browser user agent, so starting with null avoids a hydration mismatch.
export function useInAppBrowserEscape(): InAppBrowserEscape {
  const [browser, setBrowser] = useState<InAppBrowser | null>(null);
  const [copied, setCopied] = useState(false);

  useEffect(() => {
    setBrowser(detectInAppBrowser(navigator.userAgent));
  }, []);

  function openInExternalBrowser() {
    const url = new URL(window.location.href);
    url.searchParams.set(LINE_EXTERNAL_BROWSER_PARAM, "1");
    window.location.href = url.toString();
  }

  async function copyPageLink() {
    try {
      await navigator.clipboard.writeText(window.location.href);
      setCopied(true);
    } catch {
      // Clipboard access can fail in insecure contexts or when permission is denied.
      // The confirmation text already provides manual instructions.
      setCopied(false);
    }
  }

  return { browser, copied, openInExternalBrowser, copyPageLink };
}
