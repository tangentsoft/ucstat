/***********************************************************************
 internal/binprop - Curated binary properties from PropList and
 DerivedCoreProperties.

 SPDX-License-Identifier: MIT
 SPDX-FileCopyrightText: © 2026 Warren Young <https://tangentsoft.com/ucstat>
***********************************************************************/

package binprop

import "sort"

// Has reports whether r has the named binary property.
func Has(r rune, prop string) bool {
	ranges, ok := propTable[prop]
	if !ok || len(ranges) == 0 {
		return false
	}
	return inRanges(r, ranges)
}

// Props returns the true curated binary properties for r, sorted by name.
func Props(r rune) []string {
	if r < 0 || r > 0x10FFFF {
		return nil
	}
	out := make([]string, 0, 4)
	for _, p := range allProps {
		if Has(r, p) {
			out = append(out, p)
		}
	}
	sort.Strings(out)
	return out
}

// Label returns the property name for display.
func Label(prop string) string { return prop }

func inRanges(r rune, ranges []rangeEntry) bool {
	lo, hi := 0, len(ranges)-1
	for lo <= hi {
		mid := (lo + hi) / 2
		e := ranges[mid]
		if r < e.lo {
			hi = mid - 1
			continue
		}
		if r > e.hi {
			lo = mid + 1
			continue
		}
		return true
	}
	return false
}

// Hist counts how many observed runes have each binary property.
type Hist struct {
	counts map[string]int
}

// Observe records the binary properties of r.
func (h *Hist) Observe(r rune) {
	for _, p := range Props(r) {
		if h.counts == nil {
			h.counts = make(map[string]int)
		}
		h.counts[p]++
	}
}

// Map returns a copy of the property→count map, or nil if empty.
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
	Prop  string
	Count int
}

// Entries returns histogram rows sorted by count descending, then by
// property name ascending.
func (h *Hist) Entries() []Entry {
	return SortedEntries(h.counts)
}

// SortedEntries returns map rows sorted by count descending (magnitude),
// then by property name ascending.
func SortedEntries(counts map[string]int) []Entry {
	if len(counts) == 0 {
		return nil
	}
	out := make([]Entry, 0, len(counts))
	for prop, n := range counts {
		out = append(out, Entry{Prop: prop, Count: n})
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Count != out[j].Count {
			return out[i].Count > out[j].Count
		}
		return out[i].Prop < out[j].Prop
	})
	return out
}