package lists

import (
	"math/rand/v2"
	"runtime"
	"slices"
	"testing"
	"time"
)

func randomSorted(r *rand.Rand) []int {
	v := make([]int, r.IntN(12))
	for i := range v {
		v[i] = r.IntN(20)
	}
	slices.Sort(v)
	return v
}

func TestAgainstSlices(t *testing.T) {
	r := rand.New(rand.NewPCG(1, 2))
	for range 20000 {
		v := randomSorted(r)
		rev := slices.Clone(v)
		slices.Reverse(rev)
		if got := ToSlice(Reverse(FromSlice(v))); !slices.Equal(got, rev) {
			t.Fatalf("reverse %v: %v", v, got)
		}
		if len(v) > 0 {
			nodes := []*Node{}
			head := FromSlice(v)
			for n := head; n != nil; n = n.Next {
				nodes = append(nodes, n)
			}
			if Middle(head) != nodes[len(v)/2] {
				t.Fatalf("middle of %v", v)
			}
			// Maybe close a cycle from the last node back to a random one.
			cyc := r.IntN(2) == 0
			if cyc {
				nodes[len(nodes)-1].Next = nodes[r.IntN(len(nodes))]
			}
			if HasCycle(head) != cyc || HasCycleSet(head) != cyc {
				t.Fatalf("cycle %v %v", v, cyc)
			}
		}
		w := randomSorted(r)
		want := append(slices.Clone(v), w...)
		slices.Sort(want)
		if got := ToSlice(Merge(FromSlice(v), FromSlice(w))); !slices.Equal(got, want) {
			t.Fatalf("merge %v %v: %v", v, w, got)
		}
	}
	if Middle(nil) != nil || HasCycle(nil) || Reverse(nil) != nil {
		t.Fatal("empty list")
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

var sink int

func TestGrowth(t *testing.T) {
	if testing.Short() {
		t.Skip()
	}
	for _, n := range []int{1_000, 10_000, 100_000} {
		front := timeIt(func() {
			var head *Node
			for i := range n {
				head = &Node{Val: i, Next: head}
			}
			sink = head.Val
		})
		arr := timeIt(func() {
			s := []int{}
			for i := range n {
				s = append(s, 0)
				copy(s[1:], s)
				s[0] = i
			}
			sink = s[0]
		})
		t.Logf("n=%d add at the front: list %v, array %v", n, front, arr)
	}
	n := 1_000_000
	vals := make([]int, n)
	for i := range vals {
		vals[i] = i
	}
	ordered := FromSlice(vals)
	// The same values, but the nodes linked in a random memory order.
	nodes := make([]*Node, n)
	for i := range nodes {
		nodes[i] = &Node{Val: i}
	}
	r := rand.New(rand.NewPCG(7, 8))
	r.Shuffle(n, func(i, j int) { nodes[i], nodes[j] = nodes[j], nodes[i] })
	for i := 0; i+1 < n; i++ {
		nodes[i].Next = nodes[i+1]
	}
	scattered := nodes[0]
	sum := func(h *Node) func() {
		return func() {
			s := 0
			for x := h; x != nil; x = x.Next {
				s += x.Val
			}
			sink = s
		}
	}
	a := timeIt(func() {
		s := 0
		for _, v := range vals {
			s += v
		}
		sink = s
	})
	b := timeIt(sum(ordered))
	c := timeIt(sum(scattered))
	t.Logf("sum of 1M: array %v, list in order %v, list scattered %v", a, b, c)

	var before, after runtime.MemStats
	runtime.GC()
	runtime.ReadMemStats(&before)
	floyd := timeIt(func() { HasCycle(ordered) })
	runtime.ReadMemStats(&after)
	t.Logf("cycle check 1M: Floyd %v, %d bytes allocated", floyd, after.TotalAlloc-before.TotalAlloc)
	runtime.GC()
	runtime.ReadMemStats(&before)
	set := timeIt(func() { HasCycleSet(ordered) })
	runtime.ReadMemStats(&after)
	t.Logf("cycle check 1M: set %v, %.0f MB allocated (3 runs)", set, float64(after.TotalAlloc-before.TotalAlloc)/1e6)
}
