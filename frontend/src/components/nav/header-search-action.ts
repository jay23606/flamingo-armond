const SEARCH_EXACT = new Set<string>(["/cardgroups", "/catalog", "/admin/masters", "/admin/users"]);
// Keep the nested card-list patterns in sync with `header-create-action.ts` so both header actions appear together.
const SEARCH_PATTERNS: RegExp[] = [
  /^\/cardgroups\/[^/]+\/edit(\/|$)/,
  /^\/admin\/masters\/[^/]+\/edit(\/|$)/,
  /^\/catalog\/[^/]+(\/|$)/,
];

// Only add routes whose pages wire the header-takeover filter.
export function shouldShowHeaderSearch(pathname: string): boolean {
  if (SEARCH_EXACT.has(pathname)) return true;
  return SEARCH_PATTERNS.some((re) => re.test(pathname));
}
