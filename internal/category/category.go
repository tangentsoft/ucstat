/***********************************************************************
 internal/category - Unicode General_Category lookup and histogram.

 SPDX-License-Identifier: MIT
 SPDX-FileCopyrightText: © 2026 Warren Young <https://tangentsoft.com/ucstat>
***********************************************************************/

package category

import "sort"

// Category returns the short General_Category alias for r (e.g. "Ll",
// "Lu", "Cn"). ok is false only for out-of-range code points; the UCD
// table covers the full Unicode codespace, including Unassigned (Cn).
func Category(r rune) (string, bool) {
	if r < 0 || r > 0x10FFFF {
		return "", false
	}
	i := searchRanges(r)
	if i < 0 {
		return "", false
	}
	return cats[i].cat, true
}

func searchRanges(r rune) int {
	lo, hi := 0, len(cats)-1
	for lo <= hi {
		mid := (lo + hi) / 2
		e := cats[mid]
		if r < e.lo {
			hi = mid - 1
			continue
		}
		if r > e.hi {
			lo = mid + 1
			continue
		}
		return mid
	}
	return -1
}

// Hist accumulates General_Category counts for observed code points.
type Hist struct {
	counts map[string]int
}

// Observe records the General_Category of r.
func (h *Hist) Observe(r rune) {
	cat, ok := Category(r)
	if !ok {
		return
	}
	if h.counts == nil {
		h.counts = make(map[string]int)
	}
	h.counts[cat]++
}

// Map returns a copy of the category→count map, or nil if empty.
func (h *Hist) Map() map[string]int {
	if len(h.counts) == 0 {
		return nil
	}
	out := make(map[string]int, len(h.counts))
	for k, v := range h.counts {
		out[k] = v
	}
	return out
}

// Entry is one histogram row after stable sorting.
type Entry struct {
	Category string
	Count    int
}

// Entries returns histogram rows sorted by count descending, then by
// category name ascending.
func (h *Hist) Entries() []Entry {
	return SortedEntries(h.counts)
}

// SortedEntries returns map rows sorted by count descending (magnitude),
// then by category name ascending.
func SortedEntries(counts map[string]int) []Entry {
	if len(counts) == 0 {
		return nil
	}
	out := make([]Entry, 0, len(counts))
	for cat, n := range counts {
		out = append(out, Entry{Category: cat, Count: n})
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Count != out[j].Count {
			return out[i].Count > out[j].Count
		}
		return out[i].Category < out[j].Category
	})
	return out
}
