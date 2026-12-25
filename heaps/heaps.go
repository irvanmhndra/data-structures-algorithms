// Package heaps holds part 9: a binary min-heap stored in a slice, and
// the problems it makes easy.
package heaps

// Heap is a min-heap: every parent is at most as big as its children,
// so the smallest value is always at index 0. The children of i are
// 2i+1 and 2i+2; its parent is (i-1)/2.
type Heap struct{ a []int }

// Len is the number of values in the heap.
func (h *Heap) Len() int { return len(h.a) }

// Peek returns the smallest value without removing it.
func (h *Heap) Peek() int { return h.a[0] }

// Push adds v at the end and lets it rise while it beats its parent.
func (h *Heap) Push(v int) {
	h.a = append(h.a, v)
	i := len(h.a) - 1
	for i > 0 {
		p := (i - 1) / 2
		if h.a[p] <= h.a[i] {
			break
		}
		h.a[p], h.a[i] = h.a[i], h.a[p]
		i = p
	}
}

// Pop removes the smallest value: the last value takes the root's place
// and sinks while a child is smaller.
func (h *Heap) Pop() int {
	top := h.a[0]
	last := len(h.a) - 1
	h.a[0] = h.a[last]
	h.a = h.a[:last]
	i := 0
	for {
		small := i
		l, r := 2*i+1, 2*i+2
		if l < len(h.a) && h.a[l] < h.a[small] {
			small = l
		}
		if r < len(h.a) && h.a[r] < h.a[small] {
			small = r
		}
		if small == i {
			return top
		}
		h.a[i], h.a[small] = h.a[small], h.a[i]
		i = small
	}
}

// TopK returns the k largest values, largest first. A min-heap of size
// k holds the best k so far; its root is the weakest of them.
func TopK(nums []int, k int) []int {
	h := &Heap{}
	for _, v := range nums {
		if h.Len() < k {
			h.Push(v)
		} else if k > 0 && v > h.Peek() {
			h.Pop()
			h.Push(v)
		}
	}
	out := make([]int, h.Len())
	for i := len(out) - 1; i >= 0; i-- {
		out[i] = h.Pop()
	}
	return out
}

// item is a value plus where it came from, for MergeK.
type item struct{ val, list, idx int }

// MergeK merges sorted lists. A heap holds the front of every list;
// the smallest front is the next value of the result.
func MergeK(lists [][]int) []int {
	// A tiny heap of items, ordered by val.
	h := []item{}
	less := func(i, j int) bool { return h[i].val < h[j].val }
	up := func(i int) {
		for i > 0 && less(i, (i-1)/2) {
			h[i], h[(i-1)/2] = h[(i-1)/2], h[i]
			i = (i - 1) / 2
		}
	}
	down := func(i int) {
		for {
			s, l, r := i, 2*i+1, 2*i+2
			if l < len(h) && less(l, s) {
				s = l
			}
			if r < len(h) && less(r, s) {
				s = r
			}
			if s == i {
				return
			}
			h[i], h[s] = h[s], h[i]
			i = s
		}
	}
	for li, l := range lists {
		if len(l) > 0 {
			h = append(h, item{l[0], li, 0})
			up(len(h) - 1)
		}
	}
	out := []int{}
	for len(h) > 0 {
		it := h[0]
		out = append(out, it.val)
		if it.idx+1 < len(lists[it.list]) {
			h[0] = item{lists[it.list][it.idx+1], it.list, it.idx + 1}
		} else {
			h[0] = h[len(h)-1]
			h = h[:len(h)-1]
		}
		down(0)
	}
	return out
}

// Median keeps the smaller half in a max-heap (stored negated) and the
// bigger half in a min-heap, with lo never more than one bigger.
type Median struct{ lo, hi Heap }

// Add puts v in the right half and rebalances.
func (m *Median) Add(v int) {
	if m.lo.Len() == 0 || v <= -m.lo.Peek() {
		m.lo.Push(-v)
	} else {
		m.hi.Push(v)
	}
	if m.lo.Len() > m.hi.Len()+1 {
		m.hi.Push(-m.lo.Pop())
	} else if m.hi.Len() > m.lo.Len() {
		m.lo.Push(-m.hi.Pop())
	}
}

// Get returns the median of everything added so far.
func (m *Median) Get() float64 {
	if m.lo.Len() > m.hi.Len() {
		return float64(-m.lo.Peek())
	}
	return float64(-m.lo.Peek()+m.hi.Peek()) / 2
}
