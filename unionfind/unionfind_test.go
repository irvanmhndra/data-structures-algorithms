package unionfind

import (
	"math/rand/v2"
	"slices"
	"testing"
	"time"
)

func TestAgainstBruteForce(t *testing.T) {
	r := rand.New(rand.NewPCG(1, 2))
	for range 3000 {
		n := 1 + r.IntN(10)
		edges := [][2]int{}
		for range r.IntN(2 * n) {
			edges = append(edges, [2]int{r.IntN(n), r.IntN(n)})
		}
		for _, d := range []*DSU{New(n), NewNaive(n), newDSU(n, true, false), newDSU(n, false, true)} {
			for k, e := range edges {
				d.Union(e[0], e[1])
				label := groupsByBFS(n, edges[:k+1])
				groups := 0
				for i := range n {
					if label[i] == i || slices.Index(label, label[i]) == i {
						groups++
					}
					for j := range n {
						if d.Same(i, j) != (label[i] == label[j]) {
							t.Fatalf("same %d %d after %v", i, j, edges[:k+1])
						}
					}
				}
				if groups != d.Groups {
					t.Fatalf("groups %d, want %d after %v", d.Groups, groups, edges[:k+1])
				}
			}
		}
		// redundant: the first edge whose ends were connected before it
		var want []int
		for k, e := range edges {
			if groupsByBFS(n, edges[:k])[e[0]] == groupsByBFS(n, edges[:k])[e[1]] {
				want = []int{e[0], e[1]}
				break
			}
		}
		if got := Redundant(n, edges); !slices.Equal(got, want) {
			t.Fatalf("redundant %v: %v, want %v", edges, got, want)
		}
		roads := []Road{}
		for range r.IntN(9) {
			roads = append(roads, Road{r.IntN(n), r.IntN(n), r.IntN(10)})
		}
		if got, want := MinSpanning(n, roads), minSpanningBrute(n, roads); got != want {
			t.Fatalf("mst %d %v: %d, want %d", n, roads, got, want)
		}
	}
}

func TestGrowth(t *testing.T) {
	if testing.Short() {
		t.Skip()
	}
	r := rand.New(rand.NewPCG(3, 4))
	variants := []struct {
		name             string
		compress, bySize bool
	}{{"both", true, true}, {"compression only", true, false}, {"by size only", false, true}, {"neither", false, false}}
	for _, n := range []int{100_000, 1_000_000} {
		pairs := make([][2]int, 2*n)
		for i := range pairs {
			pairs[i] = [2]int{r.IntN(n), r.IntN(n)}
		}
		for _, c := range variants {
			if n > 100_000 && c.name == "neither" {
				continue // ran for over 9 minutes without finishing
			}
			d := newDSU(n, c.compress, c.bySize)
			start := time.Now()
			for _, p := range pairs {
				d.Union(p[0], p[1])
			}
			for _, p := range pairs {
				d.Same(p[0], p[1])
			}
			t.Logf("random %d: %s: %v, %d groups", n, c.name, time.Since(start), d.Groups)
		}
	}
	// a chain: union(i, i+1) builds one long line without union by size
	for _, c := range []struct {
		name             string
		compress, bySize bool
	}{{"both", true, true}, {"neither", false, false}} {
		m := 100_000
		d := newDSU(m, c.compress, c.bySize)
		start := time.Now()
		for i := 0; i+1 < m; i++ {
			d.Union(i+1, i)
		}
		for i := range m {
			d.Same(0, i)
		}
		t.Logf("chain of %d: %s: %v", m, c.name, time.Since(start))
	}
	// against BFS from scratch after every new edge (small n)
	m := 5000
	edges := [][2]int{}
	d := New(m)
	start := time.Now()
	for range m {
		e := [2]int{r.IntN(m), r.IntN(m)}
		edges = append(edges, e)
		d.Union(e[0], e[1])
		_ = d.Groups
	}
	dsu := time.Since(start)
	start = time.Now()
	for k := range edges {
		groupsByBFS(m, edges[:k+1])
	}
	t.Logf("group count after each of %d edges: dsu %v, bfs from scratch %v", m, dsu, time.Since(start))
}
