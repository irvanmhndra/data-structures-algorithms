# Trees

Part 8 of the series. Binary trees: in-order and level-order traversal,
depth, a binary search tree (insert and lookup), and checking whether a
tree really is a search tree. Checked against a map, sorting, and slower
ways to compute levels and depth on 20,000 random trees.

## Measurements (Go, one laptop)

100,000 keys inserted into a binary search tree:

| Insert order | Build time | Depth | One lookup |
|---|---|---|---|
| random | 22 ms | 39 | 149 ns |
| sorted | 8.2 s | 100,000 | 75 µs |

For comparison, one lookup in a map took 13 ns, and binary search in a sorted
slice 106 ns.
