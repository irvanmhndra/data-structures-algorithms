package heaps

import (
	"math/rand/v2"
	"slices"
	"testing"
	"time"
)

func medianBrute(s []int) float64 {
	c := slices.Sorted(slices.Values(s))
	n := len(c)
	if n%2 == 1 {
		return float64(c[n/2])
	}
	return float64(c[n/2-1]+c[n/2]) / 2
}

func TestAgainstBruteForce(t *testing.T) {
	r := rand.New(rand.NewPCG(1, 2))
	for range 20000 {
		nums := make([]int, r.IntN(30))
		for i := range nums {
			nums[i] = r.IntN(50) - 10
		}
		// Push everything, pop everything: must come out sorted.
		h := &Heap{}
		for _, v := range nums {
			h.Push(v)
		}
		got := []int{}
		for h.Len() > 0 {
			got = append(got, h.Pop())
		}
		want := slices.Sorted(slices.Values(nums))
		if !slices.Equal(got, want) {
			t.Fatalf("heap %v: %v", nums, got)
		}
		k := r.IntN(len(nums) + 2)
		desc := slices.Clone(want)
		slices.Reverse(desc)
		if g := TopK(nums, k); !slices.Equal(g, desc[:min(k, len(desc))]) {
			t.Fatalf("top %d of %v: %v", k, nums, g)
		}
		lists := make([][]int, r.IntN(6))
		all := []int{}
		for i := range lists {
			l := make([]int, r.IntN(6))
			for j := range l {
				l[j] = r.IntN(30)
			}
			slices.Sort(l)
			lists[i] = l
			all = append(all, l...)
		}
		slices.Sort(all)
		if g := MergeK(lists); !slices.Equal(g, all) {
			t.Fatalf("merge %v: %v", lists, g)
		}
		var m Median
		for i, v := range nums {
			m.Add(v)
			if m.Get() != medianBrute(nums[:i+1]) {
				t.Fatalf("median of %v: %v", nums[:i+1], m.Get())
			}
		}
	}
}

var sink int
var fsink float64

func timeIt(runs int, f func()) time.Duration {
	best := time.Hour
	for range runs {
		start := time.Now()
		f()
		best = min(best, time.Since(start))
	}
	return best
}

func TestGrowth(t *testing.T) {
	if testing.Short() {
		t.Skip()
	}
	r := rand.New(rand.NewPCG(3, 4))
	n := 1_000_000
	nums := make([]int, n)
	for i := range nums {
		nums[i] = r.Int()
	}
	for _, k := range []int{10, 1000, 100_000} {
		heap := timeIt(3, func() { sink = TopK(nums, k)[0] })
		sorted := timeIt(3, func() {
			c := slices.Clone(nums)
			slices.Sort(c)
			sink = c[n-1]
		})
		t.Logf("top %d of 1M: heap %v, sort everything %v", k, heap, sorted)
	}
	for _, k := range []int{10, 100, 1000} {
		lists := make([][]int, k)
		per := 1_000_000 / k
		for i := range lists {
			l := make([]int, per)
			for j := range l {
				l[j] = r.IntN(1 << 30)
			}
			slices.Sort(l)
			lists[i] = l
		}
		heap := timeIt(3, func() { sink = len(MergeK(lists)) })
		scan := timeIt(1, func() {
			idx := make([]int, k)
			out := make([]int, 0, 1_000_000)
			for range 1_000_000 {
				best := -1
				for i := range lists {
					if idx[i] < per && (best < 0 || lists[i][idx[i]] < lists[best][idx[best]]) {
						best = i
					}
				}
				out = append(out, lists[best][idx[best]])
				idx[best]++
			}
			sink = len(out)
		})
		concat := timeIt(3, func() {
			all := make([]int, 0, 1_000_000)
			for _, l := range lists {
				all = append(all, l...)
			}
			slices.Sort(all)
			sink = len(all)
		})
		t.Logf("merge %d lists, 1M values: heap %v, check every front %v, concat+sort %v",
			k, heap, scan, concat)
	}
	stream := nums[:100_000]
	two := timeIt(3, func() {
		var m Median
		for _, v := range stream {
			m.Add(v)
			fsink = m.Get()
		}
	})
	ins := timeIt(1, func() {
		s := []int{}
		for _, v := range stream {
			i, _ := slices.BinarySearch(s, v)
			s = slices.Insert(s, i, v)
			fsink = float64(s[len(s)/2])
		}
	})
	t.Logf("running median of 100k: two heaps %v, sorted slice insert %v", two, ins)
}
