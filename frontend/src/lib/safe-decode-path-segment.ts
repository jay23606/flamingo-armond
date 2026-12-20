// A URIError in a layout-level component would escape every route segment's error.tsx.
export function safeDecodePathSegment(segment: string): string | null {
  try {
    return decodeURIComponent(segment);
  } catch {
    return null;
  }
}
