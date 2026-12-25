// Package backtracking holds part 7: recursion, and backtracking over
// subsets, permutations and the n-queens puzzle.
package backtracking

// Fib is the n-th Fibonacci number, computed the naive recursive way.
// calls counts how often the function ran.
func Fib(n int, calls *int) int {
	*calls++
	if n < 2 {
		return n // base case: no more calls
	}
	return Fib(n-1, calls) + Fib(n-2, calls)
}

// Subsets returns every subset of nums: for each number, take it or
// leave it.
func Subsets(nums []int) [][]int {
	out := [][]int{}
	path := []int{}
	var walk func(i int)
	walk = func(i int) {
		if i == len(nums) {
			out = append(out, append([]int{}, path...)) // a copy
			return
		}
		path = append(path, nums[i]) // choose: take nums[i]
		walk(i + 1)
		path = path[:len(path)-1] // undo
		walk(i + 1)               // leave nums[i]
	}
	walk(0)
	return out
}

// SubsetsBits counts from 0 to 2^n-1; bit i says whether nums[i] is in.
func SubsetsBits(nums []int) [][]int {
	out := [][]int{}
	for mask := 0; mask < 1<<len(nums); mask++ {
		s := []int{}
		for i, v := range nums {
			if mask&(1<<i) != 0 {
				s = append(s, v)
			}
		}
		out = append(out, s)
	}
	return out
}

// Permutations returns every order of nums (all distinct).
func Permutations(nums []int) [][]int {
	out := [][]int{}
	path := []int{}
	used := make([]bool, len(nums))
	var walk func()
	walk = func() {
		if len(path) == len(nums) {
			out = append(out, append([]int{}, path...))
			return
		}
		for i, v := range nums {
			if used[i] {
				continue
			}
			used[i] = true // choose
			path = append(path, v)
			walk()
			path = path[:len(path)-1] // undo
			used[i] = false
		}
	}
	walk()
	return out
}

// Queens counts the ways to place n queens on an n×n board so that no
// two attack each other. It places one queen per row and gives up on a
// row as soon as a square is attacked. nodes counts placements tried.
func Queens(n int, nodes *int) int {
	cols := make([]bool, n)
	diag := make([]bool, 2*n) // row+col is the same along a / diagonal
	anti := make([]bool, 2*n) // row-col+n is the same along a \ one
	var place func(row int) int
	place = func(row int) int {
		if row == n {
			return 1 // every row has a queen
		}
		count := 0
		for c := range n {
			if cols[c] || diag[row+c] || anti[row-c+n] {
				continue // attacked: don't even try
			}
			*nodes++
			cols[c], diag[row+c], anti[row-c+n] = true, true, true
			count += place(row + 1)
			cols[c], diag[row+c], anti[row-c+n] = false, false, false
		}
		return count
	}
	return place(0)
}

// QueensBrute tries every way to put one queen in each row (n^n of
// them) and checks each finished board.
func QueensBrute(n int) int {
	cols := make([]int, n)
	count := 0
	var fill func(row int)
	fill = func(row int) {
		if row == n {
			if safe(cols) {
				count++
			}
			return
		}
		for c := range n {
			cols[row] = c
			fill(row + 1)
		}
	}
	fill(0)
	return count
}

func safe(cols []int) bool {
	for a := range cols {
		for b := a + 1; b < len(cols); b++ {
			d := cols[a] - cols[b]
			if d == 0 || d == b-a || d == a-b {
				return false
			}
		}
	}
	return true
}
