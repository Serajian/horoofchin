package horoofchin

import (
	"strings"
	"unicode"
)

// fold maps codepoints that Persian readers treat as the same letter onto one
// canonical form. Arabic keyboards and copy-pasted text routinely produce the
// left-hand forms; without folding, "علي" and "علی" would be different words.
//
// Alef variants all collapse to "ا", including "آ": in letter games the two are
// the same tile, and folding them makes typing "ا" find words spelled with "آ".
var fold = map[rune]rune{
	'ي': 'ی', 'ی': 'ی', // Arabic yeh -> Persian yeh
	'ك': 'ک',                               // Arabic kaf -> Persian keheh
	'ة': 'ه',                               // teh marbuta -> heh
	'أ': 'ا', 'إ': 'ا', 'ٱ': 'ا', 'آ': 'ا', // alef variants
	'ؤ': 'و', // waw with hamza
	'ئ': 'ی', // yeh with hamza
}

// drop reports whether r carries no letter identity of its own: harakat
// (vowel marks), tatweel, the zero-width joiners, and any whitespace. A word
// game counts none of these as a tile.
func drop(r rune) bool {
	switch {
	case r >= 0x064B && r <= 0x0652: // fathatan..sukun
		return true
	case r == 0x0640: // tatweel
		return true
	case r == 0x0670: // superscript alef
		return true
	case r == 0x0621: // standalone hamza
		return true
	case r == 0x200C, r == 0x200D: // ZWNJ, ZWJ
		return true
	case unicode.IsSpace(r):
		return true
	}
	return false
}

// Normalize folds input to its canonical letters, discarding marks, joiners
// and whitespace. It is idempotent.
func Normalize(input string) string {
	var b strings.Builder
	b.Grow(len(input))
	for _, r := range input {
		if drop(r) {
			continue
		}
		if f, ok := fold[r]; ok {
			r = f
		}
		b.WriteRune(r)
	}
	return b.String()
}

// Letters splits input into its individual letters after normalizing it.
// Returns nil when input holds no letters.
func Letters(input string) []string {
	normalized := Normalize(input)
	if normalized == "" {
		return nil
	}
	letters := make([]string, 0, len(normalized))
	for _, r := range normalized {
		letters = append(letters, string(r))
	}
	return letters
}
