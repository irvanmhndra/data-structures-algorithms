# Tries

Bonus part 12 of the series. A trie (prefix tree) with 26-letter nodes:
insert, contains, count by prefix, autocomplete and the shortest root of a
word. Checked against a sorted slice and plain scanning on 3,000 random sets.

## Measurements (Go, one laptop)

200,000 random words:

| Task | Trie | Sorted slice + binary search | Scan every word |
|---|---|---|---|
| Build | 55 ms | 29 ms | – |
| 100,000 autocompletes, 5 results | 119 ms | 26 ms | about 47 min (28 ms each) |

Shortest of 1,000 roots for each of 200,000 words: trie 1.4 ms, trying every
root 551 ms. A first version with map children was 4 times slower at
autocomplete (478 ms), mostly from sorting the letters at every node.
