package horoofchin

// Permutations returns all permutations of [0..n-1] as [][]int.
func Permutations(n int) [][]int {
	if n <= 0 {
		return [][]int{}
	}

	arr := make([]int, n)
	for i := 0; i < n; i++ {
		arr[i] = i
	}

	var res [][]int

	var backtrack func(int)
	backtrack = func(pos int) {
		if pos == n {
			perm := make([]int, n)
			copy(perm, arr)
			res = append(res, perm)
			return
		}
		for i := pos; i < n; i++ {
			arr[pos], arr[i] = arr[i], arr[pos]
			backtrack(pos + 1)
			arr[pos], arr[i] = arr[i], arr[pos]
		}
	}

	backtrack(0)
	return res
}
