/***********************************************************************
 internal/numeric - Unicode Numeric_Type lookup and histogram.

 SPDX-License-Identifier: MIT
 SPDX-FileCopyrightText: © 2026 Warren Young <https://tangentsoft.com/ucstat>
***********************************************************************/

package numeric

import "sort"

// Type returns the Numeric_Type for r (Decimal, Digit, Numeric, or None).
// Unlisted code points are None. ok is false only for out-of-range
// code points.
func Type(r rune) (string, bool) {
	if r < 0 || r > 0x10FFFF {
		return "", false
	}
	i := searchRanges(r)
	if i < 0 {
		return "None", true
	}
	return types[i].typ, true
}

func searchRanges(r rune) int {
	lo, hi := 0, len(types)-1
	for lo <= hi {
		mid := (lo + hi) / 2
		e := types[mid]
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

// Label returns t unchanged; Numeric_Type values are already long names.
func Label(t string) string { return t }

// Hist accumulates Numeric_Type counts for observed code points.
type Hist struct {
	counts map[string]int
}

// Observe records the Numeric_Type of r.
func (h *Hist) Observe(r rune) {
	typ, ok := Type(r)
	if !ok {
		return
	}
	if h.counts == nil {
		h.counts = make(map[string]int)
	}
	h.counts[typ]++
}

// Map returns a copy of the type→count map, or nil if empty.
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
	Type  string
	Count int
}

// Entries returns histogram rows sorted by count descending, then by
// type name ascending.
func (h *Hist) Entries() []Entry {
	return SortedEntries(h.counts)
}

// SortedEntries returns map rows sorted by count descending (magnitude),
// then by type name ascending.
func SortedEntries(counts map[string]int) []Entry {
	if len(counts) == 0 {
		return nil
	}
	out := make([]Entry, 0, len(counts))
	for typ, n := range counts {
		out = append(out, Entry{Type: typ, Count: n})
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Count != out[j].Count {
			return out[i].Count > out[j].Count
		}
		return out[i].Type < out[j].Type
	})
	return out
}