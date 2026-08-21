// Command dictgen builds the embedded word list from an upstream Persian
// corpus. Run it with `go run ./tools/dictgen` after changing the source or
// the normalization rules; the generated file is committed.
//
// Source: hazm's words.dat (https://github.com/sobhe/hazm), MIT licensed.
// Each upstream line is "word<TAB>frequency<TAB>tags"; only the word is kept.
package main

import (
	"bufio"
	"compress/gzip"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"slices"
	"strings"

	"github.com/Serajian/horoofchin/horoofchin"
)

const (
	defaultSource = "https://raw.githubusercontent.com/sobhe/hazm/master/hazm/data/words.dat"
	defaultOutput = "horoofchin/data/words.txt.gz"

	minWordLen = 2
	maxWordLen = 12 // nothing longer is reachable from a playable rack
)

func main() {
	source := flag.String("source", defaultSource, "upstream word list (URL or path)")
	output := flag.String("out", defaultOutput, "generated gzip file")
	flag.Parse()

	in, err := open(*source)
	if err != nil {
		fmt.Fprintln(os.Stderr, "dictgen:", err)
		os.Exit(1)
	}
	defer in.Close()

	words, skipped, err := extract(in)
	if err != nil {
		fmt.Fprintln(os.Stderr, "dictgen:", err)
		os.Exit(1)
	}

	if err := write(*output, words); err != nil {
		fmt.Fprintln(os.Stderr, "dictgen:", err)
		os.Exit(1)
	}

	info, _ := os.Stat(*output)
	total := 0
	for _, line := range words {
		total += strings.Count(line, " ") + 1
	}
	fmt.Printf("%s: %d words in %d anagram families (%d skipped), %.0f KB\n",
		*output, total, len(words), skipped, float64(info.Size())/1024)
}

func open(source string) (io.ReadCloser, error) {
	if !strings.HasPrefix(source, "http://") && !strings.HasPrefix(source, "https://") {
		return os.Open(source)
	}
	resp, err := http.Get(source)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		resp.Body.Close()
		return nil, fmt.Errorf("fetching %s: %s", source, resp.Status)
	}
	return resp.Body, nil
}

// extract keeps the entries that can be played as a single rack of tiles:
// one token, Persian letters only, of a reachable length.
func extract(r io.Reader) (words []string, skipped int, err error) {
	seen := make(map[string]bool)
	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)

	for scanner.Scan() {
		raw, _, _ := strings.Cut(scanner.Text(), "\t")
		raw = strings.TrimSpace(raw)

		// Multi-token entries would lose their space to normalization and
		// turn into words nobody would ever guess.
		if raw == "" || strings.ContainsAny(raw, " \t") {
			skipped++
			continue
		}

		word := horoofchin.Normalize(raw)
		length := len([]rune(word))
		if length < minWordLen || length > maxWordLen || !isPersian(word) || seen[word] {
			skipped++
			continue
		}

		seen[word] = true
		words = append(words, word)
	}
	if err := scanner.Err(); err != nil {
		return nil, skipped, err
	}

	return group(words), skipped, nil
}

// group collapses the word list into one line per anagram family, ordered so
// the output is stable. Loading then costs one Signature call per family
// instead of one per word, which halves start-up time in the browser.
func group(words []string) []string {
	families := make(map[string][]string)
	for _, w := range words {
		sig := horoofchin.Signature(w)
		families[sig] = append(families[sig], w)
	}

	lines := make([]string, 0, len(families))
	for _, members := range families {
		slices.SortFunc(members, horoofchin.CompareWords)
		lines = append(lines, strings.Join(members, " "))
	}
	slices.Sort(lines)
	return lines
}

func isPersian(word string) bool {
	for _, r := range word {
		if !strings.ContainsRune(horoofchin.Alphabet, r) {
			return false
		}
	}
	return word != ""
}

func write(path string, words []string) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()

	gz, err := gzip.NewWriterLevel(f, gzip.BestCompression)
	if err != nil {
		return err
	}
	if _, err := io.WriteString(gz, strings.Join(words, "\n")); err != nil {
		return err
	}
	return gz.Close()
}
