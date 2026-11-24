/***********************************************************************
 internal/bidi - Unicode Bidi_Class lookup and histogram.

 SPDX-License-Identifier: MIT
 SPDX-FileCopyrightText: © 2026 Warren Young <https://tangentsoft.com/ucstat>
***********************************************************************/

package bidi

import "sort"

// Class returns the Bidi_Class short code for r (e.g. "L", "R").
// Unlisted code points default to Left_To_Right (L). ok is false only
// for out-of-range code points.
func Class(r rune) (string, bool) {
	if r < 0 || r > 0x10FFFF {
		return "", false
	}
	i := searchRanges(r)
	if i < 0 {
		return "L", true
	}
	return classes[i].code, true
}

func searchRanges(r rune) int {
	lo, hi := 0, len(classes)-1
	for lo <= hi {
		mid := (lo + hi) / 2
		e := classes[mid]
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

// Hist accumulates Bidi_Class counts for observed code points.
type Hist struct {
	counts map[string]int
}

// Observe records the Bidi_Class of r.
func (h *Hist) Observe(r rune) {
	code, ok := Class(r)
	if !ok {
		return
	}
	if h.counts == nil {
		h.counts = make(map[string]int)
	}
	h.counts[code]++
}

// Map returns a copy of the class→count map, or nil if empty.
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
	Class string
	Count int
}

// Entries returns histogram rows sorted by count descending, then by
// class code ascending.
func (h *Hist) Entries() []Entry {
	return SortedEntries(h.counts)
}

// SortedEntries returns map rows sorted by count descending (magnitude),
// then by class code ascending.
func SortedEntries(counts map[string]int) []Entry {
	if len(counts) == 0 {
		return nil
	}
	out := make([]Entry, 0, len(counts))
	for code, n := range counts {
		out = append(out, Entry{Class: code, Count: n})
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Count != out[j].Count {
			return out[i].Count > out[j].Count
		}
		return out[i].Class < out[j].Class
	})
	return out
}