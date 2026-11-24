/***********************************************************************
 internal/script - Unicode Script lookup and histogram.

 SPDX-License-Identifier: MIT
 SPDX-FileCopyrightText: © 2026 Warren Young <https://tangentsoft.com/ucstat>
***********************************************************************/

package script

import "sort"

// Script returns the abbreviated Script property value for r (e.g.
// "Latn", "Zyyy", "Zinh", "Zzzz"). Code points not listed in Scripts.txt
// are Unknown (Zzzz), matching the UCD @missing default. ok is false
// only for out-of-range code points.
func Script(r rune) (string, bool) {
	if r < 0 || r > 0x10FFFF {
		return "", false
	}
	i := searchRanges(r)
	if i < 0 {
		return "Zzzz", true
	}
	return scripts[i].script, true
}

func searchRanges(r rune) int {
	lo, hi := 0, len(scripts)-1
	for lo <= hi {
		mid := (lo + hi) / 2
		e := scripts[mid]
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

// Name returns the long Script alias for an abbreviated code
// (e.g. "Latn" → "Latin"). ok is false for unknown codes.
func Name(short string) (string, bool) {
	n, ok := longNames[short]
	return n, ok
}

// Label formats an abbreviated Script code for human display:
// "Latin (Latn)". Unknown codes are returned unchanged.
func Label(short string) string {
	if n, ok := Name(short); ok {
		return n + " (" + short + ")"
	}
	return short
}

// Hist accumulates Script counts for observed code points.
type Hist struct {
	counts map[string]int
}

// Observe records the Script of r.
func (h *Hist) Observe(r rune) {
	sc, ok := Script(r)
	if !ok {
		return
	}
	if h.counts == nil {
		h.counts = make(map[string]int)
	}
	h.counts[sc]++
}

// Map returns a copy of the script→count map, or nil if empty.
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
	Script string
	Count  int
}

// Entries returns histogram rows sorted by count descending, then by
// script name ascending.
func (h *Hist) Entries() []Entry {
	return SortedEntries(h.counts)
}

// SortedEntries returns map rows sorted by count descending (magnitude),
// then by script name ascending.
func SortedEntries(counts map[string]int) []Entry {
	if len(counts) == 0 {
		return nil
	}
	out := make([]Entry, 0, len(counts))
	for sc, n := range counts {
		out = append(out, Entry{Script: sc, Count: n})
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Count != out[j].Count {
			return out[i].Count > out[j].Count
		}
		return out[i].Script < out[j].Script
	})
	return out
}
