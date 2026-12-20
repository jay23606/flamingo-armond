import { defaultLocale, type Locale } from "./config";

// Without a fallback, a missing catalog would make getRequestConfig fail on every route.
export async function loadMessages(locale: Locale) {
  try {
    return (await import(`../../messages/${locale}.json`)).default;
  } catch (error) {
    console.error(
      "[i18n] missing message catalog for locale, falling back to default:",
      locale,
      error,
    );
    return (await import(`../../messages/${defaultLocale}.json`)).default;
  }
}
