# Greedy and intervals

Bonus part 14 of the series. Merging intervals, meeting rooms, the most
meetings in one room (earliest end first), and prefix sums. Checked against
brute force on 5,000 random inputs.

## Measurements (Go, one laptop)

| Task | Time |
|---|---|
| Merge 1,000,000 intervals | 224 ms |
| Rooms for 1,000,000 meetings | 200 ms |
| Most meetings of 1,000,000 | 233 ms |
| Most of 22 meetings, trying every subset | 3.7 s |

On 10,000 random days of 8 meetings, picking by earliest start gave a wrong
answer 2,437 times, shortest first 377 times, earliest end never.

100,000 range sums over 1,000,000 numbers: 4.9 ms with prefix sums, 20.3 s
adding each range. Subarrays summing to 50 in 20,000 numbers: 1.8 ms with
prefix sums and a hash map, 158 ms checking every pair.
