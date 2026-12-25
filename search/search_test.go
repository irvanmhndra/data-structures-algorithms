package search

import (
	"math/rand/v2"
	"slices"
	"testing"
	"time"
)

func TestAgainstBruteForce(t *testing.T) {
	r := rand.New(rand.NewPCG(1, 2))
	for range 20000 {
		a := make([]int, r.IntN(15))
		for i := range a {
			a[i] = r.IntN(25)
		}
		slices.Sort(a)
		target := r.IntN(27) - 1
		// Search may return any copy of target, so compare the value.
		got := Search(a, target)
		if (got == -1) != (SearchBrute(a, target) == -1) || got != -1 && a[got] != target {
			t.Fatalf("search %v %d: %d", a, target, got)
		}
		if g, w := LowerBound(a, target), LowerBoundBrute(a, target); g != w {
			t.Fatalf("lower bound %v %d: %d, want %d", a, target, g, w)
		}
		want := 0
		for _, v := range a {
			if v == target {
				want++
			}
		}
		if g := Count(a, target); g != want {
			t.Fatalf("count %v %d: %d, want %d", a, target, g, want)
		}
		w := make([]int, 1+r.IntN(10))
		for i := range w {
			w[i] = 1 + r.IntN(9)
		}
		days := 1 + r.IntN(len(w)+1)
		if g, b := MinCapacity(w, days), MinCapacityBrute(w, days); g != b {
			t.Fatalf("capacity %v %d: %d, want %d", w, days, g, b)
		}
	}
}

var sink int

func perQuery(f func()) time.Duration {
	best := time.Hour
	for range 3 {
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
	for _, n := range []int{8, 64, 1_000, 100_000, 1_000_000} {
		a := make([]int, n)
		for i := range a {
			a[i] = 2 * i
		}
		const q = 2000
		targets := make([]int, q)
		for i := range targets {
			targets[i] = r.IntN(2 * n)
		}
		lin := perQuery(func() {
			for _, x := range targets {
				sink += SearchBrute(a, x)
			}
		})
		bin := perQuery(func() {
			for _, x := range targets {
				sink += Search(a, x)
			}
		})
		// The most steps any search takes, measured by trying them all.
		steps := 0
		for x := -1; x <= 2*n; x++ {
			if n > 100_000 && x > 4096 {
				break // the longest path is near the start too
			}
			lo, hi, s := 0, n-1, 0
			for lo <= hi {
				s++
				mid := lo + (hi-lo)/2
				if a[mid] == x {
					break
				} else if a[mid] < x {
					lo = mid + 1
				} else {
					hi = mid - 1
				}
			}
			steps = max(steps, s)
		}
		t.Logf("n=%d per search: look at all %v, binary %v; at most %d steps",
			n, lin/q, bin/q, steps)
	}
	w := make([]int, 10_000)
	for i := range w {
		w[i] = 1 + r.IntN(500)
	}
	var c1, c2 int
	start := time.Now()
	c1 = MinCapacityBrute(w, 50)
	brute := time.Since(start)
	fast := perQuery(func() { c2 = MinCapacity(w, 50) })
	t.Logf("capacity, 10k packages in 50 days: try each %v, binary %v (answer %d %d)",
		brute, fast, c1, c2)
}
