// Command trace runs the examples of part 14 and prints every step. It
// panics if a result differs from the real code.
package main

import (
	"fmt"
	"greedy"
	"slices"
	"sort"
	"strings"
)

type iv = greedy.Interval

func s(x iv) string { return fmt.Sprintf("%d–%d", x.Start, x.End) }

func main() {
	in := []iv{{Start: 1, End: 3}, {Start: 8, End: 10}, {Start: 2, End: 6}, {Start: 15, End: 18}, {Start: 6, End: 7}}
	a := slices.Clone(in)
	sort.Slice(a, func(i, j int) bool { return a[i].Start < a[j].Start })
	out := []iv{}
	fmt.Printf("\n| Next (sorted by start) | Overlaps the last? | Merged so far |\n|---|---|---|\n")
	for _, x := range a {
		how := "no: start a new one"
		if n := len(out); n > 0 && x.Start <= out[n-1].End {
			how = fmt.Sprintf("yes: %d ≤ %d, extend", x.Start, out[n-1].End)
			out[n-1].End = max(out[n-1].End, x.End)
		} else {
			out = append(out, x)
		}
		parts := []string{}
		for _, o := range out {
			parts = append(parts, s(o))
		}
		fmt.Printf("| %s | %s | %s |\n", s(x), how, strings.Join(parts, ", "))
	}
	if !slices.Equal(out, greedy.Merge(in)) {
		panic("merge")
	}

	meet := []iv{{Start: 9, End: 10}, {Start: 9, End: 12}, {Start: 10, End: 11}, {Start: 11, End: 13}, {Start: 12, End: 14}}
	starts, ends := []int{}, []int{}
	for _, m := range meet {
		starts, ends = append(starts, m.Start), append(ends, m.End)
	}
	sort.Ints(starts)
	sort.Ints(ends)
	fmt.Printf("\n| Meeting starts at | Ended by then | Rooms in use | Most so far |\n|---|---|---|---|\n")
	busy, most, e := 0, 0, 0
	for _, st := range starts {
		freed := []string{}
		for e < len(ends) && ends[e] <= st {
			busy--
			freed = append(freed, fmt.Sprint(ends[e]))
			e++
		}
		busy++
		most = max(most, busy)
		f := "–"
		if len(freed) > 0 {
			f = "the one ending at " + strings.Join(freed, ", ")
		}
		fmt.Printf("| %d | %s | %d | %d |\n", st, f, busy, most)
	}
	if most != greedy.Rooms(meet) {
		panic("rooms")
	}

	day := []iv{{Start: 1, End: 10}, {Start: 2, End: 4}, {Start: 3, End: 5}, {Start: 4, End: 6}, {Start: 6, End: 8}, {Start: 9, End: 11}}
	b := slices.Clone(day)
	sort.Slice(b, func(i, j int) bool { return b[i].End < b[j].End })
	fmt.Printf("\n| Meeting (by end) | Room free from | Take? |\n|---|---|---|\n")
	free, count := -1, 0
	for _, x := range b {
		f := "start"
		if free >= 0 {
			f = fmt.Sprint(free)
		}
		take := "no: overlaps"
		if x.Start >= free {
			take = "yes"
			count++
			free = x.End
		}
		fmt.Printf("| %s | %s | %s |\n", s(x), f, take)
	}
	if count != greedy.MostMeetings(day) {
		panic("most")
	}
	fmt.Printf("\nby end %d, earliest start %d, shortest first %d\n", count, greedy.EarliestStart(day), greedy.Shortest(day))
	bad := []iv{{Start: 1, End: 5}, {Start: 4, End: 7}, {Start: 6, End: 10}}
	fmt.Printf("shortest-first trap %v: best %d, shortest %d\n", bad, greedy.MostMeetings(bad), greedy.Shortest(bad))

	nums := []int{3, -1, 4, 1, -5, 9}
	p := greedy.Prefix(nums)
	fmt.Printf("\nnums %v prefix %v; sum of nums[1:4] = %d - %d = %d\n", nums, p, p[4], p[1], p[4]-p[1])
	k := 4
	fmt.Printf("\n| Value | Running sum | Looking for sum − %d | Seen that many times | Count |\n|---|---|---|---|---|\n", k)
	seen := map[int]int{0: 1}
	sum, c := 0, 0
	for _, v := range nums {
		sum += v
		hits := seen[sum-k]
		c += hits
		seen[sum]++
		fmt.Printf("| %d | %d | %d | %d | %d |\n", v, sum, sum-k, hits, c)
	}
	if c != greedy.CountSumK(nums, k) {
		panic("sum k")
	}
	fmt.Println("\nall tables match the real code")
}
