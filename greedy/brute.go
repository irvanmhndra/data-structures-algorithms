package greedy

import "sort"

// mergeBrute marks covered half-steps on a small line and reads runs.
func mergeBrute(in []Interval) []Interval {
	covered := make([]bool, 2*64+1)
	for _, x := range in {
		for p := 2 * x.Start; p <= 2*x.End; p++ {
			covered[p] = true
		}
	}
	out := []Interval{}
	for p := 0; p < len(covered); p++ {
		if covered[p] {
			q := p
			for q+1 < len(covered) && covered[q+1] {
				q++
			}
			out = append(out, Interval{p / 2, q / 2})
			p = q
		}
	}
	return out
}

// roomsBrute counts the meetings running at every moment.
func roomsBrute(in []Interval) int {
	most := 0
	for t := 0; t < 64; t++ {
		n := 0
		for _, x := range in {
			if x.Start <= t && t < x.End {
				n++
			}
		}
		most = max(most, n)
	}
	return most
}

// mostMeetingsBrute tries every subset.
func mostMeetingsBrute(in []Interval) int {
	best := 0
	for mask := 0; mask < 1<<len(in); mask++ {
		s := []Interval{}
		for i, x := range in {
			if mask&(1<<i) != 0 {
				s = append(s, x)
			}
		}
		sort.Slice(s, func(i, j int) bool { return s[i].Start < s[j].Start })
		ok := true
		for i := 1; i < len(s); i++ {
			if s[i].Start < s[i-1].End {
				ok = false
			}
		}
		if ok && len(s) > best {
			best = len(s)
		}
	}
	return best
}

func countSumKBrute(nums []int, k int) int {
	c := 0
	for i := range nums {
		s := 0
		for j := i; j < len(nums); j++ {
			s += nums[j]
			if s == k {
				c++
			}
		}
	}
	return c
}
