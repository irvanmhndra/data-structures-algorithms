package heaps

import "slices"

// Values returns the heap's values, smallest first, for the trace.
func (h *Heap) Values() []int { return slices.Sorted(slices.Values(h.a)) }

// Halves returns both halves of a Median, smallest first, for the trace.
func (m *Median) Halves() (lo, hi []int) {
	for _, v := range m.lo.a {
		lo = append(lo, -v)
	}
	slices.Sort(lo)
	return lo, m.hi.Values()
}
