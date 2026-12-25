# Hash maps and sets

Part 2 of the series. Two sum without sorting, finding a duplicate, grouping
anagrams, the first character that appears once, and counting the runs that
add up to k with prefix sums. Each is tested against a brute-force version on
20,000 random inputs.

## Measurements (Go, one laptop)

| n | Two sum, map | Two sum, all pairs | Duplicate, set | Sort first | All pairs | Runs to k, map | All runs |
|---|---|---|---|---|---|---|---|
| 1,000 | 0.11 ms | 0.34 ms | 0.10 ms | 0.05 ms | 0.30 ms | 0.04 ms | 0.23 ms |
| 10,000 | 0.96 ms | 19 ms | 0.45 ms | 0.67 ms | 17 ms | 0.14 ms | 16 ms |
| 100,000 | 10 ms | 2.1 s | 6.7 ms | 5.8 ms | 1.65 s | 1.6 ms | 1.57 s |

One million ints: 8 MB in a slice, 30 MB in a `map[int]int`.
