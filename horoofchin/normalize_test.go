package horoofchin

import (
	"reflect"
	"testing"
)

func TestLetters(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  []string
	}{
		{"plain", "سلام", []string{"س", "ل", "ا", "م"}},
		{"empty", "", nil},
		{"only spaces", "   ", nil},

		// Letters typed with spaces between them, the natural way to enter a
		// game's tiles, must collapse to the same thing as typing them joined.
		{"spaced out", "س ل ا م", []string{"س", "ل", "ا", "م"}},
		{"tabs and newlines", "س\tل\nا م", []string{"س", "ل", "ا", "م"}},

		// Diacritics are not letters and must not occupy a slot.
		{"fatha dropped", "سَلام", []string{"س", "ل", "ا", "م"}},
		{"shadda and kasra dropped", "مُعَلِّم", []string{"م", "ع", "ل", "م"}},
		{"tatweel dropped", "سـلام", []string{"س", "ل", "ا", "م"}},

		// Zero-width non-joiner is invisible glue, not a letter.
		{"zwnj dropped", "می‌رود", []string{"م", "ی", "ر", "و", "د"}},

		// Arabic codepoints fold onto their Persian equivalents.
		{"arabic yeh", "علي", []string{"ع", "ل", "ی"}},
		{"arabic kaf", "كتاب", []string{"ک", "ت", "ا", "ب"}},
		{"teh marbuta", "ة", []string{"ه"}},
		{"hamza forms", "مسئله", []string{"م", "س", "ی", "ل", "ه"}},
		{"alef forms", "آب أب إب", []string{"ا", "ب", "ا", "ب", "ا", "ب"}},

		{"latin passes through", "abc", []string{"a", "b", "c"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Letters(tt.input); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("Letters(%q) = %q, want %q", tt.input, got, tt.want)
			}
		})
	}
}

func TestLettersIsIdempotent(t *testing.T) {
	once := Letters("سَلام")
	twice := Letters(Normalize("سَلام"))
	if !reflect.DeepEqual(once, twice) {
		t.Errorf("not idempotent: %q vs %q", once, twice)
	}
}

func TestArabicAndPersianSpellingsAgree(t *testing.T) {
	// The same word typed with Arabic or Persian codepoints must normalize
	// identically, otherwise dictionary lookups would miss.
	pairs := [][2]string{
		{"علي", "علی"},
		{"كتاب", "کتاب"},
		{"آب", "اب"},
	}
	for _, p := range pairs {
		if a, b := Normalize(p[0]), Normalize(p[1]); a != b {
			t.Errorf("Normalize(%q)=%q != Normalize(%q)=%q", p[0], a, p[1], b)
		}
	}
}
