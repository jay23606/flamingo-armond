package domain

import "github.com/clipperhouse/uax29/v2/graphemes"

// The grapheme library implements UAX #29 with Unicode 17.0.0 data, including the Unicode 15.1 GB9c Indic conjunct rule.
// Intl.Segmenter follows the runtime ICU version, so ICU rules before Unicode 15.1
// can count Indic conjuncts as two clusters. The resulting stricter browser limit is acceptable.
func GraphemeCount(s string) int {
	count := 0
	iter := graphemes.FromString(s)
	for iter.Next() {
		count++
	}
	return count
}
