# Dynamic programming

Part 11, the last part of the series. Climbing stairs (naive, remembered and
bottom up), the fewest coins, the longest common subsequence and the 0/1
knapsack. Checked against brute force on 5,000 random inputs each.

## Measurements (Go, one laptop)

| Problem | Brute force | Dynamic programming |
|---|---|---|
| Ways to climb 40 stairs | 331,160,281 calls, 660 ms | 79 calls |
| Fewest coins for 40 (coins 1, 3, 4) | 1.15 s | 5 µs |
| Common subsequence, 24 letters each | 1.43 s | 3 µs |
| Knapsack, 24 items | 830 ms | 18 µs |

The fewest coins for 1,000,000 took 5.7 ms. The common subsequence of two
10,000-letter strings took 304 ms with the full table (about 800 MB) and
208 ms keeping two rows (160 KB).
