package arrays

import (
	"math/rand/v2"
	"slices"
	"testing"
	"time"
)

func TestAgainstBruteForce(t *testing.T) {
	r := rand.New(rand.NewPCG(1, 2))
	for range 20000 {
		n := 1 + r.IntN(30)
		nums := make([]int, n)
		for i := range nums {
			nums[i] = r.IntN(41) - 20
		}
		if a, b := MaxSubarray(nums), MaxSubarrayBrute(nums); a != b {
			t.Fatalf("max subarray %v: %d, brute %d", nums, a, b)
		}

		zeros := slices.Clone(nums)
		for i := range zeros {
			if r.IntN(3) == 0 {
				zeros[i] = 0
			}
		}
		want := []int{}
		for _, v := range zeros {
			if v != 0 {
				want = append(want, v)
			}
		}
		for len(want) < len(zeros) {
			want = append(want, 0)
		}
		MoveZeroes(zeros)
		if !slices.Equal(zeros, want) {
			t.Fatalf("move zeroes: got %v want %v", zeros, want)
		}

		slices.Sort(nums)
		target := r.IntN(81) - 40
		i, j := TwoSumSorted(nums, target)
		bi, _ := TwoSumBrute(nums, target)
		if (i == -1) != (bi == -1) {
			t.Fatalf("two sum %v %d: %d,%d vs brute %d", nums, target, i, j, bi)
		}
		if i != -1 && (i >= j || nums[i]+nums[j] != target) {
			t.Fatalf("two sum %v %d: wrong pair %d,%d", nums, target, i, j)
		}

		b := make([]byte, r.IntN(25))
		for k := range b {
			b[k] = byte('a' + r.IntN(5))
		}
		if a, c := LongestUnique(string(b)), LongestUniqueBrute(string(b)); a != c {
			t.Fatalf("longest unique %q: %d, brute %d", b, a, c)
		}
	}
	if LongestUnique("") != 0 {
		t.Fatal("empty string")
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

// Prints how the two approaches grow. Run with -run Growth -v.
func TestGrowth(t *testing.T) {
	if testing.Short() {
		t.Skip()
	}
	for _, n := range []int{1_000, 10_000, 100_000} {
		nums := make([]int, n)
		for i := range nums {
			nums[i] = 2 * i // even numbers: an odd target never matches
		}
		var x, y int
		fast := timeIt(func() { x, _ = TwoSumSorted(nums, 1) })
		slow := timeIt(func() { y, _ = TwoSumBrute(nums, 1) })
		mixed := make([]int, n)
		for i := range mixed {
			mixed[i] = (i*7919)%201 - 100
		}
		kf := timeIt(func() { x = MaxSubarray(mixed) })
		ks := timeIt(func() { y = MaxSubarrayBrute(mixed) })
		t.Logf("n=%d two sum: %v vs %v | max subarray: %v vs %v (%d %d)",
			n, fast, slow, kf, ks, x, y)
	}
	for _, n := range []int{1_000, 10_000, 100_000} {
		b := make([]byte, n)
		for i := range b {
			b[i] = byte(32 + (i*7)%95) // all 95 printable characters
		}
		s := string(b)
		fast := timeIt(func() { LongestUnique(s) })
		slow := timeIt(func() { LongestUniqueBrute(s) })
		t.Logf("n=%d longest unique: %v vs %v", n, fast, slow)
	}
}
