package sorting

import (
	"math/rand/v2"
	"slices"
	"testing"
	"time"
)

func TestAgainstSlicesSort(t *testing.T) {
	r := rand.New(rand.NewPCG(1, 2))
	for k := range 20000 {
		a := make([]int, r.IntN(30))
		for i := range a {
			a[i] = r.IntN(20)
		}
		switch k % 4 { // also sorted, reversed and all-equal input
		case 1:
			slices.Sort(a)
		case 2:
			slices.Sort(a)
			slices.Reverse(a)
		case 3:
			for i := range a {
				a[i] = 7
			}
		}
		want := slices.Clone(a)
		slices.Sort(want)
		ins := slices.Clone(a)
		InsertionSort(ins)
		q := slices.Clone(a)
		QuickSort(q)
		ql := slices.Clone(a)
		QuickSortLast(ql)
		orig := slices.Clone(a)
		m := MergeSort(a)
		c := CountingSort(a, 19)
		for name, got := range map[string][]int{"insertion": ins, "merge": m,
			"quick": q, "quick last": ql, "counting": c} {
			if !slices.Equal(got, want) {
				t.Fatalf("%s %v: %v", name, orig, got)
			}
		}
		if !slices.Equal(a, orig) {
			t.Fatal("merge sort changed its input")
		}
	}
}

func best(runs int, data []int, f func([]int)) time.Duration {
	d := time.Hour
	for range runs {
		a := slices.Clone(data)
		start := time.Now()
		f(a)
		d = min(d, time.Since(start))
	}
	return d
}

func TestGrowth(t *testing.T) {
	if testing.Short() {
		t.Skip()
	}
	r := rand.New(rand.NewPCG(3, 4))
	for _, n := range []int{1_000, 10_000, 100_000, 1_000_000} {
		data := make([]int, n)
		for i := range data {
			data[i] = r.IntN(1000)
		}
		ins := "skipped"
		if n <= 100_000 {
			ins = best(1, data, InsertionSort).String()
		}
		t.Logf("n=%d random 0-999: insertion %s, merge %v, quick %v, built-in %v, counting %v",
			n, ins,
			best(3, data, func(a []int) { MergeSort(a) }),
			best(3, data, QuickSort),
			best(3, data, func(a []int) { slices.Sort(a) }),
			best(3, data, func(a []int) { CountingSort(a, 999) }))
	}
	for _, n := range []int{1_000_000} {
		data := make([]int, n)
		for i := range data {
			data[i] = r.Int()
		}
		t.Logf("n=%d random full range: merge %v, quick %v, built-in %v", n,
			best(3, data, func(a []int) { MergeSort(a) }),
			best(3, data, QuickSort),
			best(3, data, func(a []int) { slices.Sort(a) }))
	}
	for _, n := range []int{10_000, 100_000} {
		sorted := make([]int, n)
		for i := range sorted {
			sorted[i] = i
		}
		nearly := slices.Clone(sorted)
		for range n / 100 { // 1% of items swapped with a neighbour
			i := r.IntN(n - 1)
			nearly[i], nearly[i+1] = nearly[i+1], nearly[i]
		}
		t.Logf("n=%d already sorted: insertion %v, quick last-pivot %v, quick median %v, merge %v",
			n, best(1, sorted, InsertionSort), best(1, sorted, QuickSortLast),
			best(3, sorted, QuickSort), best(3, sorted, func(a []int) { MergeSort(a) }))
		t.Logf("n=%d nearly sorted: insertion %v, quick median %v, built-in %v",
			n, best(3, nearly, InsertionSort), best(3, nearly, QuickSort),
			best(3, nearly, func(a []int) { slices.Sort(a) }))
	}
}
