package horoofchin

import (
	"bytes"
	"compress/gzip"
	_ "embed"
	"fmt"
	"io"
	"slices"
	"strings"
	"sync"
)

// wordsGz is the Persian word list produced by ./tools/dictgen, derived from
// hazm's words.dat (https://github.com/sobhe/hazm, MIT licensed).
//
//go:embed data/words.txt.gz
var wordsGz []byte

// Dictionary indexes words by their letter signature, so every word that can be
// spelled from a given set of tiles is one map lookup away.
//
// A signature is the word's letters sorted into alphabetical order: "سالم" and
// "سلام" share the signature "اسلم" and therefore share a bucket. Finding
// playable words is then a walk over the rack's sub-multisets — at most 2^n of
// them — instead of over its n! arrangements.
type Dictionary struct {
	bySignature map[string][]string
	count       int
}

var (
	loadOnce sync.Once
	loaded   *Dictionary
	loadErr  error
)

// Default returns the embedded dictionary, decompressing and indexing it on
// first use. Subsequent calls are free. It is safe for concurrent use.
func Default() (*Dictionary, error) {
	loadOnce.Do(func() {
		loaded, loadErr = Load(bytes.NewReader(wordsGz))
	})
	return loaded, loadErr
}

// Load reads a gzipped, newline-separated word list and indexes it.
func Load(r io.Reader) (*Dictionary, error) {
	gz, err := gzip.NewReader(r)
	if err != nil {
		return nil, fmt.Errorf("reading word list: %w", err)
	}
	defer gz.Close()

	raw, err := io.ReadAll(gz)
	if err != nil {
		return nil, fmt.Errorf("reading word list: %w", err)
	}

	// One line per anagram family, members separated by spaces. All members
	// share a signature by construction, so it is computed once per line.
	lines := strings.Split(string(raw), "\n")
	d := &Dictionary{bySignature: make(map[string][]string, len(lines))}
	for _, line := range lines {
		if line == "" {
			continue
		}
		family := strings.Split(line, " ")
		d.bySignature[signatureOf(family[0])] = family
		d.count += len(family)
	}
	return d, nil
}

// Len reports how many words the dictionary holds.
func (d *Dictionary) Len() int { return d.count }

// Has reports whether word is in the dictionary.
func (d *Dictionary) Has(word string) bool {
	normalized := Normalize(word)
	return slices.Contains(d.bySignature[Signature(normalized)], normalized)
}

// Signature returns word's letters in alphabetical order. Two words share a
// signature exactly when each is an arrangement of the other.
func Signature(word string) string {
	return signatureOf(Normalize(word))
}

// signatureOf is Signature for input already known to be normalized. It works
// on runes rather than per-letter strings: loading the dictionary calls this
// once per anagram family, so the allocations it avoids are worth the
// duplication.
func signatureOf(normalized string) string {
	runes := []rune(normalized)
	slices.SortFunc(runes, compareRunes)
	return string(runes)
}

// Lookup returns every dictionary word of at least minLen letters that can be
// spelled using the given tiles, each tile at most once. Results are sorted
// shortest-first, then alphabetically.
func (d *Dictionary) Lookup(letters []string, minLen int) []string {
	distinct, counts := tally(letters)
	if len(distinct) == 0 {
		return nil
	}
	minLen = max(minLen, 1)

	var found []string
	signature := make([]string, 0, len(letters))

	// walk visits every sub-multiset of the rack by choosing, for each distinct
	// letter, how many copies to spend. Because distinct is alphabetically
	// ordered and copies are appended in that order, `signature` is always
	// already a valid signature — no sorting per candidate.
	var walk func(i, size int)
	walk = func(i, size int) {
		if i == len(distinct) {
			if size >= minLen {
				found = append(found, d.bySignature[strings.Join(signature, "")]...)
			}
			return
		}
		base := len(signature)
		for used := 0; used <= counts[i]; used++ {
			signature = signature[:base]
			for k := 0; k < used; k++ {
				signature = append(signature, distinct[i])
			}
			walk(i+1, size+used)
		}
		signature = signature[:base]
	}
	walk(0, 0)

	slices.SortFunc(found, CompareWords)
	return slices.Compact(found)
}

// Solve is Lookup against the embedded dictionary, taking raw user input.
func Solve(input string, minLen int) ([]string, error) {
	d, err := Default()
	if err != nil {
		return nil, err
	}
	return d.Lookup(Letters(input), minLen), nil
}
