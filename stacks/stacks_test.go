package stacks

import (
	"math/rand/v2"
	"slices"
	"testing"
	"time"
)

func TestAgainstBruteForce(t *testing.T) {
	r := rand.New(rand.NewPCG(1, 2))
	for range 20000 {
		b := make([]byte, r.IntN(12))
		for i := range b {
			b[i] = "()[]{}x"[r.IntN(7)]
		}
		if Balanced(string(b)) != BalancedBrute(string(b)) {
			t.Fatalf("balanced %q", b)
		}
		temps := make([]int, r.IntN(20))
		for i := range temps {
			temps[i] = 20 + r.IntN(8)
		}
		if a, c := WarmerIn(temps), WarmerInBrute(temps); !slices.Equal(a, c) {
			t.Fatalf("warmer %v: %v vs %v", temps, a, c)
		}
		var q Queue
		var s SlowQueue
		for range r.IntN(30) {
			if s.items != nil && len(s.items) > 0 && r.IntN(2) == 0 {
				if a, c := q.Pop(), s.Pop(); a != c {
					t.Fatalf("queue pop %d vs %d", a, c)
				}
			} else {
				v := r.IntN(100)
				q.Push(v)
				s.Push(v)
			}
		}
		w := 1 + r.IntN(10)
		rc, rb := NewRecent(w), &RecentBrute{window: w}
		tm := 0
		for range r.IntN(30) {
			tm += r.IntN(4)
			if a, c := rc.Hit(tm), rb.Hit(tm); a != c {
				t.Fatalf("recent window %d at %d: %d vs %d", w, tm, a, c)
			}
		}
	}
	if Balanced("(") || !Balanced("") || Balanced(")(") {
		t.Fatal("edge cases")
	}
}

func timeIt(f func()) time.Duration {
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
	for _, n := range []int{1_000, 10_000, 100_000} {
		temps := make([]int, n)
		for i := range temps {
			temps[i] = 100 - i/100 // slowly colder: the worst case for looking ahead
		}
		a := timeIt(func() { WarmerIn(temps) })
		b := timeIt(func() { WarmerInBrute(temps) })
		c := timeIt(func() {
			var q Queue
			for i := range n {
				q.Push(i)
			}
			for range n {
				q.Pop()
			}
		})
		d := timeIt(func() {
			var q SlowQueue
			for i := range n {
				q.Push(i)
			}
			for range n {
				q.Pop()
			}
		})
		e := timeIt(func() {
			rc := NewRecent(3000)
			for i := range n {
				rc.Hit(i * 10)
			}
		})
		f := timeIt(func() {
			rb := &RecentBrute{window: 3000}
			for i := range n {
				rb.Hit(i * 10)
			}
		})
		t.Logf("n=%d warmer stack %v ahead %v | queue two stacks %v shifting %v | recent queue %v all %v",
			n, a, b, c, d, e, f)
	}
}
