// Command trace runs the examples of part 2 and prints every step as a
// markdown table. It panics if a table ends somewhere the real function
// doesn't.
package main

import (
	"fmt"
	"hashing"
	"maps"
	"slices"
	"strings"
)

func show(m map[int]int) string {
	parts := []string{}
	for _, k := range slices.Sorted(maps.Keys(m)) {
		parts = append(parts, fmt.Sprintf("%d→%d", k, m[k]))
	}
	return "{" + strings.Join(parts, ", ") + "}"
}

func twoSum(nums []int, target int) (int, int) {
	fmt.Printf("\nTwo sum %v, target %d\n\n", nums, target)
	fmt.Println("| i | n | Needs | In the map? | Map after |")
	fmt.Println("|---|---|---|---|---|")
	seen := map[int]int{}
	for i, n := range nums {
		if j, ok := seen[target-n]; ok {
			fmt.Printf("| %d | %d | %d | yes, at %d: found | |\n", i, n, target-n, j)
			return j, i
		}
		seen[n] = i
		fmt.Printf("| %d | %d | %d | no | %s |\n", i, n, target-n, show(seen))
	}
	return -1, -1
}

func anagrams(words []string) [][]string {
	fmt.Printf("\nGroup anagrams %q\n\n", words)
	fmt.Println("| Word | Key | New group? | Groups |")
	fmt.Println("|---|---|---|---|")
	index := map[string]int{}
	groups := [][]string{}
	for _, w := range words {
		b := []byte(w)
		slices.Sort(b)
		k := string(b)
		i, ok := index[k]
		if !ok {
			i = len(groups)
			index[k] = i
			groups = append(groups, []string{})
		}
		groups[i] = append(groups[i], w)
		gs := []string{}
		for _, g := range groups {
			gs = append(gs, "["+strings.Join(g, " ")+"]")
		}
		yes := "no"
		if !ok {
			yes = "yes"
		}
		fmt.Printf("| %s | %s | %s | %s |\n", w, k, yes, strings.Join(gs, " "))
	}
	return groups
}

func countSums(nums []int, k int) int {
	fmt.Printf("\nCount sums %v, k %d\n\n", nums, k)
	fmt.Println("| n | prefix | prefix − k | Seen that often | total | Map after |")
	fmt.Println("|---|---|---|---|---|---|")
	seen := map[int]int{0: 1}
	total, prefix := 0, 0
	fmt.Printf("| | 0 | | | 0 | %s |\n", show(seen))
	for _, n := range nums {
		prefix += n
		c := seen[prefix-k]
		total += c
		seen[prefix]++
		fmt.Printf("| %d | %d | %d | %d | %d | %s |\n", n, prefix, prefix-k, c, total, show(seen))
	}
	return total
}

func main() {
	i, j := twoSum([]int{4, 11, 2, 9, 7}, 9)
	g := anagrams([]string{"eat", "tea", "tan", "ate", "nat", "bat"})
	s := "swiss"
	fmt.Printf("\nFirst unique %q\n\n", s)
	count := map[byte]int{}
	for x := range len(s) {
		count[s[x]]++
	}
	fmt.Print("Counts:")
	for _, c := range slices.Sorted(maps.Keys(count)) {
		fmt.Printf(" %c=%d", c, count[c])
	}
	fmt.Println()
	c := countSums([]int{1, -1, 3, 1, 1, 2}, 3)

	a, b := hashing.TwoSum([]int{4, 11, 2, 9, 7}, 9)
	ok := a == i && b == j &&
		slices.EqualFunc(g, hashing.GroupAnagrams([]string{"eat", "tea", "tan", "ate", "nat", "bat"}), slices.Equal) &&
		c == hashing.CountSums([]int{1, -1, 3, 1, 1, 2}, 3) &&
		c == hashing.CountSumsBrute([]int{1, -1, 3, 1, 1, 2}, 3)
	fmt.Println("first unique:", hashing.FirstUnique(s))
	if !ok {
		panic("a table doesn't match the real function")
	}
	fmt.Println("\nall tables match the real functions")
}
