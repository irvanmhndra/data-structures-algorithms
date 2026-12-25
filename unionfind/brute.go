package unionfind

// groupsByBFS counts groups by walking the graph from scratch.
func groupsByBFS(n int, edges [][2]int) []int {
	adj := make([][]int, n)
	for _, e := range edges {
		adj[e[0]] = append(adj[e[0]], e[1])
		adj[e[1]] = append(adj[e[1]], e[0])
	}
	label := make([]int, n)
	for i := range label {
		label[i] = -1
	}
	g := 0
	for s := range n {
		if label[s] >= 0 {
			continue
		}
		label[s] = g
		q := []int{s}
		for len(q) > 0 {
			u := q[0]
			q = q[1:]
			for _, v := range adj[u] {
				if label[v] < 0 {
					label[v] = g
					q = append(q, v)
				}
			}
		}
		g++
	}
	return label
}

// minSpanningBrute tries every subset of roads (small inputs only).
func minSpanningBrute(n int, roads []Road) int {
	best := -1
	for mask := 0; mask < 1<<len(roads); mask++ {
		edges, cost := [][2]int{}, 0
		for i, r := range roads {
			if mask&(1<<i) != 0 {
				edges = append(edges, [2]int{r.A, r.B})
				cost += r.Cost
			}
		}
		l := groupsByBFS(n, edges)
		ok := true
		for _, x := range l {
			if x != 0 {
				ok = false
			}
		}
		if ok && (best < 0 || cost < best) {
			best = cost
		}
	}
	return best
}
