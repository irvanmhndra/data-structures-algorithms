// Package search holds part 5: binary search, the "first position where"
// version, and binary search over the answer instead of an array.
package search

// Search returns the index of target in the sorted slice a, or -1.
func Search(a []int, target int) int {
	lo, hi := 0, len(a)-1 // the part that might still hold target
	for lo <= hi {
		mid := lo + (hi-lo)/2
		switch {
		case a[mid] == target:
			return mid
		case a[mid] < target:
			lo = mid + 1 // target is to the right of mid
		default:
			hi = mid - 1 // target is to the left of mid
		}
	}
	return -1
}

// SearchBrute looks at every item.
func SearchBrute(a []int, target int) int {
	for i, v := range a {
		if v == target {
			return i
		}
	}
	return -1
}

// LowerBound returns the first index i with a[i] >= target, or len(a).
func LowerBound(a []int, target int) int {
	lo, hi := 0, len(a) // the answer is somewhere in [lo, hi]
	for lo < hi {
		mid := lo + (hi-lo)/2
		if a[mid] < target {
			lo = mid + 1
		} else {
			hi = mid
		}
	}
	return lo
}

// LowerBoundBrute walks from the left.
func LowerBoundBrute(a []int, target int) int {
	for i, v := range a {
		if v >= target {
			return i
		}
	}
	return len(a)
}

// Count returns how often target appears in the sorted slice a.
func Count(a []int, target int) int {
	return LowerBound(a, target+1) - LowerBound(a, target)
}

// Fits says whether the packages, in order, can be shipped within days
// when one truck carries at most capacity a day.
func Fits(weights []int, capacity, days int) bool {
	used, load := 1, 0
	for _, w := range weights {
		if load+w > capacity {
			used++
			load = 0
		}
		load += w
	}
	return used <= days
}

// MinCapacity returns the smallest capacity that ships everything within
// days. weights must be non-empty and positive, days at least 1.
func MinCapacity(weights []int, days int) int {
	lo, hi := 0, 0
	for _, w := range weights {
		lo = max(lo, w) // the heaviest package must fit
		hi += w         // one day for everything always works
	}
	for lo < hi {
		mid := lo + (hi-lo)/2
		if Fits(weights, mid, days) {
			hi = mid
		} else {
			lo = mid + 1
		}
	}
	return lo
}

// MinCapacityBrute tries every capacity from the heaviest package up.
func MinCapacityBrute(weights []int, days int) int {
	c := 0
	for _, w := range weights {
		c = max(c, w)
	}
	for !Fits(weights, c, days) {
		c++
	}
	return c
}
