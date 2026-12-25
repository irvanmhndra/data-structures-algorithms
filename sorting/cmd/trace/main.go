// Command trace runs the examples of part 6 and prints every step as a
// markdown table. It panics if a result differs from the real code.
package main

import (
	"fmt"
	"slices"
	"sorting"
	"strings"
)

func s(a []int) string { return strings.Trim(fmt.Sprint(a), "[]") }

func insertion(a []int) []int {
	fmt.Printf("\nInsertion sort %v\n\n", a)
	fmt.Println("| Card | Shifted right | Hand after |")
	fmt.Println("|---|---|---|")
	for i := 1; i < len(a); i++ {
		v := a[i]
		j := i
		shifted := []int{}
		for j > 0 && a[j-1] > v {
			shifted = append(shifted, a[j-1])
			a[j] = a[j-1]
			j--
		}
		a[j] = v
		sh := "–"
		if len(shifted) > 0 {
			sh = s(shifted)
		}
		fmt.Printf("| %d | %s | %s |\n", v, sh, s(a))
	}
	return a
}

var mergeRows []string

func mergeSort(a []int) []int {
	if len(a) <= 1 {
		return append([]int{}, a...)
	}
	mid := len(a) / 2
	l, r := mergeSort(a[:mid]), mergeSort(a[mid:])
	out := []int{}
	i, j := 0, 0
	for i < len(l) && j < len(r) {
		if l[i] <= r[j] {
			out = append(out, l[i])
			i++
		} else {
			out = append(out, r[j])
			j++
		}
	}
	out = append(append(out, l[i:]...), r[j:]...)
	mergeRows = append(mergeRows, fmt.Sprintf("| %d | %s | %s | %s |",
		len(mergeRows)+1, s(l), s(r), s(out)))
	return out
}

func partitionTrace(a []int) {
	b := slices.Clone(a)
	// medianToEnd, as in the real code
	lo, mid, hi := 0, len(b)/2, len(b)-1
	if b[mid] < b[lo] {
		b[mid], b[lo] = b[lo], b[mid]
	}
	if b[hi] < b[lo] {
		b[hi], b[lo] = b[lo], b[hi]
	}
	if b[mid] < b[hi] {
		b[mid], b[hi] = b[hi], b[mid]
	}
	fmt.Printf("\nOne partition of %v, pivot %d (the median of %d, %d and %d)\n\n",
		a, b[len(b)-1], a[0], a[len(a)/2], a[len(a)-1])
	fmt.Printf("After moving the pivot to the end: %v\n\n", b)
	fmt.Println("| i | a[i] | Smaller than pivot? | Array after | store |")
	fmt.Println("|---|---|---|---|---|")
	pivot := b[len(b)-1]
	store := 0
	for i := 0; i < len(b)-1; i++ {
		yes, v := "no", b[i]
		if b[i] < pivot {
			yes = "yes: already at the front"
			if i != store {
				yes = fmt.Sprintf("yes: swap with place %d", store)
			}
			b[i], b[store] = b[store], b[i]
			store++
		}
		fmt.Printf("| %d | %d | %s | %s | %d |\n", i, v, yes, s(b), store)
	}
	b[store], b[len(b)-1] = b[len(b)-1], b[store]
	fmt.Printf("| end | | pivot to place %d | %s | |\n", store, s(b))
}

func counting(a []int, max int) []int {
	fmt.Printf("\nCounting sort %v, values 0 to %d\n\n", a, max)
	counts := make([]int, max+1)
	for _, v := range a {
		counts[v]++
	}
	fmt.Println("| Value | Count | Written out |")
	fmt.Println("|---|---|---|")
	out := []int{}
	for v, c := range counts {
		w := []int{}
		for range c {
			w = append(w, v)
		}
		out = append(out, w...)
		ws := "–"
		if c > 0 {
			ws = s(w)
		}
		fmt.Printf("| %d | %d | %s |\n", v, c, ws)
	}
	return out
}

func main() {
	in := []int{5, 2, 4, 6, 1, 3}
	got := insertion(slices.Clone(in))
	want := slices.Clone(in)
	sorting.InsertionSort(want)

	m := []int{38, 27, 43, 3, 9, 82, 10}
	fmt.Printf("\nMerge sort %v: every merge, in the order it happens\n\n", m)
	fmt.Println("| Merge | Left half | Right half | Merged |")
	fmt.Println("|---|---|---|---|")
	mg := mergeSort(m)
	fmt.Println(strings.Join(mergeRows, "\n"))

	q := []int{7, 2, 1, 8, 6, 3, 5, 4}
	partitionTrace(q)
	qs := slices.Clone(q)
	sorting.QuickSort(qs)

	c := []int{3, 1, 4, 1, 5, 2, 3}
	cs := counting(c, 5)

	if !slices.Equal(got, want) || !slices.Equal(mg, sorting.MergeSort(m)) ||
		!slices.Equal(qs, sorting.MergeSort(q)) ||
		!slices.Equal(cs, sorting.CountingSort(c, 5)) {
		panic("a table doesn't match the real code")
	}
	fmt.Println("\nall tables match the real code")
}
