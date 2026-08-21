package horoofchin

import "slices"

// Words returns every distinct arrangement that uses all of the input's
// letters. Repeated letters no longer produce repeated words.
//
// Prefer Arrangements when the result may be large: this materializes the
// whole slice.
func Words(input string) []string {
	letters := Letters(input)
	return slices.Collect(Arrangements(letters, len(letters), len(letters)))
}
