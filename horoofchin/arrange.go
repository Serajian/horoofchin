package horoofchin

import (
	"iter"
	"slices"
	"strings"
)

// tally groups letters into their distinct values and the number of times each
// occurs, sorted in Persian alphabetical order. Working from counts rather than
// positions is what makes the generators below yield each arrangement once:
// two identical tiles are never distinguished in the first place.
func tally(letters []string) (distinct []string, counts []int) {
	index := make(map[string]int, len(letters))
	for _, l := range letters {
		if i, ok := index[l]; ok {
			counts[i]++
			continue
		}
		index[l] = len(distinct)
		distinct = append(distinct, l)
		counts = append(counts, 1)
	}

	order := make([]int, len(distinct))
	for i := range order {
		order[i] = i
	}
	slices.SortFunc(order, func(a, b int) int { return CompareLetters(distinct[a], distinct[b]) })

	sortedLetters := make([]string, len(distinct))
	sortedCounts := make([]int, len(counts))
	for pos, i := range order {
		sortedLetters[pos], sortedCounts[pos] = distinct[i], counts[i]
	}
	return sortedLetters, sortedCounts
}

// Arrangements yields every distinct arrangement of letters whose length falls
// in [minLen, maxLen], shortest first and alphabetical within each length.
//
// It is a generator on purpose: the number of arrangements grows factorially,
// so callers that filter (Solve) or paginate never materialize the full set.
// Stopping the range loop stops the work.
func Arrangements(letters []string, minLen, maxLen int) iter.Seq[string] {
	return func(yield func(string) bool) {
		distinct, counts := tally(letters)
		maxLen = min(maxLen, len(letters))
		minLen = max(minLen, 1)

		current := make([]string, 0, maxLen)

		// build extends current by one letter at a time, emitting once it
		// reaches the target length. Decrementing the count before recursing
		// and restoring it after is what enforces "each tile used once".
		var build func(target int) bool
		build = func(target int) bool {
			if len(current) == target {
				return yield(strings.Join(current, ""))
			}
			for i, letter := range distinct {
				if counts[i] == 0 {
					continue
				}
				counts[i]--
				current = append(current, letter)
				ok := build(target)
				current = current[:len(current)-1]
				counts[i]++
				if !ok {
					return false
				}
			}
			return true
		}

		for target := minLen; target <= maxLen; target++ {
			if !build(target) {
				return
			}
		}
	}
}

// Count returns how many arrangements Arrangements would yield, without
// generating any of them.
//
// It runs a small dynamic program over the distinct letters: ways[k] holds the
// number of distinct sequences of length k built from the letters considered so
// far. Adding a letter available c times extends every such sequence by j<=c
// copies, which can be interleaved in C(k+j, j) ways.
func Count(letters []string, minLen, maxLen int) int {
	_, counts := tally(letters)
	maxLen = min(maxLen, len(letters))
	minLen = max(minLen, 1)
	if minLen > maxLen {
		return 0
	}

	ways := make([]int, maxLen+1)
	ways[0] = 1
	for _, c := range counts {
		next := make([]int, maxLen+1)
		for k, w := range ways {
			if w == 0 {
				continue
			}
			for j := 0; j <= c && k+j <= maxLen; j++ {
				next[k+j] += w * binomial(k+j, j)
			}
		}
		ways = next
	}

	total := 0
	for k := minLen; k <= maxLen; k++ {
		total += ways[k]
	}
	return total
}

// binomial returns C(n, k) for the small n used here (n <= input length).
func binomial(n, k int) int {
	if k > n-k {
		k = n - k
	}
	result := 1
	for i := 0; i < k; i++ {
		result = result * (n - i) / (i + 1)
	}
	return result
}
