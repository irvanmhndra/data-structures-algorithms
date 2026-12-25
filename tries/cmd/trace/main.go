// Command trace runs the examples of part 12 and prints them. It panics
// if a result differs from the real code.
package main

import (
	"fmt"
	"slices"
	"strings"
	"tries"
)

func main() {
	words := []string{"car", "cart", "care", "cat", "do", "dog"}
	t := tries.New()
	for _, w := range words {
		t.Insert(w)
	}
	fmt.Printf("\n| Prefix | Words below | Complete |\n|---|---|---|\n")
	for _, p := range []string{"", "c", "ca", "car", "d", "x"} {
		c := t.Complete(p, 10)
		want := []string{}
		for _, w := range []string{"car", "care", "cart", "cat", "do", "dog"} {
			if strings.HasPrefix(w, p) {
				want = append(want, w)
			}
		}
		if !slices.Equal(c, want) || t.CountPrefix(p) != len(want) {
			panic("complete")
		}
		label := "`" + p + "`"
		if p == "" {
			label = "(empty)"
		}
		list := strings.Join(c, ", ")
		if list == "" {
			list = "–"
		}
		fmt.Printf("| %s | %d | %s |\n", label, t.CountPrefix(p), list)
	}
	fmt.Println("\ncontains car, ca:", t.Contains("car"), t.Contains("ca"))

	roots := tries.New()
	for _, r := range []string{"cat", "bat", "rat", "ca"} {
		roots.Insert(r)
	}
	sentence := "the cattle was rattled by the battery"
	fmt.Printf("\n| Word | Walk | Becomes |\n|---|---|---|\n")
	out := []string{}
	for _, w := range strings.Fields(sentence) {
		got := roots.ShortestRoot(w)
		walk := ""
		for i := 1; i <= len(w); i++ {
			if roots.CountPrefix(w[:i]) == 0 {
				walk = fmt.Sprintf("no root starts with %s: stop", w[:i])
				break
			}
			if roots.Contains(w[:i]) {
				walk = fmt.Sprintf("%s is a root: stop", w[:i])
				break
			}
		}
		if walk == "" {
			walk = "ran out of letters"
		}
		fmt.Printf("| %s | %s | %s |\n", w, walk, got)
		out = append(out, got)
	}
	if strings.Join(out, " ") != "the ca was rat by the bat" {
		panic("roots")
	}
	fmt.Println("\n" + strings.Join(out, " "))
	fmt.Println("\nall tables match the real code")
}
