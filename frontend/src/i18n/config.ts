export const locales = ["en", "ja"] as const;

export type Locale = (typeof locales)[number];

export const defaultLocale: Locale = "en";

export const LOCALE_COOKIE = "NEXT_LOCALE";

export const ogLocale: Record<Locale, string> = {
  en: "en_US",
  ja: "ja_JP",
};

export function toLocale(value: string | undefined | null): Locale | null {
  return value != null && (locales as readonly string[]).includes(value) ? (value as Locale) : null;
}
