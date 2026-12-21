// The backend uses Unicode 17.0.0 (GB9c), but Intl.Segmenter depends on runtime ICU.
// Pre-15.1 rules can split Indic conjuncts, which only makes browser validation stricter.
const segmenter = new Intl.Segmenter(undefined, { granularity: "grapheme" });

export function graphemeCount(s: string): number {
  return Array.from(segmenter.segment(s)).length;
}
