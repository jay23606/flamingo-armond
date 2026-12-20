// A single trim regex can backtrack quadratically on interior whitespace.
// Scanning UTF-16 code units is safe because all Go whitespace is in the BMP.
const GO_SPACE = /[\t\n\v\f\r \u0085\u00A0\u1680\u2000-\u200A\u2028\u2029\u202F\u205F\u3000]/;

// String.prototype.trim strips U+FEFF and keeps U+0085, unlike Go's strings.TrimSpace.
export function trimLikeGo(s: string): string {
  let start = 0;
  let end = s.length;
  while (start < end && GO_SPACE.test(s.charAt(start))) start++;
  while (end > start && GO_SPACE.test(s.charAt(end - 1))) end--;
  return s.slice(start, end);
}

// Unlike Go, whole-string JS lowercasing expands U+0130 and applies final-sigma rules.
export function toLowerLikeGo(s: string): string {
  return Array.from(s, (c) => (c === "\u0130" ? "i" : c.toLowerCase())).join("");
}

export function hasVisibleText(s: string): boolean {
  return /[^\p{White_Space}\p{Cc}\p{Cf}\p{Default_Ignorable_Code_Point}]/u.test(s);
}

export function isStorableText(s: string): boolean {
  return !s.includes("\0") && !/\p{Cs}/u.test(s);
}

export function reservedNameKey(s: string): string {
  const normalized = s
    .normalize("NFKC")
    .replace(/(?!\p{White_Space})[\p{Cc}\p{Cf}\p{Default_Ignorable_Code_Point}]/gu, "");
  return toLowerLikeGo(trimLikeGo(normalized));
}
