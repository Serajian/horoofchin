package horoofchin

import "strings"

// Alphabet is the Persian alphabet in reading order. Codepoint order would put
// پ, چ, ژ and گ in the wrong places, since they were added to Unicode outside
// the Arabic block's sequence, so sorted output would look wrong to a reader.
const Alphabet = "ابپتثجچحخدذرزژسشصضطظعغفقکگلمنوهی"

var alphabetRank = func() map[rune]int {
	rank := make(map[rune]int)
	for i, r := range Alphabet {
		rank[r] = i
	}
	return rank
}()

// CompareLetters orders two single letters the way a Persian reader expects.
// Anything outside the Persian alphabet sorts after it, by codepoint.
func CompareLetters(a, b string) int {
	ra, rb := []rune(a), []rune(b)
	if len(ra) == 0 || len(rb) == 0 {
		return strings.Compare(a, b)
	}
	return compareRunes(ra[0], rb[0])
}

// compareRunes is CompareLetters without the string wrapping.
func compareRunes(a, b rune) int {
	ia, oka := alphabetRank[a]
	ib, okb := alphabetRank[b]
	switch {
	case oka && okb:
		return ia - ib
	case oka:
		return -1
	case okb:
		return 1
	default:
		return int(a) - int(b)
	}
}

// CompareWords orders whole words by length, then alphabetically.
func CompareWords(a, b string) int {
	ra, rb := []rune(a), []rune(b)
	if len(ra) != len(rb) {
		return len(ra) - len(rb)
	}
	for i := range ra {
		if c := CompareLetters(string(ra[i]), string(rb[i])); c != 0 {
			return c
		}
	}
	return 0
}
