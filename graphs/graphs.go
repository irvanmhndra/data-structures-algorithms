// Package graphs holds part 10: walking grids and graphs depth first and
// breadth first, Dijkstra's shortest paths, and topological order.
package graphs

// Islands counts groups of '#' cells that touch up, down, left or
// right. Each new island is flooded with an explicit stack, so a huge
// island can't overflow the call stack.
func Islands(grid []string) int {
	if len(grid) == 0 {
		return 0
	}
	h, w := len(grid), len(grid[0])
	seen := make([][]bool, h)
	for i := range seen {
		seen[i] = make([]bool, w)
	}
	count := 0
	for r := range h {
		for c := range w {
			if grid[r][c] != '#' || seen[r][c] {
				continue
			}
			count++ // a land cell nobody reached yet: a new island
			stack := [][2]int{{r, c}}
			seen[r][c] = true
			for len(stack) > 0 {
				p := stack[len(stack)-1]
				stack = stack[:len(stack)-1]
				for _, d := range dirs {
					nr, nc := p[0]+d[0], p[1]+d[1]
					if nr >= 0 && nr < h && nc >= 0 && nc < w &&
						grid[nr][nc] == '#' && !seen[nr][nc] {
						seen[nr][nc] = true
						stack = append(stack, [2]int{nr, nc})
					}
				}
			}
		}
	}
	return count
}

var dirs = [4][2]int{{-1, 0}, {1, 0}, {0, -1}, {0, 1}}

// MazeDistance returns the fewest steps from the top-left to the
// bottom-right cell, moving through '.' cells, or -1. Breadth first:
// every cell at distance d is reached before any at d+1.
func MazeDistance(grid []string) int {
	h, w := len(grid), len(grid[0])
	if grid[0][0] != '.' || grid[h-1][w-1] != '.' {
		return -1
	}
	dist := make([][]int, h)
	for i := range dist {
		dist[i] = make([]int, w)
		for j := range dist[i] {
			dist[i][j] = -1
		}
	}
	dist[0][0] = 0
	queue := [][2]int{{0, 0}}
	for len(queue) > 0 {
		p := queue[0]
		queue = queue[1:]
		for _, d := range dirs {
			nr, nc := p[0]+d[0], p[1]+d[1]
			if nr >= 0 && nr < h && nc >= 0 && nc < w &&
				grid[nr][nc] == '.' && dist[nr][nc] < 0 {
				dist[nr][nc] = dist[p[0]][p[1]] + 1
				queue = append(queue, [2]int{nr, nc})
			}
		}
	}
	return dist[h-1][w-1]
}

// Edge is a road to node To that costs Cost.
type Edge struct{ To, Cost int }

// Dijkstra returns the cheapest cost from src to every node (-1 when
// unreachable). Costs must not be negative. The heap always hands out
// the closest node not yet settled.
func Dijkstra(adj [][]Edge, src int) []int {
	dist := make([]int, len(adj))
	for i := range dist {
		dist[i] = -1
	}
	dist[src] = 0
	h := &pq{{0, src}}
	for h.len() > 0 {
		it := h.pop()
		if it.dist > dist[it.node] {
			continue // an old, longer entry for a node already settled
		}
		for _, e := range adj[it.node] {
			nd := it.dist + e.Cost
			if dist[e.To] < 0 || nd < dist[e.To] {
				dist[e.To] = nd
				h.push(pqItem{nd, e.To})
			}
		}
	}
	return dist
}

// DijkstraNoHeap finds the closest unsettled node by scanning all nodes.
func DijkstraNoHeap(adj [][]Edge, src int) []int {
	n := len(adj)
	dist := make([]int, n)
	done := make([]bool, n)
	for i := range dist {
		dist[i] = -1
	}
	dist[src] = 0
	for {
		u := -1
		for v := range n {
			if !done[v] && dist[v] >= 0 && (u < 0 || dist[v] < dist[u]) {
				u = v
			}
		}
		if u < 0 {
			return dist
		}
		done[u] = true
		for _, e := range adj[u] {
			if nd := dist[u] + e.Cost; dist[e.To] < 0 || nd < dist[e.To] {
				dist[e.To] = nd
			}
		}
	}
}

// BellmanFord relaxes every edge n-1 times: slow, but obviously right.
func BellmanFord(adj [][]Edge, src int) []int {
	n := len(adj)
	dist := make([]int, n)
	for i := range dist {
		dist[i] = -1
	}
	dist[src] = 0
	for range n {
		for u := range n {
			if dist[u] < 0 {
				continue
			}
			for _, e := range adj[u] {
				if nd := dist[u] + e.Cost; dist[e.To] < 0 || nd < dist[e.To] {
					dist[e.To] = nd
				}
			}
		}
	}
	return dist
}

type pqItem struct{ dist, node int }
type pq []pqItem

func (h *pq) len() int { return len(*h) }
func (h *pq) push(x pqItem) {
	*h = append(*h, x)
	a := *h
	for i := len(a) - 1; i > 0 && a[i].dist < a[(i-1)/2].dist; i = (i - 1) / 2 {
		a[i], a[(i-1)/2] = a[(i-1)/2], a[i]
	}
}
func (h *pq) pop() pqItem {
	a := *h
	top := a[0]
	a[0] = a[len(a)-1]
	a = a[:len(a)-1]
	for i := 0; ; {
		s, l, r := i, 2*i+1, 2*i+2
		if l < len(a) && a[l].dist < a[s].dist {
			s = l
		}
		if r < len(a) && a[r].dist < a[s].dist {
			s = r
		}
		if s == i {
			break
		}
		a[i], a[s] = a[s], a[i]
		i = s
	}
	*h = a
	return top
}

// TopoOrder returns an order of nodes 0..n-1 where every edge u→v has u
// before v (Kahn's algorithm), or nil when the edges form a cycle.
func TopoOrder(n int, edges [][2]int) []int {
	out := make([][]int, n)
	indeg := make([]int, n)
	for _, e := range edges {
		out[e[0]] = append(out[e[0]], e[1])
		indeg[e[1]]++
	}
	queue := []int{}
	for v := range n {
		if indeg[v] == 0 {
			queue = append(queue, v) // nothing has to come before v
		}
	}
	order := []int{}
	for len(queue) > 0 {
		u := queue[0]
		queue = queue[1:]
		order = append(order, u)
		for _, v := range out[u] {
			indeg[v]--
			if indeg[v] == 0 {
				queue = append(queue, v)
			}
		}
	}
	if len(order) < n {
		return nil // some nodes wait on each other in a circle
	}
	return order
}
