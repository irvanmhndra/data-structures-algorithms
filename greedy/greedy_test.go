package greedy

import (
	"math/rand/v2"
	"slices"
	"testing"
	"time"
)

func randIntervals(r *rand.Rand, n, span int) []Interval {
	a := make([]Interval, n)
	for i := range a {
		s := r.IntN(span)
		a[i] = Interval{s, s + 1 + r.IntN(span/4+1)}
	}
	return a
}

func TestAgainstBruteForce(t *testing.T) {
	r := rand.New(rand.NewPCG(1, 2))
	for range 5000 {
		in := randIntervals(r, r.IntN(10), 40)
		if got, want := Merge(in), mergeBrute(in); !slices.Equal(got, want) {
			t.Fatalf("merge %v: %v, want %v", in, got, want)
		}
		if got, want := Rooms(in), roomsBrute(in); got != want {
			t.Fatalf("rooms %v: %d, want %d", in, got, want)
		}
		if got, want := MostMeetings(in), mostMeetingsBrute(in); got != want {
			t.Fatalf("most %v: %d, want %d", in, got, want)
		}
		nums := make([]int, r.IntN(15))
		for i := range nums {
			nums[i] = r.IntN(7) - 3
		}
		k := r.IntN(7) - 3
		if got, want := CountSumK(nums, k), countSumKBrute(nums, k); got != want {
			t.Fatalf("sum k %v %d: %d, want %d", nums, k, got, want)
		}
		p := Prefix(nums)
		for l := 0; l <= len(nums); l++ {
			for rr := l; rr <= len(nums); rr++ {
				s := 0
				for _, v := range nums[l:rr] {
					s += v
				}
				if p[rr]-p[l] != s {
					t.Fatalf("prefix %v [%d,%d)", nums, l, rr)
				}
			}
		}
	}
}

func TestGrowth(t *testing.T) {
	if testing.Short() {
		t.Skip()
	}
	r := rand.New(rand.NewPCG(3, 4))
	big := randIntervals(r, 1_000_000, 100_000_000)
	start := time.Now()
	m := Merge(big)
	t.Logf("merge 1,000,000 intervals: %v, %d left", time.Since(start), len(m))
	start = time.Now()
	t.Logf("rooms for 1,000,000 meetings: %d, %v", Rooms(big), time.Since(start))
	start = time.Now()
	t.Logf("most meetings of 1,000,000: %d, %v", MostMeetings(big), time.Since(start))
	small := randIntervals(r, 22, 100)
	start = time.Now()
	b := mostMeetingsBrute(small)
	t.Logf("most of 22 meetings: brute %d in %v, greedy %d", b, time.Since(start), MostMeetings(small))
	wrongStart, wrongShort, total := 0, 0, 10_000
	for range total {
		in := randIntervals(r, 8, 30)
		best := MostMeetings(in)
		if EarliestStart(in) < best {
			wrongStart++
		}
		if Shortest(in) < best {
			wrongShort++
		}
	}
	t.Logf("of %d random days: earliest start wrong %d, shortest first wrong %d", total, wrongStart, wrongShort)
	nums := make([]int, 1_000_000)
	for i := range nums {
		nums[i] = r.IntN(201) - 100
	}
	qs := make([][2]int, 100_000)
	for i := range qs {
		a, b := r.IntN(len(nums)), r.IntN(len(nums))
		qs[i] = [2]int{min(a, b), max(a, b)}
	}
	start = time.Now()
	p := Prefix(nums)
	s1 := 0
	for _, q := range qs {
		s1 += p[q[1]] - p[q[0]]
	}
	pt := time.Since(start)
	start = time.Now()
	s2 := 0
	for _, q := range qs {
		for _, v := range nums[q[0]:q[1]] {
			s2 += v
		}
	}
	if s1 != s2 {
		t.Fatal("range sums disagree")
	}
	t.Logf("100,000 range sums on 1,000,000 numbers: prefix %v, add up each %v", pt, time.Since(start))
	small2 := nums[:20_000]
	start = time.Now()
	c1 := CountSumK(small2, 50)
	ct := time.Since(start)
	start = time.Now()
	if countSumKBrute(small2, 50) != c1 {
		t.Fatal("sum k disagrees")
	}
	t.Logf("subarrays summing to 50 in 20,000 numbers: %d, prefix+map %v, every pair %v", c1, ct, time.Since(start))
}
