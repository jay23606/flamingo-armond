"use server";

import { cookies } from "next/headers";
import { LOCALE_COOKIE, type Locale, toLocale } from "./config";

// Server actions accept POST requests, so the Locale type cannot guarantee valid input.
export async function setUserLocale(locale: Locale): Promise<void> {
  const safeLocale = toLocale(locale);
  if (safeLocale === null) {
    console.warn("[i18n] setUserLocale: ignoring unsupported locale value:", locale);
    return;
  }
  try {
    (await cookies()).set(LOCALE_COOKIE, safeLocale, {
      path: "/",
      maxAge: 60 * 60 * 24 * 365,
      sameSite: "lax",
      secure: process.env.NODE_ENV === "production",
    });
  } catch (error) {
    console.error("[i18n] setUserLocale: failed to write NEXT_LOCALE cookie:", error);
    throw error;
  }
}
