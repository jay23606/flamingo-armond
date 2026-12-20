// Google blocks OAuth 2.0 sign-in from embedded user-agents with `403 disallowed_useragent`.
// https://developers.google.com/identity/protocols/oauth2/policies
export type InAppBrowser =
  | "line"
  | "facebook"
  | "instagram"
  | "twitter"
  | "tiktok"
  | "wechat"
  | "kakaotalk"
  | "snapchat"
  | "pinterest"
  | "webview";

// App-specific escape hatches require matching app markers before the overlapping Android WebView marker.
const SIGNATURES: ReadonlyArray<readonly [InAppBrowser, RegExp]> = [
  ["line", /\bLine\//i],
  ["facebook", /\bFB(?:AN|AV|_IAB|IOS|SS)\b/],
  ["instagram", /\bInstagram\b/i],
  ["twitter", /\bTwitter(?:Android)?\b/i],
  ["tiktok", /\b(?:musical_ly|BytedanceWebview|TikTok|Trill)\b/i],
  ["wechat", /\bMicroMessenger\b/i],
  ["kakaotalk", /\bKAKAOTALK\b/i],
  ["snapchat", /\bSnapchat\b/i],
  ["pinterest", /\bPinterest\b/i],
  // Chrome and Custom Tabs omit the standard Android System WebView marker.
  ["webview", /;\s?wv[);]/],
];

export function detectInAppBrowser(userAgent: string): InAppBrowser | null {
  for (const [kind, pattern] of SIGNATURES) {
    if (pattern.test(userAgent)) return kind;
  }
  return null;
}

// The generic Android WebView token can produce false positives on legitimate browsers.
export function isAppSpecificInAppBrowser(browser: InAppBrowser): boolean {
  return browser !== "webview";
}
