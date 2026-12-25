// Command trace runs the examples of part 11 and prints every step. It
// panics if a result differs from the real code.
package main

import (
	"dp"
	"fmt"
	"strings"
)

func main() {
	fmt.Printf("\n| n | Ways | Naive calls | Remembering calls |\n|---|---|---|---|\n")
	for _, n := range []int{5, 10, 20, 30, 40} {
		var naive, memo int
		w := dp.ClimbNaive(n, &naive)
		if dp.ClimbMemo(n, map[int]int{}, &memo) != w || dp.Climb(n) != w {
			panic("climb")
		}
		fmt.Printf("| %d | %d | %d | %d |\n", n, w, naive, memo)
	}

	coins := []int{1, 3, 4}
	amount := 6
	best := make([]int, amount+1)
	last := make([]int, amount+1)
	fmt.Printf("\n| Amount | Try 1 | Try 3 | Try 4 | Fewest | Coins |\n|---|---|---|---|---|---|\n")
	fmt.Printf("| 0 | – | – | – | 0 | – |\n")
	for a := 1; a <= amount; a++ {
		best[a] = -1
		tries := []string{}
		for _, c := range coins {
			if c > a {
				tries = append(tries, "–")
				continue
			}
			tries = append(tries, fmt.Sprintf("%d + 1 = %d", best[a-c], best[a-c]+1))
			if best[a] < 0 || best[a-c]+1 < best[a] {
				best[a], last[a] = best[a-c]+1, c
			}
		}
		used := []string{}
		for x := a; x > 0; x -= last[x] {
			used = append(used, fmt.Sprint(last[x]))
		}
		fmt.Printf("| %d | %s | %d | %s |\n", a, strings.Join(tries, " | "), best[a], strings.Join(used, " + "))
	}
	if best[amount] != dp.MinCoins(coins, amount) {
		panic("coins")
	}
	fmt.Printf("\ngreedy: %d coins, dp: %d coins\n", dp.GreedyCoins(coins, amount), best[amount])

	a, b := "ABCBDAB", "BDCABA"
	t := make([][]int, len(a)+1)
	for i := range t {
		t[i] = make([]int, len(b)+1)
	}
	for i := 1; i <= len(a); i++ {
		for j := 1; j <= len(b); j++ {
			if a[i-1] == b[j-1] {
				t[i][j] = t[i-1][j-1] + 1
			} else {
				t[i][j] = max(t[i-1][j], t[i][j-1])
			}
		}
	}
	fmt.Printf("\n      %s\n", strings.Join(strings.Split(b, ""), "  "))
	for i := 0; i <= len(a); i++ {
		row := " "
		if i > 0 {
			row = a[i-1 : i]
		}
		cells := []string{}
		for j := 0; j <= len(b); j++ {
			cells = append(cells, fmt.Sprint(t[i][j]))
		}
		fmt.Printf("%s  %s\n", row, strings.Join(cells, "  "))
	}
	// walk back from the corner to recover one subsequence
	sub := []byte{}
	for i, j := len(a), len(b); i > 0 && j > 0; {
		switch {
		case a[i-1] == b[j-1]:
			sub = append([]byte{a[i-1]}, sub...)
			i, j = i-1, j-1
		case t[i-1][j] >= t[i][j-1]:
			i--
		default:
			j--
		}
	}
	if t[len(a)][len(b)] != dp.LCS(a, b) {
		panic("lcs")
	}
	fmt.Printf("\nlength %d, one answer %s\n", t[len(a)][len(b)], sub)

	ws, vs, capacity := []int{1, 3, 4, 5}, []int{1, 4, 5, 7}, 7
	kb := make([]int, capacity+1)
	fmt.Printf("\n| After item | ")
	for c := 0; c <= capacity; c++ {
		fmt.Printf("%d | ", c)
	}
	fmt.Printf("\n|---|%s\n", strings.Repeat("---|", capacity+1))
	for i := range ws {
		for c := capacity; c >= ws[i]; c-- {
			kb[c] = max(kb[c], kb[c-ws[i]]+vs[i])
		}
		cells := []string{}
		for _, v := range kb {
			cells = append(cells, fmt.Sprint(v))
		}
		fmt.Printf("| weight %d, value %d | %s |\n", ws[i], vs[i], strings.Join(cells, " | "))
	}
	if kb[capacity] != dp.Knapsack(ws, vs, capacity) {
		panic("knapsack")
	}
	fmt.Println("\nall tables match the real code")
}
