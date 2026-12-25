# Stacks and queues

Part 3 of the series. Balanced brackets, days until a warmer day (a stack
that stays sorted), a queue made of two stacks, and counting the calls of the
last few seconds with a queue. Each is tested against a brute-force version on
20,000 random inputs.

## Measurements (Go, one laptop)

| n | Warmer day, stack | Looking ahead | Queue, two stacks | Shifting to the front | Recent calls, queue | Counting all |
|---|---|---|---|---|---|---|
| 1,000 | 0.002 ms | 0.19 ms | 0.008 ms | 0.057 ms | 0.007 ms | 0.18 ms |
| 10,000 | 0.021 ms | 18 ms | 0.090 ms | 5.8 ms | 0.071 ms | 17 ms |
| 100,000 | 0.49 ms | 1.74 s | 1.3 ms | 815 ms | 0.73 ms | 1.6 s |

Temperatures fall slowly (the worst case for looking ahead). The queue runs n
pushes and then n pops. Recent calls: one call every 10 ms, a 3-second window.
