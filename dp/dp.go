// Package dp holds part 11: dynamic programming on stairs, coins, the
// longest common subsequence and the 0/1 knapsack.
package dp

// ClimbNaive counts the ways to climb n stairs taking 1 or 2 at a time,
// by trying both choices at every step. calls counts the work done.
func ClimbNaive(n int, calls *int) int {
	*calls++
	if n <= 1 {
		return 1
	}
	return ClimbNaive(n-1, calls) + ClimbNaive(n-2, calls)
}

// ClimbMemo is ClimbNaive that remembers every answer it has computed.
func ClimbMemo(n int, memo map[int]int, calls *int) int {
	*calls++
	if n <= 1 {
		return 1
	}
	if v, ok := memo[n]; ok {
		return v
	}
	v := ClimbMemo(n-1, memo, calls) + ClimbMemo(n-2, memo, calls)
	memo[n] = v
	return v
}

// Climb fills the answers from the bottom up, keeping only the last two.
func Climb(n int) int {
	prev, cur := 1, 1 // ways(0), ways(1)
	for i := 2; i <= n; i++ {
		prev, cur = cur, prev+cur
	}
	return cur
}

// MinCoins returns the fewest coins that add up to amount, or -1.
// best[a] is the answer for amount a, built from smaller amounts.
func MinCoins(coins []int, amount int) int {
	best := make([]int, amount+1)
	for a := 1; a <= amount; a++ {
		best[a] = -1
		for _, c := range coins {
			if c <= a && best[a-c] >= 0 && (best[a] < 0 || best[a-c]+1 < best[a]) {
				best[a] = best[a-c] + 1
			}
		}
	}
	return best[amount]
}

// MinCoinsBrute tries every coin as the next one, recursively.
func MinCoinsBrute(coins []int, amount int) int {
	if amount == 0 {
		return 0
	}
	best := -1
	for _, c := range coins {
		if c <= amount {
			if r := MinCoinsBrute(coins, amount-c); r >= 0 && (best < 0 || r+1 < best) {
				best = r + 1
			}
		}
	}
	return best
}

// GreedyCoins always takes the biggest coin that fits, or -1.
func GreedyCoins(coins []int, amount int) int {
	n := 0
	for amount > 0 {
		big := 0
		for _, c := range coins {
			if c <= amount && c > big {
				big = c
			}
		}
		if big == 0 {
			return -1
		}
		amount -= big
		n++
	}
	return n
}

// LCS returns the length of the longest common subsequence of a and b.
// t[i][j] is the answer for the first i letters of a and j of b.
func LCS(a, b string) int {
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
	return t[len(a)][len(b)]
}

// LCSTwoRows is LCS with only two rows of the table in memory.
func LCSTwoRows(a, b string) int {
	prev := make([]int, len(b)+1)
	cur := make([]int, len(b)+1)
	for i := 1; i <= len(a); i++ {
		for j := 1; j <= len(b); j++ {
			if a[i-1] == b[j-1] {
				cur[j] = prev[j-1] + 1
			} else {
				cur[j] = max(prev[j], cur[j-1])
			}
		}
		prev, cur = cur, prev
	}
	return prev[len(b)]
}

// LCSBrute tries every subsequence of a and checks whether b has it.
func LCSBrute(a, b string) int {
	best := 0
	for mask := 0; mask < 1<<len(a); mask++ {
		sub := []byte{}
		for i := range len(a) {
			if mask&(1<<i) != 0 {
				sub = append(sub, a[i])
			}
		}
		if len(sub) > best && isSubsequence(string(sub), b) {
			best = len(sub)
		}
	}
	return best
}

func isSubsequence(s, t string) bool {
	i := 0
	for j := 0; j < len(t) && i < len(s); j++ {
		if s[i] == t[j] {
			i++
		}
	}
	return i == len(s)
}

// Knapsack returns the best total value of items that fit in capacity,
// each item taken at most once. best[c] is the best value for capacity
// c with the items seen so far; c goes down so no item is used twice.
func Knapsack(weights, values []int, capacity int) int {
	best := make([]int, capacity+1)
	for i := range weights {
		for c := capacity; c >= weights[i]; c-- {
			best[c] = max(best[c], best[c-weights[i]]+values[i])
		}
	}
	return best[capacity]
}

// KnapsackBrute tries every subset of the items.
func KnapsackBrute(weights, values []int, capacity int) int {
	best := 0
	for mask := 0; mask < 1<<len(weights); mask++ {
		w, v := 0, 0
		for i := range weights {
			if mask&(1<<i) != 0 {
				w += weights[i]
				v += values[i]
			}
		}
		if w <= capacity && v > best {
			best = v
		}
	}
	return best
}
