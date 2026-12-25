# Binary search

Part 5 of the series. Classic binary search, the first position where a
value is big enough (which also counts copies), and binary search over the
answers: the smallest truck that ships everything in time. Each is tested
against a brute-force version on 20,000 random inputs.

## Measurements (Go, one laptop)

One search in a sorted slice, averaged over 2,000 random targets:

| n | Look at every item | Binary search | Most steps |
|---|---|---|---|
| 8 | 6 ns | 16 ns | 4 |
| 64 | 31 ns | 33 ns | 7 |
| 1,000 | 472 ns | 65 ns | 10 |
| 100,000 | 25 µs | 86 ns | 17 |
| 1,000,000 | 223 µs | 108 ns | 20 |

Smallest capacity for 10,000 packages in 50 days: trying every capacity
from the heaviest package up took 581 ms, binary search 0.25 ms.
