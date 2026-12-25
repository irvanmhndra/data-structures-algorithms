# Heaps

Part 9 of the series. A binary min-heap in a slice, the k largest values,
merging k sorted lists, and the running median with two heaps. Checked
against sorting on 20,000 random inputs.

## Measurements (Go, one laptop)

The k largest of 1,000,000 random values:

| k | Heap of size k | Sort everything |
|---|---|---|
| 10 | 0.63 ms | 64 ms |
| 1,000 | 1.1 ms | 63 ms |
| 100,000 | 29 ms | 63 ms |

Merging sorted lists, 1,000,000 values in total:

| Lists | Heap | Check every front | Join and sort |
|---|---|---|---|
| 10 | 18 ms | 25 ms | 31 ms |
| 100 | 35 ms | 172 ms | 41 ms |
| 1,000 | 57 ms | 1,531 ms | 48 ms |

Running median of 100,000 values: two heaps 5.0 ms, inserting into a sorted
slice 359 ms.
