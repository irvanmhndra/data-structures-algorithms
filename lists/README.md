# Linked lists

Part 4 of the series. Reversing a list in place, finding the middle and a
cycle with a slow and a fast pointer, and merging two sorted lists. Each is
tested against plain slices on 20,000 random inputs.

## Measurements (Go, one laptop)

Adding n items at the front:

| n | Linked list | Array (everything moves up) |
|---|---|---|
| 1,000 | 0.016 ms | 0.074 ms |
| 10,000 | 0.17 ms | 6.5 ms |
| 100,000 | 1.4 ms | 738 ms |

Summing 1,000,000 numbers: array 0.39 ms, linked list with nodes made in
order 1.2 ms, the same list with its nodes linked in a random memory order
10 ms.

Cycle check on 1,000,000 nodes: slow and fast pointers 0.9 ms and no memory;
a set of visited nodes 73 ms and about 76 MB.
