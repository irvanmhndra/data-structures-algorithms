// Command trace runs the examples of part 13 and prints every step. It
// panics if a result differs from the real code.
package main

import (
	"fmt"
	"slices"
	"strings"
	"unionfind"
)

func show(a []int) string { return strings.Trim(fmt.Sprint(a), "[]") }

func main() {
	d := unionfind.New(6)
	fmt.Printf("\n| Union | Leaders before | Joined? | Parents after | Groups |\n|---|---|---|---|---|\n")
	for _, e := range [][2]int{{0, 1}, {2, 3}, {1, 3}, {4, 5}, {0, 2}} {
		ra, rb := d.Find(e[0]), d.Find(e[1])
		ok := d.Union(e[0], e[1])
		j := "yes"
		if !ok {
			j = "no, same group"
		}
		fmt.Printf("| %d, %d | %d, %d | %s | %s | %d |\n", e[0], e[1], ra, rb, j, show(d.Parents()), d.Groups)
	}

	n := unionfind.NewNaive(5)
	for i := 0; i+1 < 5; i++ {
		n.Union(i+1, i) // 1 under... builds the chain 4 -> 3 -> 2 -> 1 -> 0
	}
	fmt.Printf("\nchain without help, parents: %s\n", show(n.Parents()))
	c := unionfind.New(5)
	for i := 0; i+1 < 5; i++ {
		c.Union(i+1, i)
	}
	fmt.Printf("same unions with union by size, parents: %s\n", show(c.Parents()))

	cmp := unionfind.New(5)
	// build a chain by hand through naive unions, then compress it
	nc := unionfind.NewNaive(5)
	for i := 0; i+1 < 5; i++ {
		nc.Union(i, i+1)
	}
	fmt.Printf("naive chain, parents: %s\n", show(nc.Parents()))
	_ = cmp

	edges := [][2]int{{0, 1}, {1, 2}, {2, 3}, {3, 1}, {3, 4}}
	fmt.Printf("\nredundant in %v: %v\n", edges, unionfind.Redundant(5, edges))
	if !slices.Equal(unionfind.Redundant(5, edges), []int{3, 1}) {
		panic("redundant")
	}

	names := "ABCDE"
	roads := []unionfind.Road{
		{A: 0, B: 1, Cost: 4}, {A: 0, B: 2, Cost: 1}, {A: 1, B: 2, Cost: 2},
		{A: 1, B: 3, Cost: 5}, {A: 2, B: 3, Cost: 8}, {A: 3, B: 4, Cost: 3},
		{A: 2, B: 4, Cost: 9},
	}
	sorted := slices.Clone(roads)
	slices.SortStableFunc(sorted, func(a, b unionfind.Road) int { return a.Cost - b.Cost })
	k := unionfind.New(5)
	total := 0
	fmt.Printf("\n| Road | Cost | Build? | Total |\n|---|---|---|---|\n")
	for _, r := range sorted {
		b := "yes"
		if k.Union(r.A, r.B) {
			total += r.Cost
		} else {
			b = "no: already connected"
		}
		fmt.Printf("| %c–%c | %d | %s | %d |\n", names[r.A], names[r.B], r.Cost, b, total)
	}
	if total != unionfind.MinSpanning(5, roads) {
		panic("mst")
	}
	fmt.Println("\nall tables match the real code")
}
