package hashing

import (
	"math/rand/v2"
	"runtime"
	"slices"
	"testing"
	"time"
)

func TestAgainstBruteForce(t *testing.T) {
	r := rand.New(rand.NewPCG(1, 2))
	for range 20000 {
		nums := make([]int, r.IntN(25))
		for i := range nums {
			nums[i] = r.IntN(31) - 15
		}
		target := r.IntN(41) - 20
		i, j := TwoSum(nums, target)
		bi, _ := TwoSumBrute(nums, target)
		if (i == -1) != (bi == -1) {
			t.Fatalf("two sum %v %d: %d,%d vs brute %d", nums, target, i, j, bi)
		}
		if i != -1 && (i >= j || nums[i]+nums[j] != target) {
			t.Fatalf("two sum %v %d: wrong pair %d,%d", nums, target, i, j)
		}
		d := HasDuplicate(nums)
		if d != HasDuplicateBrute(nums) || d != HasDuplicateSorted(nums) {
			t.Fatalf("duplicate %v", nums)
		}
		k := r.IntN(21) - 10
		if a, b := CountSums(nums, k), CountSumsBrute(nums, k); a != b {
			t.Fatalf("count sums %v %d: %d vs %d", nums, k, a, b)
		}
		b := make([]byte, r.IntN(15))
		for x := range b {
			b[x] = byte('a' + r.IntN(4))
		}
		if a, c := FirstUnique(string(b)), FirstUniqueBrute(string(b)); a != c {
			t.Fatalf("first unique %q: %d vs %d", b, a, c)
		}
		words := make([]string, r.IntN(10))
		for x := range words {
			w := make([]byte, 1+r.IntN(3))
			for y := range w {
				w[y] = byte('a' + r.IntN(3))
			}
			words[x] = string(w)
		}
		g1, g2 := GroupAnagrams(words), GroupAnagramsBrute(words)
		if !slices.EqualFunc(g1, g2, slices.Equal) {
			t.Fatalf("anagrams %v: %v vs %v", words, g1, g2)
		}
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
		r := rand.New(rand.NewPCG(3, uint64(n)))
		nums := make([]int, n)
		for i := range nums {
			nums[i] = 2 * r.IntN(1_000_000_000) // even: an odd target never hits
		}
		uniq := make([]int, n)
		for i := range uniq {
			uniq[i] = i * 7
		}
		r.Shuffle(n, func(i, j int) { uniq[i], uniq[j] = uniq[j], uniq[i] })
		a := timeIt(func() { TwoSum(nums, 1) })
		b := timeIt(func() { TwoSumBrute(nums, 1) })
		c := timeIt(func() { HasDuplicate(uniq) })
		d := timeIt(func() { HasDuplicateSorted(uniq) })
		e := timeIt(func() { HasDuplicateBrute(uniq) })
		small := make([]int, n)
		for i := range small {
			small[i] = r.IntN(11) - 5
		}
		f := timeIt(func() { CountSums(small, 7) })
		g := timeIt(func() { CountSumsBrute(small, 7) })
		t.Logf("n=%d two sum map %v pairs %v | duplicates set %v sort %v pairs %v | count sums %v vs %v",
			n, a, b, c, d, e, f, g)
	}
}

// How much memory does the map cost? Run with -run Memory -v.
func TestMemory(t *testing.T) {
	if testing.Short() {
		t.Skip()
	}
	for _, n := range []int{1_000_000} {
		nums := make([]int, n)
		for i := range nums {
			nums[i] = i
		}
		var before, after runtime.MemStats
		runtime.GC()
		runtime.ReadMemStats(&before)
		seen := map[int]int{}
		for i, v := range nums {
			seen[v] = i
		}
		runtime.GC()
		runtime.ReadMemStats(&after)
		mb := float64(after.HeapAlloc-before.HeapAlloc) / 1e6
		t.Logf("%d ints in a slice: %.1f MB; in a map[int]int: %.1f MB (%d)",
			n, float64(n*8)/1e6, mb, len(seen))
	}
}
