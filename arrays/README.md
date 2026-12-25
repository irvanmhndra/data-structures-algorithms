# Arrays: two pointers and sliding windows

Part 1 of the series. Two sum on a sorted array, moving zeroes to the end,
the longest part of a string without a repeated character, and the largest
sum of a run (Kadane). Each is tested against trying everything, on 20,000
random inputs.

## Measurements (Go, one laptop)

| n | Two sum, all pairs | Two pointers | Max run, all runs | Kadane |
|---|---|---|---|---|
| 1,000 | 195 µs | 1 µs | 337 µs | 1.1 µs |
| 10,000 | 17 ms | 10 µs | 30 ms | 9.8 µs |
| 100,000 | 1.76 s | 88 µs | 3.0 s | 98 µs |

Longest unique part of a text with 95 different characters: checking every
start 3.6 ms / 38 ms / 381 ms, the sliding window 23 µs / 151 µs / 1.5 ms.
Checking every start stays linear here only because no part can be longer
than 95 characters.
