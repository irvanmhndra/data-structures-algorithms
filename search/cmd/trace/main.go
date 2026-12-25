// Command trace runs the examples of part 5 and prints every step as a
// markdown table. It panics if a table ends somewhere the real code
// doesn't.
package main

import (
	"fmt"
	"search"
)

func trace(a []int, target int) int {
	fmt.Printf("\nSearch %v for %d\n\n", a, target)
	fmt.Println("| Step | lo | hi | mid | a[mid] | So |")
	fmt.Println("|---|---|---|---|---|---|")
	lo, hi := 0, len(a)-1
	step := 1
	for lo <= hi {
		mid := lo + (hi-lo)/2
		so := ""
		switch {
		case a[mid] == target:
			so = "found"
		case a[mid] < target:
			so = "too small: go right"
		default:
			so = "too big: go left"
		}
		fmt.Printf("| %d | %d | %d | %d | %d | %s |\n", step, lo, hi, mid, a[mid], so)
		if a[mid] == target {
			return mid
		} else if a[mid] < target {
			lo = mid + 1
		} else {
			hi = mid - 1
		}
		step++
	}
	fmt.Printf("| end | %d | %d | | | lo > hi: not there |\n", lo, hi)
	return -1
}

func lower(a []int, target int) int {
	fmt.Printf("\nFirst index with a value >= %d in %v\n\n", target, a)
	fmt.Println("| Step | lo | hi | mid | a[mid] | So |")
	fmt.Println("|---|---|---|---|---|---|")
	lo, hi := 0, len(a)
	step := 1
	for lo < hi {
		mid := lo + (hi-lo)/2
		so := ""
		if a[mid] < target {
			so = "too small: answer is right of mid"
		} else {
			so = "big enough: answer is mid or left"
		}
		fmt.Printf("| %d | %d | %d | %d | %d | %s |\n", step, lo, hi, mid, a[mid], so)
		if a[mid] < target {
			lo = mid + 1
		} else {
			hi = mid
		}
		step++
	}
	fmt.Printf("| end | %d | %d | | | lo = hi: answer %d |\n", lo, hi, lo)
	return lo
}

func capacity(w []int, days int) int {
	fmt.Printf("\nSmallest capacity for %v in %d days\n\n", w, days)
	fmt.Println("| Step | lo | hi | Try | Days needed | So |")
	fmt.Println("|---|---|---|---|---|---|")
	lo, hi := 0, 0
	for _, x := range w {
		lo = max(lo, x)
		hi += x
	}
	step := 1
	for lo < hi {
		mid := lo + (hi-lo)/2
		used, load := 1, 0
		for _, x := range w {
			if load+x > mid {
				used++
				load = 0
			}
			load += x
		}
		so := "too many: need more"
		if used <= days {
			so = "fits: try less"
		}
		fmt.Printf("| %d | %d | %d | %d | %d | %s |\n", step, lo, hi, mid, used, so)
		if used <= days {
			hi = mid
		} else {
			lo = mid + 1
		}
		step++
	}
	fmt.Printf("| end | %d | %d | | | answer %d |\n", lo, hi, lo)
	return lo
}

func main() {
	a := []int{2, 5, 8, 12, 16, 23, 38, 56, 72, 91}
	f := trace(a, 23)
	m := trace(a, 13)
	b := []int{1, 3, 3, 3, 5, 8}
	l3 := lower(b, 3)
	l4 := lower(b, 4)
	w := []int{3, 2, 2, 4, 1, 4}
	c := capacity(w, 3)
	if f != search.Search(a, 23) || m != search.Search(a, 13) ||
		l3 != search.LowerBound(b, 3) || l4 != search.LowerBound(b, 4) ||
		l4-l3 != search.Count(b, 3) || c != search.MinCapacity(w, 3) {
		panic("a table doesn't match the real code")
	}
	fmt.Println("\nall tables match the real code")
}
