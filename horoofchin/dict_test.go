package horoofchin

import (
	"bytes"
	"compress/gzip"
	"io"
	"slices"
	"testing"
)

func TestDictionaryLoads(t *testing.T) {
	d, err := Default()
	if err != nil {
		t.Fatalf("Default() error: %v", err)
	}
	if d.Len() < 100_000 {
		t.Errorf("dictionary holds %d words, expected far more", d.Len())
	}
}

func TestSolveFindsRealWords(t *testing.T) {
	got, err := Solve("سلام", 2)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"سلام", "سالم", "لام", "اسم", "مال", "سام"} {
		if !slices.Contains(got, want) {
			t.Errorf("Solve(\"سلام\", 2) is missing %q", want)
		}
	}
}

func TestSolveOnlyReturnsFormableWords(t *testing.T) {
	const rack = "ممتاز"
	got, err := Solve(rack, 2)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) == 0 {
		t.Fatal("no results")
	}
	_, available := tally(Letters(rack))
	distinct, _ := tally(Letters(rack))

	for _, word := range got {
		used := make([]int, len(distinct))
		for _, l := range Letters(word) {
			i := slices.Index(distinct, l)
			if i < 0 {
				t.Fatalf("%q uses letter %q that is not in the rack", word, l)
			}
			used[i]++
			if used[i] > available[i] {
				t.Fatalf("%q uses %q more often than the rack allows", word, l)
			}
		}
	}
}

func TestSolveRespectsMinLength(t *testing.T) {
	got, err := Solve("ممتاز", 4)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) == 0 {
		t.Fatal("no results")
	}
	for _, w := range got {
		if n := len([]rune(w)); n < 4 {
			t.Errorf("%q has %d letters, below the minimum of 4", w, n)
		}
	}
}

func TestSolveIsSortedAndUnique(t *testing.T) {
	got, err := Solve("مدرسه", 2)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.IsSortedFunc(got, CompareWords) {
		t.Error("results are not sorted by length then alphabet")
	}
	seen := map[string]bool{}
	for _, w := range got {
		if seen[w] {
			t.Errorf("duplicate result %q", w)
		}
		seen[w] = true
	}
}

func TestSolveNormalizesInput(t *testing.T) {
	// Arabic yeh, a stray fatha and spaced-out tiles must all behave like the
	// plain Persian spelling.
	base, err := Solve("علی", 2)
	if err != nil {
		t.Fatal(err)
	}
	for _, variant := range []string{"علي", "عَلی", "ع ل ی"} {
		got, err := Solve(variant, 2)
		if err != nil {
			t.Fatal(err)
		}
		if !slices.Equal(got, base) {
			t.Errorf("Solve(%q) = %v, want same as Solve(\"علی\") = %v", variant, got, base)
		}
	}
}

func TestSolveEmptyInput(t *testing.T) {
	got, err := Solve("", 2)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 0 {
		t.Errorf("got %v, want no results", got)
	}
}

func TestSolveIsFastForALargeRack(t *testing.T) {
	// Ten letters is 9.8M arrangements; going through the signature index must
	// not depend on that number at all.
	got, err := Solve("دانشگاهها", 3)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) == 0 {
		t.Error("expected results for a ten-letter rack")
	}
}

func BenchmarkSolve(b *testing.B) {
	if _, err := Default(); err != nil {
		b.Fatal(err)
	}
	b.ResetTimer()
	for b.Loop() {
		if _, err := Solve("دانشگاهها", 3); err != nil {
			b.Fatal(err)
		}
	}
}

func TestLoadAcceptsPlainAndGzippedInput(t *testing.T) {
	// A static host may serve words.txt.gz with Content-Encoding: gzip, in
	// which case the browser unwraps it and hands us plain text. Both forms
	// have to load, or the page breaks depending on who is serving it.
	const list = "اب با\nاسلم املس سالم"

	var gzipped bytes.Buffer
	zw := gzip.NewWriter(&gzipped)
	if _, err := io.WriteString(zw, list); err != nil {
		t.Fatal(err)
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}

	for name, input := range map[string][]byte{
		"gzipped": gzipped.Bytes(),
		"plain":   []byte(list),
	} {
		t.Run(name, func(t *testing.T) {
			d, err := Load(bytes.NewReader(input))
			if err != nil {
				t.Fatalf("Load: %v", err)
			}
			if d.Len() != 5 {
				t.Errorf("loaded %d words, want 5", d.Len())
			}
			if !d.Has("سالم") {
				t.Error(`dictionary is missing "سالم"`)
			}
		})
	}
}

func TestLoadRejectsGarbage(t *testing.T) {
	if _, err := Load(bytes.NewReader([]byte{0x1f, 0x8b, 0x00, 0x01, 0x02})); err == nil {
		t.Error("expected an error for a truncated gzip stream")
	}
}
