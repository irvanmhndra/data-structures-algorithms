// Command trace runs the examples of part 1 and prints every step as a
// markdown table, so the tables in the article come from a real run.
package main

import (
	"arrays"
	"fmt"
	"slices"
)

func twoSum(nums []int, target int) {
	fmt.Printf("\nTwo sum %v, target %d\n\n", nums, target)
	fmt.Println("| Step | left | right | Sum | So |")
	fmt.Println("|---|---|---|---|---|")
	left, right, step := 0, len(nums)-1, 1
	for left < right {
		sum := nums[left] + nums[right]
		so := ""
		switch {
		case sum == target:
			so = "found"
		case sum < target:
			so = "too small: left moves right"
		default:
			so = "too big: right moves left"
		}
		fmt.Printf("| %d | %d (%d) | %d (%d) | %d | %s |\n", step, left,
			nums[left], right, nums[right], sum, so)
		if sum == target {
			return
		} else if sum < target {
			left++
		} else {
			right--
		}
		step++
	}
}

func moveZeroes(nums []int) {
	fmt.Printf("\nMove zeroes %v\n\n", nums)
	fmt.Println("| fast | Value | So | slow after | Array |")
	fmt.Println("|---|---|---|---|---|")
	slow := 0
	for fast := range nums {
		so := "zero: skip"
		v := nums[fast]
		if v != 0 {
			nums[slow], nums[fast] = nums[fast], nums[slow]
			so = fmt.Sprintf("swap positions %d and %d", slow, fast)
			if slow == fast {
				so = "already in place"
			}
			slow++
		}
		fmt.Printf("| %d | %d | %s | %d | %v |\n", fast, v, so, slow, nums)
	}
}

func longest(s string) {
	fmt.Printf("\nLongest unique %q\n\n", s)
	fmt.Println("| right | Char | Seen at | left | Window | best |")
	fmt.Println("|---|---|---|---|---|---|")
	last := map[byte]int{}
	best, left := 0, 0
	for right := 0; right < len(s); right++ {
		seenAt := "–"
		if i, ok := last[s[right]]; ok {
			seenAt = fmt.Sprint(i)
			if i >= left {
				left = i + 1
			} else {
				seenAt += " (before the window)"
			}
		}
		last[s[right]] = right
		best = max(best, right-left+1)
		fmt.Printf("| %d | %c | %s | %d | %s | %d |\n", right, s[right],
			seenAt, left, s[left:right+1], best)
	}
}

func kadane(nums []int) {
	fmt.Printf("\nMax subarray %v\n\n", nums)
	fmt.Println("| n | Extend | Start again | current | best |")
	fmt.Println("|---|---|---|---|---|")
	best, current := nums[0], nums[0]
	fmt.Printf("| %d | | | %d | %d |\n", nums[0], current, best)
	for _, n := range nums[1:] {
		ext := current + n
		current = max(n, ext)
		best = max(best, current)
		fmt.Printf("| %d | %d | %d | %d | %d |\n", n, ext, n, current, best)
	}
}

func main() {
	twoSum([]int{1, 3, 4, 6, 8, 11}, 10)
	moveZeroes([]int{0, 1, 0, 3, 12})
	longest("pwwkew")
	longest("abba")
	kadane([]int{-2, 1, -3, 4, -1, 2, 1, -5, 4})

	// The tables must end where the real functions end.
	i, j := arrays.TwoSumSorted([]int{1, 3, 4, 6, 8, 11}, 10)
	z := []int{0, 1, 0, 3, 12}
	arrays.MoveZeroes(z)
	ok := i == 2 && j == 3 && slices.Equal(z, []int{1, 3, 12, 0, 0}) &&
		arrays.LongestUnique("pwwkew") == 3 &&
		arrays.LongestUnique("abba") == 2 &&
		arrays.MaxSubarray([]int{-2, 1, -3, 4, -1, 2, 1, -5, 4}) == 6
	if !ok {
		panic("a table doesn't match the real function")
	}
	fmt.Println("\nall tables match the real functions")
}
