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
		{"persian chars", "ابج", []string{"ابج", "اجب", "باج", "بجا", "جبا", "جاب"}},
		// Duplicate letters currently yield duplicate words; documented, not fixed yet.
		{"duplicate chars", "aa", []string{"aa", "aa"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Words(tt.input)
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("Words(%q) = %v, want %v", tt.input, got, tt.want)
			}
		})
	}
}

func TestWordsCount(t *testing.T) {
	// 4 distinct letters must produce 4! = 24 words.
	if got := len(Words("سلام")); got != 24 {
		t.Errorf("len(Words(\"سلام\")) = %d, want 24", got)
	}
}

func TestWordsTrimsWhitespace(t *testing.T) {
	if got := Words("  ab \n"); !reflect.DeepEqual(got, []string{"ab", "ba"}) {
		t.Errorf("Words with whitespace = %v, want [ab ba]", got)
	}
}
