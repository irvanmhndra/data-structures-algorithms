# Union-find

Bonus part 13 of the series. Disjoint sets with path compression and union by
size, the first redundant connection, and Kruskal's minimum spanning tree.
Checked against breadth-first search and trying every subset of roads on
3,000 random graphs.

## Measurements (Go, one laptop)

Union then check 2n random pairs:

| Items | Both tricks | Compression only | Union by size only | Neither |
|---|---|---|---|---|
| 100,000 | 3.5 ms | 7.3 ms | 8.2 ms | 36.5 s |
| 1,000,000 | 47 ms | 95 ms | 98 ms | stopped after 9 min |

A chain of 100,000 unions: 0.73 ms with both tricks, 10 s with neither. Group
count after each of 5,000 new edges: 0.15 ms, against 800 ms recounting with
breadth-first search each time.

Turning off path compression alone doesn't fail the correctness tests, only
the measurements: it's a speed trick.
