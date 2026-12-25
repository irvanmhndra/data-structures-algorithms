package graphs

import (
	"math/rand/v2"
	"slices"
	"strings"
	"testing"
	"time"
)

func randomGrid(r *rand.Rand, h, w int, land byte, p float64) []string {
	g := make([]string, h)
	for i := range g {
		b := make([]byte, w)
		for j := range b {
			if r.Float64() < p {
				b[j] = land
			} else if land == '#' {
				b[j] = '.'
			} else {
				b[j] = '#'
			}
		}
		g[i] = string(b)
	}
	return g
}

// islandsUnionFind joins neighbouring land cells and counts the groups.
func islandsUnionFind(g []string) int {
	h, w := len(g), len(g[0])
	parent := make([]int, h*w)
	for i := range parent {
		parent[i] = i
	}
	var find func(x int) int
	find = func(x int) int {
		for parent[x] != x {
			x = parent[x]
		}
		return x
	}
	for r := range h {
		for c := range w {
			if g[r][c] != '#' {
				continue
			}
			if r+1 < h && g[r+1][c] == '#' {
				parent[find(r*w+c)] = find((r+1)*w + c)
			}
			if c+1 < w && g[r][c+1] == '#' {
				parent[find(r*w+c)] = find(r*w + c + 1)
			}
		}
	}
	count := 0
	for r := range h {
		for c := range w {
			if g[r][c] == '#' && find(r*w+c) == r*w+c {
				count++
			}
		}
	}
	return count
}

// gridGraph turns open cells into a graph with cost-1 edges.
func gridGraph(g []string) [][]Edge {
	h, w := len(g), len(g[0])
	adj := make([][]Edge, h*w)
	for r := range h {
		for c := range w {
			if g[r][c] != '.' {
				continue
			}
			for _, d := range dirs {
				nr, nc := r+d[0], c+d[1]
				if nr >= 0 && nr < h && nc >= 0 && nc < w && g[nr][nc] == '.' {
					adj[r*w+c] = append(adj[r*w+c], Edge{nr*w + nc, 1})
				}
			}
		}
	}
	return adj
}

func randomGraph(r *rand.Rand, n, m, maxCost int) [][]Edge {
	adj := make([][]Edge, n)
	for range m {
		u := r.IntN(n)
		adj[u] = append(adj[u], Edge{r.IntN(n), r.IntN(maxCost + 1)})
	}
	return adj
}

func hasCycleBrute(n int, edges [][2]int) bool {
	reach := make([][]bool, n)
	for i := range reach {
		reach[i] = make([]bool, n)
	}
	for _, e := range edges {
		reach[e[0]][e[1]] = true
	}
	for k := range n {
		for i := range n {
			for j := range n {
				if reach[i][k] && reach[k][j] {
					reach[i][j] = true
				}
			}
		}
	}
	for i := range n {
		if reach[i][i] {
			return true
		}
	}
	return false
}

func TestAgainstBruteForce(t *testing.T) {
	r := rand.New(rand.NewPCG(1, 2))
	for range 5000 {
		h, w := 1+r.IntN(8), 1+r.IntN(8)
		g := randomGrid(r, h, w, '#', 0.45)
		if a, b := Islands(g), islandsUnionFind(g); a != b {
			t.Fatalf("islands %q: %d, want %d", g, a, b)
		}
		m := randomGrid(r, h, w, '.', 0.7)
		want := -1
		if m[0][0] == '.' && m[h-1][w-1] == '.' {
			want = BellmanFord(gridGraph(m), 0)[h*w-1]
		}
		if got := MazeDistance(m); got != want {
			t.Fatalf("maze %q: %d, want %d", m, got, want)
		}
		n := 1 + r.IntN(9)
		adj := randomGraph(r, n, r.IntN(3*n), 9)
		bf := BellmanFord(adj, 0)
		if d := Dijkstra(adj, 0); !slices.Equal(d, bf) {
			t.Fatalf("dijkstra %v: %v, want %v", adj, d, bf)
		}
		if d := DijkstraNoHeap(adj, 0); !slices.Equal(d, bf) {
			t.Fatalf("dijkstra no heap: %v, want %v", d, bf)
		}
		edges := [][2]int{}
		for range r.IntN(2 * n) {
			u, v := r.IntN(n), r.IntN(n)
			if r.IntN(4) > 0 && u > v { // mostly forward edges
				u, v = v, u
			}
			edges = append(edges, [2]int{u, v})
		}
		order := TopoOrder(n, edges)
		if (order == nil) != hasCycleBrute(n, edges) {
			t.Fatalf("topo %d %v: %v", n, edges, order)
		}
		if order != nil {
			pos := make([]int, n)
			for i, v := range order {
				pos[v] = i
			}
			for _, e := range edges {
				if pos[e[0]] >= pos[e[1]] {
					t.Fatalf("topo %v breaks %v", order, e)
				}
			}
		}
	}
}

func TestGrowth(t *testing.T) {
	if testing.Short() {
		t.Skip()
	}
	r := rand.New(rand.NewPCG(3, 4))
	g := randomGrid(r, 1000, 1000, '#', 0.5)
	start := time.Now()
	n := Islands(g)
	t.Logf("islands 1000x1000 half land: %d islands, %v", n, time.Since(start))
	full := make([]string, 1000)
	for i := range full {
		full[i] = strings.Repeat("#", 1000)
	}
	start = time.Now()
	Islands(full)
	t.Logf("one island of 1,000,000 cells: %v", time.Since(start))

	m := randomGrid(r, 1000, 1000, '.', 0.7)
	m[0] = "." + m[0][1:]
	m[999] = m[999][:999] + "."
	start = time.Now()
	d := MazeDistance(m)
	t.Logf("maze 1000x1000: distance %d, %v", d, time.Since(start))
	// A depth-first walk finds a path too, but not the shortest one.
	t.Logf("maze: depth-first path length %d", dfsPathLength(m))

	for _, nodes := range []int{1_000, 10_000, 100_000} {
		adj := randomGraph(r, nodes, 4*nodes, 100)
		start = time.Now()
		a := Dijkstra(adj, 0)
		heap := time.Since(start)
		start = time.Now()
		b := DijkstraNoHeap(adj, 0)
		scan := time.Since(start)
		bfs := "skipped"
		if nodes <= 10_000 {
			start = time.Now()
			c := BellmanFord(adj, 0)
			bfs = time.Since(start).String()
			if !slices.Equal(a, c) {
				t.Fatal("bellman-ford disagrees")
			}
		}
		if !slices.Equal(a, b) {
			t.Fatal("no-heap disagrees")
		}
		t.Logf("dijkstra %d nodes, %d edges: heap %v, scan %v, bellman-ford %s",
			nodes, 4*nodes, heap, scan, bfs)
	}
}

// dfsPathLength walks depth first (always trying down, right, up, left)
// and returns the length of the first path it finds to the corner.
func dfsPathLength(g []string) int {
	h, w := len(g), len(g[0])
	seen := make([][]bool, h)
	for i := range seen {
		seen[i] = make([]bool, w)
	}
	type frame struct{ r, c, depth int }
	stack := []frame{{0, 0, 0}}
	seen[0][0] = true
	order := [4][2]int{{0, -1}, {-1, 0}, {0, 1}, {1, 0}} // pushed last = tried first: down
	for len(stack) > 0 {
		f := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		if f.r == h-1 && f.c == w-1 {
			return f.depth
		}
		for _, d := range order {
			nr, nc := f.r+d[0], f.c+d[1]
			if nr >= 0 && nr < h && nc >= 0 && nc < w && g[nr][nc] == '.' && !seen[nr][nc] {
				seen[nr][nc] = true
				stack = append(stack, frame{nr, nc, f.depth + 1})
			}
		}
	}
	return -1
}
