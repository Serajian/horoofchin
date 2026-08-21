package horoofchin

import (
	"reflect"
	"slices"
	"testing"
)

func collect(letters []string, minLen, maxLen int) []string {
	return slices.Collect(Arrangements(letters, minLen, maxLen))
}

func TestArrangements(t *testing.T) {
	tests := []struct {
		name           string
		letters        []string
		minLen, maxLen int
		want           []string
	}{
		{"two letters", []string{"a", "b"}, 2, 2, []string{"ab", "ba"}},
		{"single letter", []string{"a"}, 1, 1, []string{"a"}},
		{"no letters", nil, 1, 1, nil},

		// The whole point of B5: "aab" has 3 distinct arrangements, not 3! = 6.
		{"repeated letter", []string{"a", "a", "b"}, 3, 3, []string{"aab", "aba", "baa"}},
		{"all same", []string{"a", "a", "a"}, 3, 3, []string{"aaa"}},

		// Shorter words drawn from the same tiles.
		{"sub-lengths", []string{"a", "b"}, 1, 2, []string{"a", "b", "ab", "ba"}},
		{"min above max", []string{"a", "b"}, 3, 2, nil},
		{"max above available", []string{"a", "b"}, 1, 9, []string{"a", "b", "ab", "ba"}},

		{"persian", []string{"ا", "ب"}, 2, 2, []string{"اب", "با"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := collect(tt.letters, tt.minLen, tt.maxLen)
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}

func TestArrangementsAreDistinct(t *testing.T) {
	// "ممتاز" used to yield 120 words of which only 60 were unique.
	got := collect(Letters("ممتاز"), 5, 5)
	if len(got) != 60 {
		t.Errorf("got %d arrangements, want 60 distinct", len(got))
	}
	seen := map[string]bool{}
	for _, w := range got {
		if seen[w] {
			t.Fatalf("duplicate arrangement %q", w)
		}
		seen[w] = true
	}
}

func TestArrangementsGroupedByLengthThenSorted(t *testing.T) {
	got := collect([]string{"b", "a", "c"}, 1, 2)
	want := []string{"a", "b", "c", "ab", "ac", "ba", "bc", "ca", "cb"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestArrangementsStopEarly(t *testing.T) {
	// Breaking out must stop the generator instead of running to completion,
	// which is what keeps a 10-letter input from exhausting memory.
	n := 0
	for range Arrangements(Letters("abcdefghij"), 10, 10) {
		n++
		if n == 5 {
			break
		}
	}
	if n != 5 {
		t.Errorf("yielded %d items after break, want 5", n)
	}
}

func TestCountMatchesArrangements(t *testing.T) {
	for _, in := range []string{"a", "ab", "aab", "abc", "ممتاز", "سلام", "aaabb"} {
		letters := Letters(in)
		for _, r := range [][2]int{{1, len(letters)}, {2, 3}, {len(letters), len(letters)}} {
			want := len(collect(letters, r[0], r[1]))
			if got := Count(letters, r[0], r[1]); got != want {
				t.Errorf("Count(%q, %d, %d) = %d, want %d", in, r[0], r[1], got, want)
			}
		}
	}
}

func TestCountIsCheapForLargeInputs(t *testing.T) {
	// Counting must not enumerate: 10 distinct letters is 9,864,100 arrangements
	// of length 1..10, which we still want to report instantly.
	if got := Count(Letters("abcdefghij"), 1, 10); got != 9864100 {
		t.Errorf("Count = %d, want 9864100", got)
	}
	if got := Count(Letters("abcdefghij"), 10, 10); got != 3628800 {
		t.Errorf("Count = %d, want 3628800", got)
	}
}
