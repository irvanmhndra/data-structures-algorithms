# Algorithms

Code for the data structures and algorithms series on irvanmahendra.com.
Each folder is one part, a Go module with tests that compare every fast
version with a slow, obvious one, and a `cmd/trace` program that prints the
step-by-step tables of the article from a real run.

```bash
cd arrays
go test ./...                 # correctness against brute force
go test -run Growth -v ./...  # how the times grow
go run ./cmd/trace            # the tables
```

1. [arrays](arrays/README.md): two pointers, slow and fast pointers, sliding window, Kadane
2. [hashing](hashing/README.md): two sum with a map, sets, grouping keys, counting, prefix sums
3. [stacks](stacks/README.md): brackets, a sorted stack, a queue from two stacks, a time window
4. [lists](lists/README.md): reverse, middle, cycle, merge
5. [search](search/README.md): binary search, lower bound, search over the answer
6. [sorting](sorting/README.md): insertion, merge, quick, counting
7. [backtracking](backtracking/README.md): recursion, subsets, permutations, n-queens
8. [trees](trees/README.md): traversals, depth, binary search tree, validation
9. [heaps](heaps/README.md): min-heap, top k, merge k lists, running median
10. [graphs](graphs/README.md): islands, maze shortest path, Dijkstra, topological order
11. [dp](dp/README.md): stairs, fewest coins, longest common subsequence, knapsack
12. [tries](tries/README.md): prefix tree, autocomplete, shortest root (bonus)
13. [unionfind](unionfind/README.md): disjoint sets, redundant connection, Kruskal (bonus)
14. [greedy](greedy/README.md): merge intervals, meeting rooms, most meetings, prefix sums (bonus)
