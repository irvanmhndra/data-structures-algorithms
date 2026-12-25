package trees

import (
	"math/rand/v2"
	"slices"
	"sort"
	"testing"
	"time"
)

// randomTree builds any binary tree shape with random values.
func randomTree(r *rand.Rand, n int) *Node {
	if n == 0 {
		return nil
	}
	left := r.IntN(n)
	return &Node{Val: r.IntN(20), Left: randomTree(r, left), Right: randomTree(r, n-1-left)}
}

func levelsBrute(root *Node) [][]int {
	out := [][]int{}
	var walk func(n *Node, d int)
	walk = func(n *Node, d int) {
		if n == nil {
			return
		}
		if d == len(out) {
			out = append(out, []int{})
		}
		out[d] = append(out[d], n.Val)
		walk(n.Left, d+1)
		walk(n.Right, d+1)
	}
	walk(root, 0)
	return out
}

func depthBrute(root *Node) int {
	return len(levelsBrute(root))
}

func TestAgainstBruteForce(t *testing.T) {
	r := rand.New(rand.NewPCG(1, 2))
	for range 20000 {
		var root *Node
		in := map[int]bool{}
		for range r.IntN(25) {
			v := r.IntN(40)
			root = Insert(root, v)
			in[v] = true
		}
		want := []int{}
		for v := range in {
			want = append(want, v)
		}
		slices.Sort(want)
		if got := InOrder(root); !slices.Equal(got, want) {
			t.Fatalf("in-order %v, want %v", got, want)
		}
		for v := -1; v <= 40; v++ {
			if Contains(root, v) != in[v] {
				t.Fatalf("contains %d", v)
			}
		}
		if !IsBST(root) {
			t.Fatal("a tree built by Insert must be valid")
		}
		any := randomTree(r, r.IntN(8))
		if g, w := LevelOrder(any), levelsBrute(any); !slices.EqualFunc(g, w, slices.Equal) {
			t.Fatalf("levels %v, want %v", g, w)
		}
		if Depth(any) != depthBrute(any) {
			t.Fatal("depth")
		}
		vals := InOrder(any)
		sorted := sort.SliceIsSorted(vals, func(i, j int) bool { return vals[i] <= vals[j] })
		if IsBST(any) != (sorted && len(slices.Compact(slices.Clone(vals))) == len(vals)) {
			t.Fatalf("is bst %v", vals)
		}
	}
	// The children-only check accepts a tree that isn't a search tree.
	bad := &Node{Val: 50, Left: &Node{Val: 30, Right: &Node{Val: 60}}}
	if !IsBSTChildren(bad) || IsBST(bad) {
		t.Fatal("the counterexample should fool only the children check")
	}
}

var sink bool

func TestGrowth(t *testing.T) {
	if testing.Short() {
		t.Skip()
	}
	r := rand.New(rand.NewPCG(3, 4))
	n := 100_000
	keys := r.Perm(n)
	var random, sorted *Node
	start := time.Now()
	for _, k := range keys {
		random = Insert(random, k)
	}
	tr := time.Since(start)
	start = time.Now()
	for k := range n {
		sorted = Insert(sorted, k)
	}
	ts := time.Since(start)
	t.Logf("build %d: random order %v depth %d; sorted order %v depth %d",
		n, tr, Depth(random), ts, Depth(sorted))

	look := make([]int, 10_000)
	for i := range look {
		look[i] = r.IntN(n)
	}
	m := map[int]bool{}
	arr := make([]int, n)
	for k := range n {
		m[k] = true
		arr[k] = k
	}
	timeIt := func(f func(int) bool) time.Duration {
		best := time.Hour
		for range 3 {
			start := time.Now()
			for _, x := range look {
				sink = f(x)
			}
			best = min(best, time.Since(start))
		}
		return best / time.Duration(len(look))
	}
	t.Logf("one lookup: random tree %v, sorted-order tree %v, map %v, binary search %v",
		timeIt(func(x int) bool { return Contains(random, x) }),
		timeIt(func(x int) bool { return Contains(sorted, x) }),
		timeIt(func(x int) bool { return m[x] }),
		timeIt(func(x int) bool { _, ok := slices.BinarySearch(arr, x); return ok }))
}
