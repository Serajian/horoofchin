package main

import (
	"bytes"
	"strings"
	"testing"

	"github.com/Serajian/horoofchin/logger"
)

// session runs the prompt loop against scripted keystrokes and returns
// everything printed, with ANSI colors removed.
func session(t *testing.T, cfg config, keystrokes ...string) string {
	t.Helper()
	var buf bytes.Buffer
	logger.SetOutput(&buf)
	defer logger.SetOutput(nil)

	if err := run(cfg, strings.NewReader(strings.Join(keystrokes, "\n")+"\n")); err != nil {
		t.Fatalf("run: %v", err)
	}
	return stripANSI(buf.String())
}

func stripANSI(s string) string {
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		if s[i] == '\033' {
			for i < len(s) && s[i] != 'm' {
				i++
			}
			continue
		}
		b.WriteByte(s[i])
	}
	return b.String()
}

// pages splits output into the word lists shown per page. Result rows are the
// only lines indented by two spaces.
func pages(out string) [][]string {
	var found [][]string
	current := []string(nil)
	inPage := false
	for _, line := range strings.Split(out, "\n") {
		switch {
		case strings.HasPrefix(line, "صفحه‌ی"):
			if inPage {
				found = append(found, current)
			}
			current, inPage = nil, true
		case inPage && strings.HasPrefix(line, "  "):
			current = append(current, strings.Fields(line)...)
		}
	}
	if inPage {
		found = append(found, current)
	}
	return found
}

func TestEveryPageButTheLastIsFull(t *testing.T) {
	// The old loop grew pageSize by 3 each round, so 120 words took forty
	// keypresses and every page after the first held three words.
	got := pages(session(t, config{min: 4, all: true, page: 10}, "سلام", "", "", ""))
	if len(got) < 3 {
		t.Fatalf("expected at least 3 pages, got %d", len(got))
	}
	for i, page := range got[:len(got)-1] {
		if len(page) != 10 {
			t.Errorf("page %d held %d words, want a full page of 10", i+1, len(page))
		}
	}
}

func TestPagesCoverEveryResultExactlyOnce(t *testing.T) {
	got := pages(session(t, config{min: 4, all: true, page: 10}, "سلام", "", "", ""))
	seen := map[string]bool{}
	for _, page := range got {
		for _, w := range page {
			if seen[w] {
				t.Errorf("%q shown twice", w)
			}
			seen[w] = true
		}
	}
	if len(seen) != 24 {
		t.Errorf("saw %d distinct arrangements, want 24", len(seen))
	}
}

func TestQuitStopsPaging(t *testing.T) {
	if got := pages(session(t, config{min: 4, all: true, page: 5}, "سلام", "q", "")); len(got) != 1 {
		t.Errorf("q should stop after one page, got %d pages", len(got))
	}
}

func TestPromptRepeatsForANewWord(t *testing.T) {
	// "press any key to reset" used to exit rather than reset.
	out := session(t, config{min: 3, page: 500}, "سلام", "مدرسه", "")
	if got := pages(out); len(got) != 2 {
		t.Fatalf("expected one page per word, got %d\n%s", len(got), out)
	}
}

func TestSpacedLettersMatchJoinedLetters(t *testing.T) {
	joined := pages(session(t, config{min: 3, page: 500}, "سلام", ""))
	spaced := pages(session(t, config{min: 3, page: 500}, "س ل ا م", ""))
	if len(joined) == 0 || len(spaced) == 0 {
		t.Fatal("no results")
	}
	if strings.Join(joined[0], " ") != strings.Join(spaced[0], " ") {
		t.Errorf("spaced input gave different results:\n%v\n%v", spaced[0], joined[0])
	}
}

func TestDictionaryModeFiltersToRealWords(t *testing.T) {
	real := pages(session(t, config{min: 4, page: 500}, "سلام", ""))
	all := pages(session(t, config{min: 4, all: true, page: 500}, "سلام", ""))
	if len(real) == 0 || len(all) == 0 {
		t.Fatal("no results")
	}
	if len(real[0]) >= len(all[0]) {
		t.Errorf("dictionary mode returned %d words, not fewer than %d arrangements",
			len(real[0]), len(all[0]))
	}
	if !contains(real[0], "سلام") || !contains(real[0], "سالم") {
		t.Errorf("expected real words in %v", real[0])
	}
}

func TestEmptyInputExits(t *testing.T) {
	if got := pages(session(t, config{min: 3, page: 10}, "")); len(got) != 0 {
		t.Errorf("empty input should exit immediately, got %d pages", len(got))
	}
}

func TestHugeRackDoesNotMaterialize(t *testing.T) {
	// Ten letters is 3.6M arrangements at full length. Paging the generator
	// must print one page and stop instead of building them all.
	got := pages(session(t, config{min: 10, all: true, page: 5}, "abcdefghij", "q", ""))
	if len(got) != 1 || len(got[0]) != 5 {
		t.Errorf("expected a single page of 5, got %v", got)
	}
}

func TestPersianDigits(t *testing.T) {
	for _, tt := range []struct {
		in   int
		want string
	}{{0, "۰"}, {7, "۷"}, {42, "۴۲"}, {1000, "۱٬۰۰۰"}, {3628800, "۳٬۶۲۸٬۸۰۰"}} {
		if got := persian(tt.in); got != tt.want {
			t.Errorf("persian(%d) = %q, want %q", tt.in, got, tt.want)
		}
	}
}

func contains(words []string, want string) bool {
	for _, w := range words {
		if w == want {
			return true
		}
	}
	return false
}
