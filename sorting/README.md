# Sorting

Part 6 of the series. Insertion sort, merge sort, quicksort (median of
three, and the naive last-item pivot for comparison) and counting sort,
each checked against the standard library on 20,000 random inputs,
including sorted, reversed and all-equal ones.

## Measurements (Go, one laptop)

Random values from 0 to 999:

| n | Insertion | Merge | Quick | Built-in | Counting |
|---|---|---|---|---|---|
| 1,000 | 0.095 ms | 0.066 ms | 0.025 ms | 0.022 ms | 0.004 ms |
| 10,000 | 7.9 ms | 0.82 ms | 0.36 ms | 0.35 ms | 0.013 ms |
| 100,000 | 798 ms | 9.5 ms | 5.6 ms | 3.3 ms | 0.083 ms |
| 1,000,000 | – | 94 ms | 204 ms | 32 ms | 0.9 ms |

1,000,000 values over the full integer range: merge 112 ms, quick 59 ms,
built-in 64 ms. The quicksort here sends every copy of the pivot to one
side, so many duplicates make it slow.

100,000 items already sorted: insertion 0.18 ms, quicksort with the last
item as pivot 3.2 s, quicksort with the median of three 1.1 ms, merge 5.3 ms.
Nearly sorted (1% of neighbours swapped): insertion 0.096 ms, quick 1.1 ms,
built-in 0.55 ms.
