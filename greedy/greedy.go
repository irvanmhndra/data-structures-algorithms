// Package greedy holds part 14: interval problems solved greedily
// (merging, meeting rooms, most meetings), and prefix sums.
package greedy

import "sort"

// Interval is a meeting from Start to End.
type Interval struct{ Start, End int }

// Merge joins intervals that overlap or touch (closed intervals).
func Merge(in []Interval) []Interval {
	a := append([]Interval(nil), in...)
	sort.Slice(a, func(i, j int) bool { return a[i].Start < a[j].Start })
	out := []Interval{}
	for _, x := range a {
		if n := len(out); n > 0 && x.Start <= out[n-1].End {
			out[n-1].End = max(out[n-1].End, x.End)
		} else {
			out = append(out, x)
		}
	}
	return out
}

// Rooms returns how many rooms the meetings need at once. A meeting
// [Start, End) frees its room at End, so one can start right then.
func Rooms(in []Interval) int {
	starts := make([]int, len(in))
	ends := make([]int, len(in))
	for i, x := range in {
		starts[i], ends[i] = x.Start, x.End
	}
	sort.Ints(starts)
	sort.Ints(ends)
	busy, most, e := 0, 0, 0
	for _, s := range starts {
		for e < len(ends) && ends[e] <= s {
			busy-- // a meeting ended before this one starts
			e++
		}
		busy++
		most = max(most, busy)
	}
	return most
}

// MostMeetings returns how many non-overlapping meetings [Start, End)
// fit in one room: always take the one that ends first.
func MostMeetings(in []Interval) int {
	a := append([]Interval(nil), in...)
	sort.Slice(a, func(i, j int) bool { return a[i].End < a[j].End })
	count, free := 0, -1<<62
	for _, x := range a {
		if x.Start >= free {
			count++
			free = x.End
		}
	}
	return count
}

// mostMeetingsBy is the same greedy with another order, for comparing.
func mostMeetingsBy(in []Interval, less func(a, b Interval) bool) int {
	a := append([]Interval(nil), in...)
	sort.Slice(a, func(i, j int) bool { return less(a[i], a[j]) })
	chosen := []Interval{}
	for _, x := range a {
		ok := true
		for _, c := range chosen {
			if x.Start < c.End && c.Start < x.End {
				ok = false
				break
			}
		}
		if ok {
			chosen = append(chosen, x)
		}
	}
	return len(chosen)
}

// EarliestStart picks meetings by start time.
func EarliestStart(in []Interval) int {
	return mostMeetingsBy(in, func(a, b Interval) bool { return a.Start < b.Start })
}

// Shortest picks the shortest meetings first.
func Shortest(in []Interval) int {
	return mostMeetingsBy(in, func(a, b Interval) bool { return a.End-a.Start < b.End-b.Start })
}

// Prefix returns p where p[i] is the sum of nums[:i]; the sum of
// nums[l:r] is p[r] - p[l].
func Prefix(nums []int) []int {
	p := make([]int, len(nums)+1)
	for i, v := range nums {
		p[i+1] = p[i] + v
	}
	return p
}

// CountSumK counts the subarrays that add up to k: a subarray ending
// here sums to k when an earlier prefix equals this prefix minus k.
func CountSumK(nums []int, k int) int {
	seen := map[int]int{0: 1} // the empty prefix
	sum, count := 0, 0
	for _, v := range nums {
		sum += v
		count += seen[sum-k]
		seen[sum]++
	}
	return count
}
