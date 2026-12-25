package dp

import (
	"math/rand/v2"
	"strings"
	"testing"
	"time"
)

func TestAgainstBruteForce(t *testing.T) {
	r := rand.New(rand.NewPCG(1, 2))
	for n := range 30 {
		var c1, c2 int
		a, b, c := ClimbNaive(n, &c1), ClimbMemo(n, map[int]int{}, &c2), Climb(n)
		if a != b || a != c {
			t.Fatalf("climb %d: %d %d %d", n, a, b, c)
		}
	}
	for range 5000 {
		coins := []int{}
		for range 1 + r.IntN(4) {
			coins = append(coins, 1+r.IntN(9))
		}
		amount := r.IntN(18)
		if got, want := MinCoins(coins, amount), MinCoinsBrute(coins, amount); got != want {
			t.Fatalf("coins %v %d: %d, want %d", coins, amount, got, want)
		}
		x, y := randWord(r, r.IntN(11)), randWord(r, r.IntN(11))
		want := LCSBrute(x, y)
		if got := LCS(x, y); got != want {
			t.Fatalf("lcs %q %q: %d, want %d", x, y, got, want)
		}
		if got := LCSTwoRows(x, y); got != want {
			t.Fatalf("lcs two rows %q %q: %d, want %d", x, y, got, want)
		}
		n := r.IntN(10)
		ws, vs := make([]int, n), make([]int, n)
		for i := range n {
			ws[i], vs[i] = 1+r.IntN(8), r.IntN(20)
		}
		capacity := r.IntN(25)
		if got, want := Knapsack(ws, vs, capacity), KnapsackBrute(ws, vs, capacity); got != want {
			t.Fatalf("knapsack %v %v %d: %d, want %d", ws, vs, capacity, got, want)
		}
	}
}

func randWord(r *rand.Rand, n int) string {
	var b strings.Builder
	for range n {
		b.WriteByte("ABCD"[r.IntN(4)])
	}
	return b.String()
}

func TestGrowth(t *testing.T) {
	if testing.Short() {
		t.Skip()
	}
	for _, n := range []int{10, 20, 30, 40} {
		var naive, memo int
		start := time.Now()
		ways := ClimbNaive(n, &naive)
		took := time.Since(start)
		ClimbMemo(n, map[int]int{}, &memo)
		t.Logf("climb %d: %d ways, naive %d calls %v, memo %d calls", n, ways, naive, took, memo)
	}
	coins := []int{1, 3, 4}
	for _, amount := range []int{20, 30, 40} {
		start := time.Now()
		b := MinCoinsBrute(coins, amount)
		brute := time.Since(start)
		start = time.Now()
		d := MinCoins(coins, amount)
		t.Logf("coins %d: brute %d in %v, dp %d in %v", amount, b, brute, d, time.Since(start))
	}
	start := time.Now()
	t.Logf("coins 1,000,000: %d in %v", MinCoins(coins, 1_000_000), time.Since(start))
	r := rand.New(rand.NewPCG(5, 6))
	for _, n := range []int{16, 20, 24} {
		x, y := randWord(r, n), randWord(r, n)
		start := time.Now()
		LCSBrute(x, y)
		brute := time.Since(start)
		start = time.Now()
		LCS(x, y)
		t.Logf("lcs %d letters: brute %v, dp %v", n, brute, time.Since(start))
	}
	x, y := randWord(r, 10_000), randWord(r, 10_000)
	start = time.Now()
	full := LCS(x, y)
	t.Logf("lcs 10,000 letters full table: %v", time.Since(start))
	start = time.Now()
	if LCSTwoRows(x, y) != full {
		t.Fatal("two rows disagree")
	}
	t.Logf("lcs 10,000 letters two rows: %v", time.Since(start))
	for _, n := range []int{16, 20, 24} {
		ws, vs := make([]int, n), make([]int, n)
		for i := range n {
			ws[i], vs[i] = 1+r.IntN(100), r.IntN(100)
		}
		start := time.Now()
		b := KnapsackBrute(ws, vs, 25*n)
		brute := time.Since(start)
		start = time.Now()
		if Knapsack(ws, vs, 25*n) != b {
			t.Fatal("knapsack disagrees")
		}
		t.Logf("knapsack %d items: brute %v, dp %v", n, brute, time.Since(start))
	}
}
