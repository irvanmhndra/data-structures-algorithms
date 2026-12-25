// Package unionfind holds part 13: disjoint sets with path compression
// and union by size, counting groups, spotting a redundant connection,
// and Kruskal's minimum spanning tree.
package unionfind

import "sort"

// DSU keeps every item in a group. Each item points at a parent; the
// item at the top of the chain is the group's leader.
type DSU struct {
	parent, size []int
	Groups       int
	compress     bool
	bySize       bool
}

// New makes n items, each alone in its own group.
func New(n int) *DSU { return newDSU(n, true, true) }

// NewNaive makes a DSU without path compression or union by size.
func NewNaive(n int) *DSU { return newDSU(n, false, false) }

func newDSU(n int, compress, bySize bool) *DSU {
	d := &DSU{parent: make([]int, n), size: make([]int, n), Groups: n,
		compress: compress, bySize: bySize}
	for i := range n {
		d.parent[i], d.size[i] = i, 1
	}
	return d
}

// Find returns the leader of x's group.
func (d *DSU) Find(x int) int {
	root := x
	for d.parent[root] != root {
		root = d.parent[root]
	}
	if d.compress {
		for d.parent[x] != root { // point the whole chain at the leader
			d.parent[x], x = root, d.parent[x]
		}
	}
	return root
}

// Union joins the groups of a and b, and reports false when they were
// already one group.
func (d *DSU) Union(a, b int) bool {
	ra, rb := d.Find(a), d.Find(b)
	if ra == rb {
		return false
	}
	if d.bySize && d.size[ra] < d.size[rb] {
		ra, rb = rb, ra // hang the smaller group under the bigger
	}
	d.parent[rb] = ra
	d.size[ra] += d.size[rb]
	d.Groups--
	return true
}

// Same reports whether a and b are in one group.
func (d *DSU) Same(a, b int) bool { return d.Find(a) == d.Find(b) }

// Redundant returns the first edge that joins two items that were
// already connected, or nil.
func Redundant(n int, edges [][2]int) []int {
	d := New(n)
	for _, e := range edges {
		if !d.Union(e[0], e[1]) {
			return []int{e[0], e[1]}
		}
	}
	return nil
}

// Road is an undirected road between A and B that costs Cost to build.
type Road struct{ A, B, Cost int }

// MinSpanning returns the cheapest total cost of roads that connect all
// n towns (Kruskal), or -1 when they can't all be connected. Take roads
// from cheapest up, skipping any that joins towns already connected.
func MinSpanning(n int, roads []Road) int {
	r := append([]Road(nil), roads...)
	sort.Slice(r, func(i, j int) bool { return r[i].Cost < r[j].Cost })
	d := New(n)
	total := 0
	for _, x := range r {
		if d.Union(x.A, x.B) {
			total += x.Cost
		}
	}
	if d.Groups > 1 {
		return -1
	}
	return total
}
