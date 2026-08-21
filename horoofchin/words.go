package horoofchin

import "strings"

// Words returns every permutation of the letters in input, as whole words.
// Input is split by rune, so multi-byte alphabets such as Persian work.
// Letters that repeat produce repeated words; results are not deduplicated.
func Words(input string) []string {
	chars := Split(input)

	var words []string
	for _, pattern := range Permutations(len(chars)) {
		var b strings.Builder
		for _, p := range pattern {
			b.WriteString(chars[p])
		}
		words = append(words, b.String())
	}
	return words
}

// Split breaks input into its individual characters, ignoring surrounding whitespace.
func Split(input string) []string {
	trimmed := strings.TrimSpace(input)
	if trimmed == "" {
		return nil
	}
	return strings.Split(trimmed, "")
}
