/***********************************************************************
 internal/eaw - Unicode East_Asian_Width lookup and histogram.

 SPDX-License-Identifier: MIT
 SPDX-FileCopyrightText: © 2026 Warren Young <https://tangentsoft.com/ucstat>
***********************************************************************/

package eaw

import "sort"

// Width returns the East_Asian_Width short code for r (e.g. "N", "W").
// Unlisted code points default to Neutral (N). ok is false only for
// out-of-range code points.
func Width(r rune) (string, bool) {
	if r < 0 || r > 0x10FFFF {
		return "", false
	}
	i := searchRanges(r)
	if i < 0 {
		return "N", true
	}
	return widths[i].code, true
}

func searchRanges(r rune) int {
	lo, hi := 0, len(widths)-1
	for lo <= hi {
		mid := (lo + hi) / 2
		e := widths[mid]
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

// Hist accumulates East_Asian_Width counts for observed code points.
type Hist struct {
	counts map[string]int
}

// Observe records the East_Asian_Width of r.
func (h *Hist) Observe(r rune) {
	code, ok := Width(r)
	if !ok {
		return
	}
	if h.counts == nil {
		h.counts = make(map[string]int)
	}
	h.counts[code]++
}

// Map returns a copy of the width→count map, or nil if empty.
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
	Width string
	Count int
}

// Entries returns histogram rows sorted by count descending, then by
// width code ascending.
func (h *Hist) Entries() []Entry {
	return SortedEntries(h.counts)
}

// SortedEntries returns map rows sorted by count descending (magnitude),
// then by width code ascending.
func SortedEntries(counts map[string]int) []Entry {
	if len(counts) == 0 {
		return nil
	}
	out := make([]Entry, 0, len(counts))
	for code, n := range counts {
		out = append(out, Entry{Width: code, Count: n})
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Count != out[j].Count {
			return out[i].Count > out[j].Count
		}
		return out[i].Width < out[j].Width
	})
	return out
}