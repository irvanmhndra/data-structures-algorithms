// Command trace runs the examples of part 10 and prints every step. It
// panics if a result differs from the real code.
package main

import (
	"fmt"
	"graphs"
	"slices"
	"strings"
)

var dirs = [4][2]int{{-1, 0}, {1, 0}, {0, -1}, {0, 1}}

func islands(grid []string) int {
	h, w := len(grid), len(grid[0])
	label := make([][]byte, h)
	for i := range label {
		label[i] = []byte(grid[i])
	}
	count := 0
	for r := range h {
		for c := range w {
			if label[r][c] != '#' {
				continue
			}
			count++
			mark := byte('A' + count - 1)
			stack := [][2]int{{r, c}}
			label[r][c] = mark
			for len(stack) > 0 {
				p := stack[len(stack)-1]
				stack = stack[:len(stack)-1]
				for _, d := range dirs {
					nr, nc := p[0]+d[0], p[1]+d[1]
					if nr >= 0 && nr < h && nc >= 0 && nc < w && label[nr][nc] == '#' {
						label[nr][nc] = mark
						stack = append(stack, [2]int{nr, nc})
					}
				}
			}
		}
	}
	for _, l := range label {
		fmt.Println(string(l))
	}
	return count
}

func maze(grid []string) int {
	h, w := len(grid), len(grid[0])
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
			if nr >= 0 && nr < h && nc >= 0 && nc < w && grid[nr][nc] == '.' && dist[nr][nc] < 0 {
				dist[nr][nc] = dist[p[0]][p[1]] + 1
				queue = append(queue, [2]int{nr, nc})
			}
		}
	}
	for r := range h {
		cells := []string{}
		for c := range w {
			switch {
			case grid[r][c] == '#':
				cells = append(cells, " #")
			case dist[r][c] < 0:
				cells = append(cells, " ?")
			default:
				cells = append(cells, fmt.Sprintf("%2d", dist[r][c]))
			}
		}
		fmt.Println(strings.Join(cells, " "))
	}
	return dist[h-1][w-1]
}

func dijkstra(names string, adj [][]graphs.Edge) []int {
	n := len(adj)
	dist := make([]int, n)
	done := make([]bool, n)
	for i := range dist {
		dist[i] = -1
	}
	dist[0] = 0
	fmt.Println("| Settle | Distance | Roads checked | Distances after |")
	fmt.Println("|---|---|---|---|")
	for {
		u := -1
		for v := range n {
			if !done[v] && dist[v] >= 0 && (u < 0 || dist[v] < dist[u]) {
				u = v
			}
		}
		if u < 0 {
			break
		}
		done[u] = true
		checks := []string{}
		for _, e := range adj[u] {
			nd := dist[u] + e.Cost
			switch {
			case done[e.To]:
				checks = append(checks, fmt.Sprintf("%c settled", names[e.To]))
			case dist[e.To] < 0 || nd < dist[e.To]:
				checks = append(checks, fmt.Sprintf("%c: %d, better", names[e.To], nd))
				dist[e.To] = nd
			default:
				checks = append(checks, fmt.Sprintf("%c: %d, not better than %d", names[e.To], nd, dist[e.To]))
			}
		}
		state := []string{}
		for v := range n {
			d := "∞"
			if dist[v] >= 0 {
				d = fmt.Sprint(dist[v])
			}
			state = append(state, fmt.Sprintf("%c %s", names[v], d))
		}
		ch := "–"
		if len(checks) > 0 {
			ch = strings.Join(checks, "; ")
		}
		fmt.Printf("| %c | %d | %s | %s |\n", names[u], dist[u], ch, strings.Join(state, ", "))
	}
	return dist
}

func topo(names []string, edges [][2]int) []int {
	n := len(names)
	out := make([][]int, n)
	indeg := make([]int, n)
	for _, e := range edges {
		out[e[0]] = append(out[e[0]], e[1])
		indeg[e[1]]++
	}
	queue := []int{}
	for v := range n {
		if indeg[v] == 0 {
			queue = append(queue, v)
		}
	}
	fmt.Println("| Take | Now free to take | Waiting list after |")
	fmt.Println("|---|---|---|")
	order := []int{}
	for len(queue) > 0 {
		u := queue[0]
		queue = queue[1:]
		order = append(order, u)
		freed := []string{}
		for _, v := range out[u] {
			indeg[v]--
			if indeg[v] == 0 {
				queue = append(queue, v)
				freed = append(freed, names[v])
			}
		}
		q := []string{}
		for _, v := range queue {
			q = append(q, names[v])
		}
		f, qs := "–", "–"
		if len(freed) > 0 {
			f = strings.Join(freed, ", ")
		}
		if len(q) > 0 {
			qs = strings.Join(q, ", ")
		}
		fmt.Printf("| %s | %s | %s |\n", names[u], f, qs)
	}
	return order
}

func main() {
	g := []string{"##..#", "#...#", "..#..", "##.##"}
	fmt.Printf("\nIslands, each labelled with a letter in the order it's found:\n\n")
	k := islands(g)
	fmt.Printf("\n%d islands\n", k)

	m := []string{"...#.", ".#...", ".#.#.", "...#."}
	fmt.Printf("\nMaze distances from the top-left (# is a wall):\n\n")
	d := maze(m)
	fmt.Printf("\ndistance to the bottom-right: %d\n", d)

	names := "ABCDE"
	adj := [][]graphs.Edge{
		{{To: 1, Cost: 4}, {To: 2, Cost: 1}},
		{{To: 3, Cost: 1}},
		{{To: 1, Cost: 2}, {To: 3, Cost: 5}},
		{{To: 4, Cost: 3}},
		{},
	}
	fmt.Printf("\nDijkstra from A: A→B 4, A→C 1, C→B 2, B→D 1, C→D 5, D→E 3\n\n")
	dd := dijkstra(names, adj)

	courses := []string{"Intro", "Data", "Algorithms", "Databases", "Systems"}
	edges := [][2]int{{0, 1}, {1, 2}, {1, 3}, {2, 4}, {3, 4}}
	fmt.Printf("\nCourse order: Intro→Data, Data→Algorithms, Data→Databases, Algorithms→Systems, Databases→Systems\n\n")
	o := topo(courses, edges)

	if k != graphs.Islands(g) || d != graphs.MazeDistance(m) ||
		!slices.Equal(dd, graphs.Dijkstra(adj, 0)) || !slices.Equal(o, graphs.TopoOrder(5, edges)) {
		panic("a table doesn't match the real code")
	}
	fmt.Println("\nall tables match the real code")
}
