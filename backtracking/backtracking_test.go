package backtracking

import (
	"math/rand/v2"
	"slices"
	"testing"
	"time"
)

func key(s [][]int) []string {
	out := []string{}
	for _, x := range s {
		b := []byte{}
		for _, v := range x {
			b = append(b, byte(v), ',')
		}
		out = append(out, string(b))
	}
	slices.Sort(out)
	return out
}

func TestAgainstBruteForce(t *testing.T) {
	r := rand.New(rand.NewPCG(1, 2))
	for range 3000 {
		n := r.IntN(8)
		nums := r.Perm(20)[:n]
		if !slices.Equal(key(Subsets(nums)), key(SubsetsBits(nums))) {
			t.Fatalf("subsets %v", nums)
		}
		if n > 6 {
			continue
		}
		perms := Permutations(nums)
		want := 1
		for i := 2; i <= n; i++ {
			want *= i
		}
		k := key(perms)
		if len(perms) != want || len(slices.Compact(slices.Clone(k))) != want {
			t.Fatalf("permutations of %v: %d, want %d distinct", nums, len(perms), want)
		}
		sorted := slices.Sorted(slices.Values(nums))
		for _, p := range perms {
			if !slices.Equal(slices.Sorted(slices.Values(p)), sorted) {
				t.Fatalf("%v is not a permutation of %v", p, nums)
			}
		}
	}
	for n := range 9 {
		var nodes int
		if g, w := Queens(n, &nodes), QueensBrute(n); g != w {
			t.Fatalf("queens %d: %d, want %d", n, g, w)
		}
	}
	var calls int
	if Fib(20, &calls) != 6765 || calls != 21891 {
		t.Fatalf("fib 20: calls %d", calls)
	}
}

func TestGrowth(t *testing.T) {
	if testing.Short() {
		t.Skip()
	}
	for _, n := range []int{10, 20, 30, 40} {
		var calls int
		start := time.Now()
		Fib(n, &calls)
		t.Logf("fib(%d): %d calls, %v", n, calls, time.Since(start))
	}
	for _, n := range []int{10, 15, 20} {
		start := time.Now()
		s := Subsets(make([]int, n))
		t.Logf("subsets n=%d: %d, %v", n, len(s), time.Since(start))
	}
	for _, n := range []int{8, 9, 10} {
		start := time.Now()
		p := Permutations(r(n))
		t.Logf("permutations n=%d: %d, %v", n, len(p), time.Since(start))
	}
	for _, n := range []int{6, 8, 10, 12} {
		var nodes int
		start := time.Now()
		c := Queens(n, &nodes)
		bt := time.Since(start)
		brute := "skipped"
		if n <= 8 {
			start = time.Now()
			QueensBrute(n)
			brute = time.Since(start).String()
		}
		boards := 1
		for range n {
			boards *= n
		}
		t.Logf("queens n=%d: %d solutions; backtracking %d placements %v; brute %d boards %s",
			n, c, nodes, bt, boards, brute)
	}
}

func r(n int) []int {
	out := make([]int, n)
	for i := range out {
		out[i] = i
	}
	return out
}
