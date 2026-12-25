// Command trace runs the examples of part 9 and prints every step as a
// markdown table. It panics if a result differs from the real code.
package main

import (
	"fmt"
	"heaps"
	"slices"
	"strings"
)

func s(a []int) string { return strings.Trim(fmt.Sprint(a), "[]") }

func push(a []int, v int) []int {
	a = append(a, v)
	i := len(a) - 1
	swaps := []string{}
	for i > 0 {
		p := (i - 1) / 2
		if a[p] <= a[i] {
			break
		}
		swaps = append(swaps, fmt.Sprintf("%d ↔ %d", a[i], a[p]))
		a[p], a[i] = a[i], a[p]
		i = p
	}
	sw := "–"
	if len(swaps) > 0 {
		sw = strings.Join(swaps, ", ")
	}
	fmt.Printf("| push %d | %s | %s |\n", v, sw, s(a))
	return a
}

func pop(a []int) ([]int, int) {
	top := a[0]
	last := len(a) - 1
	a[0] = a[last]
	a = a[:last]
	swaps := []string{}
	i := 0
	for {
		small := i
		l, r := 2*i+1, 2*i+2
		if l < len(a) && a[l] < a[small] {
			small = l
		}
		if r < len(a) && a[r] < a[small] {
			small = r
		}
		if small == i {
			break
		}
		swaps = append(swaps, fmt.Sprintf("%d ↔ %d", a[i], a[small]))
		a[i], a[small] = a[small], a[i]
		i = small
	}
	sw := "–"
	if len(swaps) > 0 {
		sw = strings.Join(swaps, ", ")
	}
	fmt.Printf("| pop → %d | last moves to the top; %s | %s |\n", top, sw, s(a))
	return a, top
}

func main() {
	fmt.Println("\nPushes and pops on a min-heap (the array, index 0 first)")
	fmt.Println()
	fmt.Println("| Step | Swaps | Array after |")
	fmt.Println("|---|---|---|")
	a := []int{}
	for _, v := range []int{5, 3, 8, 1, 9, 2} {
		a = push(a, v)
	}
	got := []int{}
	for range 2 {
		var t int
		a, t = pop(a)
		got = append(got, t)
	}

	nums := []int{4, 1, 7, 3, 8, 5, 9, 2}
	fmt.Printf("\nTop 3 of %v with a min-heap of size 3\n\n", nums)
	fmt.Println("| Value | So | Heap after (smallest first) |")
	fmt.Println("|---|---|---|")
	h := &heaps.Heap{}
	for _, v := range nums {
		so := ""
		switch {
		case h.Len() < 3:
			h.Push(v)
			so = "room left: push"
		case v > h.Peek():
			so = fmt.Sprintf("beats %d: replace it", h.Peek())
			h.Pop()
			h.Push(v)
		default:
			so = fmt.Sprintf("not bigger than %d: skip", h.Peek())
		}
		fmt.Printf("| %d | %s | %s |\n", v, so, s(h.Values()))
	}

	lists := [][]int{{1, 5, 9}, {2, 3, 10}, {4, 6}}
	fmt.Printf("\nMerging %v\n\n", lists)
	fmt.Println("| Fronts in the heap | Take | From list |")
	fmt.Println("|---|---|---|")
	idx := make([]int, len(lists))
	merged := []int{}
	for {
		fronts := []string{}
		best := -1
		for i, l := range lists {
			if idx[i] < len(l) {
				fronts = append(fronts, fmt.Sprint(l[idx[i]]))
				if best < 0 || l[idx[i]] < lists[best][idx[best]] {
					best = i
				}
			}
		}
		if best < 0 {
			break
		}
		v := lists[best][idx[best]]
		fmt.Printf("| %s | %d | %d |\n", strings.Join(fronts, ", "), v, best+1)
		merged = append(merged, v)
		idx[best]++
	}

	stream := []int{5, 15, 1, 3, 8, 7}
	fmt.Printf("\nRunning median of %v\n\n", stream)
	fmt.Println("| Add | Smaller half (max-heap) | Bigger half (min-heap) | Median |")
	fmt.Println("|---|---|---|---|")
	var m heaps.Median
	meds := []float64{}
	for _, v := range stream {
		m.Add(v)
		lo, hi := m.Halves()
		his := s(hi)
		if his == "" {
			his = "–"
		}
		fmt.Printf("| %d | %s | %s | %g |\n", v, s(lo), his, m.Get())
		meds = append(meds, m.Get())
	}

	top := heaps.TopK(nums, 3)
	if !slices.Equal(got, []int{1, 2}) || !slices.Equal(top, []int{9, 8, 7}) ||
		!slices.Equal(merged, heaps.MergeK(lists)) ||
		!slices.Equal(meds, []float64{5, 10, 5, 4, 5, 6}) {
		panic("a table doesn't match the real code")
	}
	fmt.Println("\nall tables match the real code")
}
