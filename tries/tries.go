// Package tries holds part 12: a trie (prefix tree) with insert, lookup
// and prefix search, autocomplete, and replacing words with their root.
// Words use the letters a to z.
package tries

// Node is one letter position; children[c] holds the next letter 'a'+c.
type Node struct {
	children [26]*Node
	end      bool // a word ends here
	below    int  // how many words pass through or end here
}

// Trie stores words letter by letter, sharing common prefixes.
type Trie struct{ root *Node }

// New returns an empty trie.
func New() *Trie { return &Trie{root: &Node{}} }

// Insert adds a word; adding it again changes nothing.
func (t *Trie) Insert(w string) {
	if t.Contains(w) {
		return
	}
	n := t.root
	n.below++
	for i := range len(w) {
		next := n.children[w[i]-'a']
		if next == nil {
			next = &Node{}
			n.children[w[i]-'a'] = next
		}
		n = next
		n.below++
	}
	n.end = true
}

func (t *Trie) find(p string) *Node {
	n := t.root
	for i := range len(p) {
		n = n.children[p[i]-'a']
		if n == nil {
			return nil
		}
	}
	return n
}

// Contains reports whether w was inserted.
func (t *Trie) Contains(w string) bool {
	n := t.find(w)
	return n != nil && n.end
}

// CountPrefix returns how many words start with p.
func (t *Trie) CountPrefix(p string) int {
	if n := t.find(p); n != nil {
		return n.below
	}
	return 0
}

// Complete returns up to limit words starting with p, in sorted order.
func (t *Trie) Complete(p string, limit int) []string {
	out := []string{}
	n := t.find(p)
	if n == nil {
		return out
	}
	buf := []byte(p)
	var walk func(n *Node)
	walk = func(n *Node) {
		if len(out) >= limit {
			return
		}
		if n.end {
			out = append(out, string(buf))
		}
		for c, child := range n.children { // a to z: sorted for free
			if child != nil && len(out) < limit {
				buf = append(buf, byte('a'+c))
				walk(child)
				buf = buf[:len(buf)-1]
			}
		}
	}
	walk(n)
	return out
}

// ShortestRoot returns the shortest inserted word that is a prefix of
// w, or w itself when there is none.
func (t *Trie) ShortestRoot(w string) string {
	n := t.root
	for i := range len(w) {
		n = n.children[w[i]-'a']
		if n == nil {
			return w
		}
		if n.end {
			return w[:i+1]
		}
	}
	return w
}
