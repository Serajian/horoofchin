package horoofchin

import (
	"bufio"
	"bytes"
	"compress/gzip"
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"
	"sync"
)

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
	mu     sync.Mutex
	loaded *Dictionary
)

// ErrNoWordList reports that no word list is available. Native builds embed
// one; wasm builds must be handed one with SetWordList first, so that the
// browser can fetch it alongside the module instead of inside it.
var ErrNoWordList = errors.New("no word list available")

// SetWordList supplies a gzipped word list, replacing whatever is loaded.
func SetWordList(gz []byte) {
	mu.Lock()
	defer mu.Unlock()
	wordsGz = gz
	loaded = nil
}

// Default returns the dictionary, decompressing and indexing it on first use.
// Subsequent calls are free. It is safe for concurrent use.
func Default() (*Dictionary, error) {
	mu.Lock()
	defer mu.Unlock()
	if loaded != nil {
		return loaded, nil
	}
	if len(wordsGz) == 0 {
		return nil, ErrNoWordList
	}
	d, err := Load(bytes.NewReader(wordsGz))
	if err != nil {
		return nil, err
	}
	loaded = d
	return loaded, nil
}

// Load reads a newline-separated word list and indexes it. The list may be
// gzipped or plain: a static host that serves words.txt.gz with
// Content-Encoding: gzip leaves the browser to unwrap it, so which form
// arrives depends on who is serving the page.
func Load(r io.Reader) (*Dictionary, error) {
	buffered := bufio.NewReader(r)

	var source io.Reader = buffered
	if magic, err := buffered.Peek(2); err == nil && magic[0] == 0x1f && magic[1] == 0x8b {
		gz, err := gzip.NewReader(buffered)
		if err != nil {
			return nil, fmt.Errorf("reading word list: %w", err)
		}
		defer gz.Close()
		source = gz
	}

	raw, err := io.ReadAll(source)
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
