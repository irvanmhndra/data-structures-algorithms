# Recursion and backtracking

Part 7 of the series. Naive recursive Fibonacci (to count calls), every
subset, every permutation, and the n-queens puzzle, which gives up on a
square as soon as it's attacked. Checked against bitmask subsets, n!
distinct permutations, and an n-queens version that fills every board.

## Measurements (Go, one laptop)

| | Result | Time |
|---|---|---|
| fib(30), naive | 2,692,537 calls | 6.7 ms |
| fib(40), naive | 331,160,281 calls | 1.05 s |
| subsets of 20 | 1,048,576 | 135 ms |
| permutations of 10 | 3,628,800 | 561 ms |

N-queens:

| n | Solutions | Placements tried | Time | Fill every board |
|---|---|---|---|---|
| 6 | 4 | 152 | 0.008 ms | 46,656 boards, 0.32 ms |
| 8 | 92 | 2,056 | 0.075 ms | 16,777,216 boards, 93 ms |
| 10 | 724 | 35,538 | 1.8 ms | 10 billion boards, not run |
| 12 | 14,200 | 856,188 | 43 ms | 8.9 trillion boards, not run |

How deep a tiny recursive function went before the stack ran out: Ruby
10,919 calls, Node 10,346, Rust (debug build, main thread) more than
50,000 but less than 200,000, Go 10,000,000 without trouble.
