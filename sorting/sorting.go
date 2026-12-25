// Package sorting holds part 6: insertion sort, merge sort, quicksort and
// counting sort.
package sorting

// InsertionSort sorts a in place, like sorting cards in your hand.
func InsertionSort(a []int) {
	for i := 1; i < len(a); i++ {
		v := a[i]
		j := i
		for j > 0 && a[j-1] > v { // shift bigger cards one to the right
			a[j] = a[j-1]
			j--
		}
		a[j] = v
	}
}

// MergeSort returns a sorted copy of a: sort each half, then merge.
func MergeSort(a []int) []int {
	if len(a) <= 1 {
		return append([]int{}, a...)
	}
	mid := len(a) / 2
	return merge(MergeSort(a[:mid]), MergeSort(a[mid:]))
}

func merge(l, r []int) []int {
	out := make([]int, 0, len(l)+len(r))
	i, j := 0, 0
	for i < len(l) && j < len(r) {
		if l[i] <= r[j] { // <= keeps equal items in their order: stable
			out = append(out, l[i])
			i++
		} else {
			out = append(out, r[j])
			j++
		}
	}
	out = append(out, l[i:]...)
	return append(out, r[j:]...)
}

// QuickSort sorts a in place. The pivot is the median of the first,
// middle and last item, so sorted input isn't a worst case.
func QuickSort(a []int) {
	if len(a) <= 1 {
		return
	}
	medianToEnd(a)
	p := partition(a)
	QuickSort(a[:p])
	QuickSort(a[p+1:])
}

// QuickSortLast always uses the last item as the pivot.
func QuickSortLast(a []int) {
	if len(a) <= 1 {
		return
	}
	p := partition(a)
	QuickSortLast(a[:p])
	QuickSortLast(a[p+1:])
}

// medianToEnd moves the median of a[0], a[mid] and a[last] to the end.
func medianToEnd(a []int) {
	lo, mid, hi := 0, len(a)/2, len(a)-1
	if a[mid] < a[lo] {
		a[mid], a[lo] = a[lo], a[mid]
	}
	if a[hi] < a[lo] {
		a[hi], a[lo] = a[lo], a[hi]
	}
	if a[mid] < a[hi] {
		a[mid], a[hi] = a[hi], a[mid]
	}
}

// partition puts the pivot a[last] in its final place: everything
// smaller to its left, the rest to its right. It returns that place.
func partition(a []int) int {
	pivot := a[len(a)-1]
	store := 0 // a[:store] holds the items smaller than pivot
	for i := 0; i < len(a)-1; i++ {
		if a[i] < pivot {
			a[i], a[store] = a[store], a[i]
			store++
		}
	}
	a[store], a[len(a)-1] = a[len(a)-1], a[store]
	return store
}

// CountingSort sorts values between 0 and max by counting each value.
func CountingSort(a []int, max int) []int {
	counts := make([]int, max+1)
	for _, v := range a {
		counts[v]++
	}
	out := make([]int, 0, len(a))
	for v, c := range counts {
		for range c {
			out = append(out, v)
		}
	}
	return out
}
