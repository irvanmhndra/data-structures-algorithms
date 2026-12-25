// Package arrays holds the array patterns of part 1: two pointers from
// both ends, a slow and a fast pointer, and a sliding window.
package arrays

// TwoSumSorted finds two positions in a sorted slice whose values add up
// to target, or -1, -1. One pointer starts at each end.
func TwoSumSorted(nums []int, target int) (int, int) {
	left, right := 0, len(nums)-1
	for left < right {
		sum := nums[left] + nums[right]
		switch {
		case sum == target:
			return left, right
		case sum < target:
			left++ // need more: the smallest value can't be part of it
		default:
			right-- // need less: the largest value can't be part of it
		}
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

// MoveZeroes moves all zeroes to the end, keeping the order of the rest.
// slow is where the next non-zero value goes.
func MoveZeroes(nums []int) {
	slow := 0
	for fast := range nums {
		if nums[fast] != 0 {
			nums[slow], nums[fast] = nums[fast], nums[slow]
			slow++
		}
	}
}

// LongestUnique is the length of the longest part of s without a
// repeated character. The window s[left:right+1] never has repeats.
func LongestUnique(s string) int {
	last := map[byte]int{} // where each character was seen last
	best, left := 0, 0
	for right := 0; right < len(s); right++ {
		if i, seen := last[s[right]]; seen && i >= left {
			left = i + 1 // jump past the earlier copy
		}
		last[s[right]] = right
		best = max(best, right-left+1)
	}
	return best
}

// LongestUniqueBrute checks every start and grows until a repeat.
func LongestUniqueBrute(s string) int {
	best := 0
	for start := range len(s) {
		seen := map[byte]bool{}
		for end := start; end < len(s) && !seen[s[end]]; end++ {
			seen[s[end]] = true
			best = max(best, end-start+1)
		}
	}
	return best
}

// MaxSubarray is the largest sum of a non-empty run of nums (Kadane).
// current is the best sum of a run that ends here.
func MaxSubarray(nums []int) int {
	best, current := nums[0], nums[0]
	for _, n := range nums[1:] {
		current = max(n, current+n) // extend the run, or start again
		best = max(best, current)
	}
	return best
}

// MaxSubarrayBrute adds up every run.
func MaxSubarrayBrute(nums []int) int {
	best := nums[0]
	for i := range nums {
		sum := 0
		for j := i; j < len(nums); j++ {
			sum += nums[j]
			best = max(best, sum)
		}
	}
	return best
}
