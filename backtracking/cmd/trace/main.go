// Command trace runs the examples of part 7 and prints every step. It
// panics if a result differs from the real code.
package main

import (
	"backtracking"
	"fmt"
	"slices"
	"strings"
)

func fib(n, depth int, calls *int) int {
	*calls++
	fmt.Printf("%sfib(%d)\n", strings.Repeat("    ", depth), n)
	if n < 2 {
		return n
	}
	return fib(n-1, depth+1, calls) + fib(n-2, depth+1, calls)
}

func show(p []int) string {
	if len(p) == 0 {
		return "[]"
	}
	return fmt.Sprint(p)
}

func subsets(nums []int) [][]int {
	out := [][]int{}
	path := []int{}
	var walk func(i, depth int)
	walk = func(i, depth int) {
		pad := strings.Repeat("    ", depth)
		if i == len(nums) {
			fmt.Printf("%s%s  <- record\n", pad, show(path))
			out = append(out, append([]int{}, path...))
			return
		}
		fmt.Printf("%s%s  take %d?\n", pad, show(path), nums[i])
		path = append(path, nums[i])
		walk(i+1, depth+1)
		path = path[:len(path)-1]
		walk(i+1, depth+1)
	}
	walk(0, 0)
	return out
}

func queens(n int) int {
	cols := make([]bool, n)
	diag := make([]bool, 2*n)
	anti := make([]bool, 2*n)
	board := make([]int, n)
	step := 0
	printing := true
	var place func(row int) int
	place = func(row int) int {
		if row == n {
			if printing {
				step++
				fmt.Printf("| %d | – | every row has a queen: solution %v |\n", step, board)
				printing = false
			}
			return 1
		}
		count := 0
		tried := false
		for c := range n {
			if cols[c] || diag[row+c] || anti[row-c+n] {
				continue
			}
			tried = true
			if printing {
				step++
				fmt.Printf("| %d | %d | place in column %d |\n", step, row, c)
			}
			board[row] = c
			cols[c], diag[row+c], anti[row-c+n] = true, true, true
			count += place(row + 1)
			cols[c], diag[row+c], anti[row-c+n] = false, false, false
		}
		if printing {
			step++
			why := "no safe column left"
			if tried {
				why = "every safe column tried"
			}
			fmt.Printf("| %d | %d | %s: go back up |\n", step, row, why)
		}
		return count
	}
	return place(0)
}

func main() {
	fmt.Printf("\nCalls of fib(4):\n\n")
	var calls int
	f := fib(4, 0, &calls)
	fmt.Printf("\nfib(4) = %d after %d calls\n", f, calls)

	fmt.Printf("\nSubsets of [1 2 3]:\n\n")
	s := subsets([]int{1, 2, 3})

	fmt.Println("\nPermutations of [1 2 3]:", backtracking.Permutations([]int{1, 2, 3}))

	fmt.Printf("\n4 queens, up to the first solution (row and column from 0):\n\n")
	fmt.Println("| Step | Row | What happens |")
	fmt.Println("|---|---|---|")
	q := queens(4)
	fmt.Printf("\nsolutions in total: %d\n", q)

	var c2, nodes int
	if f != backtracking.Fib(4, &c2) || calls != c2 ||
		!slices.EqualFunc(s, backtracking.Subsets([]int{1, 2, 3}), slices.Equal) ||
		q != backtracking.Queens(4, &nodes) {
		panic("a table doesn't match the real code")
	}
	fmt.Println("\nall tables match the real code")
}
