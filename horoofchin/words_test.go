package horoofchin

import (
	"reflect"
	"testing"
)

func TestWords(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  []string
	}{
		{"empty input", "", nil},
		{"single char", "a", []string{"a"}},
		{"two chars", "ab", []string{"ab", "ba"}},
		{"persian chars", "ابج", []string{"ابج", "اجب", "باج", "بجا", "جاب", "جبا"}},
		{"whitespace trimmed", "  ab \n", []string{"ab", "ba"}},
		{"spaced letters", "a b", []string{"ab", "ba"}},

		// Was ["aa", "aa"] before the counting generator replaced index
		// permutations.
		{"duplicate chars", "aa", []string{"aa"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Words(tt.input); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("Words(%q) = %v, want %v", tt.input, got, tt.want)
			}
		})
	}
}

func TestWordsCount(t *testing.T) {
	if got := len(Words("سلام")); got != 24 {
		t.Errorf(`len(Words("سلام")) = %d, want 24`, got)
	}
	// Two identical mims halve the 120 index permutations.
	if got := len(Words("ممتاز")); got != 60 {
		t.Errorf(`len(Words("ممتاز")) = %d, want 60`, got)
	}
}
