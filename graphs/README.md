# Graphs

Part 10 of the series. Counting islands depth first, the shortest path in a
maze breadth first, Dijkstra's cheapest paths with a heap, and topological
order (Kahn). Checked against union-find, Bellman-Ford and a reachability
matrix on 5,000 random inputs each.

## Measurements (Go, one laptop)

| Task | Time |
|---|---|
| Islands in a 1000×1000 grid, half land (66,692 islands) | 31 ms |
| One island of 1,000,000 cells, explicit stack | 24 ms |
| Shortest path through a 1000×1000 maze (2,002 steps) | 42 ms |

A depth-first walk through the same maze found a path of 3,446 steps.

Dijkstra, 4 random roads per node:

| Nodes | With a heap | Scanning for the closest | Bellman-Ford |
|---|---|---|---|
| 1,000 | 0.18 ms | 4.9 ms | 7.1 ms |
| 10,000 | 2.3 ms | 567 ms | 1.4 s |
| 100,000 | 30 ms | 41.9 s | not run |
