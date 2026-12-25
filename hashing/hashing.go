// Package hashing holds part 2: problems that a hash map or a set turns
// from "compare everything with everything" into one pass.
package hashing

import "slices"

// TwoSum finds two positions in an unsorted slice whose values add up to
// target, or -1, -1. seen maps each value read so far to its position.
func TwoSum(nums []int, target int) (int, int) {
	seen := map[int]int{}
	for i, n := range nums {
		if j, ok := seen[target-n]; ok {
			return j, i
		}
		seen[n] = i
	}
	return -1, -1
}

// TwoSumBrute tries every pair.
func TwoSumBrute(nums []int, target int) (int, int) {
	for i := range nums {
		for j := i + 1; j < len(nums); j++ {
			if nums[i]+nums[j] == target {
				return i, j
			}
		}
	}
	return -1, -1
}

// HasDuplicate says whether any value appears twice.
func HasDuplicate(nums []int) bool {
	seen := map[int]bool{}
	for _, n := range nums {
		if seen[n] {
			return true
		}
		seen[n] = true
	}
	return false
}

// HasDuplicateBrute compares every pair.
func HasDuplicateBrute(nums []int) bool {
	for i := range nums {
		for j := i + 1; j < len(nums); j++ {
			if nums[i] == nums[j] {
				return true
			}
		}
	}
	return false
}

// HasDuplicateSorted sorts a copy and compares neighbours.
func HasDuplicateSorted(nums []int) bool {
	s := slices.Clone(nums)
	slices.Sort(s)
	for i := 1; i < len(s); i++ {
		if s[i] == s[i-1] {
			return true
		}
	}
	return false
}

// GroupAnagrams puts words with the same letters together, groups in the
// order their first word appears. The key is the sorted letters.
func GroupAnagrams(words []string) [][]string {
	index := map[string]int{} // key -> position of its group
	groups := [][]string{}
	for _, w := range words {
		k := key(w)
		i, ok := index[k]
		if !ok {
			i = len(groups)
			index[k] = i
			groups = append(groups, []string{})
		}
		groups[i] = append(groups[i], w)
	}
	return groups
}

func key(w string) string {
	b := []byte(w)
	slices.Sort(b)
	return string(b)
}

// GroupAnagramsBrute compares each word with the first word of every
// group by counting letters.
func GroupAnagramsBrute(words []string) [][]string {
	groups := [][]string{}
	for _, w := range words {
		placed := false
		for i, g := range groups {
			if sameLetters(g[0], w) {
				groups[i] = append(groups[i], w)
				placed = true
				break
			}
		}
		if !placed {
			groups = append(groups, []string{w})
		}
	}
	return groups
}

func sameLetters(a, b string) bool {
	if len(a) != len(b) {
		return false
	}
	var count [256]int
	for i := range len(a) {
		count[a[i]]++
		count[b[i]]--
	}
	return count == [256]int{}
}

// FirstUnique is the position of the first character that appears only
// once in s, or -1. First count, then look.
func FirstUnique(s string) int {
	count := map[byte]int{}
	for i := range len(s) {
		count[s[i]]++
	}
	for i := range len(s) {
		if count[s[i]] == 1 {
			return i
		}
	}
	return -1
}

// FirstUniqueBrute counts each character again for every position.
func FirstUniqueBrute(s string) int {
	for i := range len(s) {
		n := 0
		for j := range len(s) {
			if s[j] == s[i] {
				n++
			}
		}
		if n == 1 {
			return i
		}
	}
	return -1
}

// CountSums counts the runs of nums that add up to k. A run from i+1 to
// j adds up to k when prefix(j) - prefix(i) == k, so for each prefix we
// ask how many earlier prefixes were exactly k smaller.
func CountSums(nums []int, k int) int {
	seen := map[int]int{0: 1} // prefix sum -> how often; the empty prefix
	total, prefix := 0, 0
	for _, n := range nums {
		prefix += n
		total += seen[prefix-k]
		seen[prefix]++
	}
	return total
}

// CountSumsBrute adds up every run.
func CountSumsBrute(nums []int, k int) int {
	total := 0
	for i := range nums {
		sum := 0
		for j := i; j < len(nums); j++ {
			sum += nums[j]
			if sum == k {
				total++
			}
		}
	}
	return total
}
