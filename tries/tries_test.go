package tries

import (
	"math/rand/v2"
	"slices"
	"strings"
	"testing"
	"time"
)

func randWord(r *rand.Rand, alphabet string, max int) string {
	var b strings.Builder
	for range r.IntN(max + 1) {
		b.WriteByte(alphabet[r.IntN(len(alphabet))])
	}
	return b.String()
}

func TestAgainstBruteForce(t *testing.T) {
	r := rand.New(rand.NewPCG(1, 2))
	for range 3000 {
		words := []string{}
		tr := New()
		for range r.IntN(30) {
			w := randWord(r, "abc", 5)
			if w == "" {
				continue // roots and words have at least one letter
			}
			words = append(words, w)
			tr.Insert(w)
		}
		s := NewSorted(words)
		for range 10 {
			q := randWord(r, "abc", 4)
			if tr.Contains(q) != slices.Contains(words, q) {
				t.Fatalf("contains %q in %v", q, words)
			}
			if a, b := tr.CountPrefix(q), s.CountPrefix(q); a != b {
				t.Fatalf("count %q in %v: %d, want %d", q, words, a, b)
			}
			lim := r.IntN(6)
			if a, b := tr.Complete(q, lim), ScanComplete(words, q, lim); !slices.Equal(a, b) {
				t.Fatalf("complete %q in %v: %v, want %v", q, words, a, b)
			}
			if a, b := s.Complete(q, lim), ScanComplete(words, q, lim); !slices.Equal(a, b) {
				t.Fatalf("sorted complete %q: %v, want %v", q, a, b)
			}
			if a, b := tr.ShortestRoot(q), ShortestRootBrute(words, q); a != b {
				t.Fatalf("root %q in %v: %q, want %q", q, words, a, b)
			}
		}
	}
}

func TestGrowth(t *testing.T) {
	if testing.Short() {
		t.Skip()
	}
	r := rand.New(rand.NewPCG(3, 4))
	words := make([]string, 200_000)
	for i := range words {
		words[i] = randWord(r, "abcdefghijklmnopqrstuvwxyz", 10) + "x"
	}
	start := time.Now()
	tr := New()
	for _, w := range words {
		tr.Insert(w)
	}
	build := time.Since(start)
	start = time.Now()
	s := NewSorted(words)
	t.Logf("build 200,000 words: trie %v, sorted slice %v", build, time.Since(start))
	prefixes := make([]string, 100_000)
	for i := range prefixes {
		prefixes[i] = randWord(r, "abcdefghijklmnopqrstuvwxyz", 3)
	}
	start = time.Now()
	for _, p := range prefixes {
		tr.Complete(p, 5)
	}
	tt := time.Since(start)
	start = time.Now()
	for _, p := range prefixes {
		s.Complete(p, 5)
	}
	t.Logf("100,000 autocompletes (5 results): trie %v, sorted slice %v", tt, time.Since(start))
	start = time.Now()
	for _, p := range prefixes[:200] {
		ScanComplete(words, p, 5)
	}
	t.Logf("200 autocompletes by scanning every word: %v", time.Since(start))
	roots := make([]string, 1000)
	for i := range roots {
		roots[i] = randWord(r, "abcdefghijklmnopqrstuvwxyz", 3) + "a"
	}
	rt := New()
	for _, x := range roots {
		rt.Insert(x)
	}
	start = time.Now()
	for _, w := range words {
		rt.ShortestRoot(w)
	}
	tr2 := time.Since(start)
	start = time.Now()
	for _, w := range words {
		ShortestRootBrute(roots, w)
	}
	t.Logf("roots for 200,000 words, 1,000 roots: trie %v, try every root %v", tr2, time.Since(start))
}
