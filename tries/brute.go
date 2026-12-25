package tries

import (
	"sort"
	"strings"
)

// Sorted answers the same questions with a sorted slice and binary
// search, the main alternative to a trie.
type Sorted struct{ words []string }

// NewSorted sorts a copy of words, dropping duplicates.
func NewSorted(words []string) *Sorted {
	w := append([]string(nil), words...)
	sort.Strings(w)
	u := w[:0]
	for i, x := range w {
		if i == 0 || x != w[i-1] {
			u = append(u, x)
		}
	}
	return &Sorted{u}
}

// Complete finds the first word >= p, then reads forward.
func (s *Sorted) Complete(p string, limit int) []string {
	out := []string{}
	for i := sort.SearchStrings(s.words, p); i < len(s.words) && len(out) < limit && strings.HasPrefix(s.words[i], p); i++ {
		out = append(out, s.words[i])
	}
	return out
}

// CountPrefix counts the words in [p, p+"\xff").
func (s *Sorted) CountPrefix(p string) int {
	lo := sort.SearchStrings(s.words, p)
	hi := lo
	for hi < len(s.words) && strings.HasPrefix(s.words[hi], p) {
		hi++
	}
	return hi - lo
}

// ScanComplete checks every word.
func ScanComplete(words []string, p string, limit int) []string {
	s := NewSorted(words)
	out := []string{}
	for _, w := range s.words {
		if strings.HasPrefix(w, p) && len(out) < limit {
			out = append(out, w)
		}
	}
	return out
}

// ShortestRootBrute tries every root.
func ShortestRootBrute(roots []string, w string) string {
	best := w
	for _, r := range roots {
		if strings.HasPrefix(w, r) && len(r) < len(best) {
			best = r
		}
	}
	return best
}
