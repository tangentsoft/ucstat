/***********************************************************************
 internal/block - Unicode Block lookup and histogram.

 SPDX-License-Identifier: MIT
 SPDX-FileCopyrightText: © 2026 Warren Young <https://tangentsoft.com/ucstat>
***********************************************************************/

package block

import "sort"

// Block returns the abbreviated Block property value for r (e.g.
// "ASCII", "Latin_1_Sup", "NB"). Code points not listed in Blocks.txt
// are No_Block (NB), matching the UCD @missing default. ok is false
// only for out-of-range code points.
func Block(r rune) (string, bool) {
	if r < 0 || r > 0x10FFFF {
		return "", false
	}
	i := searchRanges(r)
	if i < 0 {
		return "NB", true
	}
	return blocks[i].block, true
}

func searchRanges(r rune) int {
	lo, hi := 0, len(blocks)-1
	for lo <= hi {
		mid := (lo + hi) / 2
		e := blocks[mid]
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

// Name returns the long Block alias for an abbreviated code
// (e.g. "ASCII" → "Basic_Latin"). ok is false for unknown codes.
func Name(short string) (string, bool) {
	n, ok := longNames[short]
	return n, ok
}

// Label formats an abbreviated Block code for human display:
// "Basic_Latin (ASCII)". Unknown codes are returned unchanged.
func Label(short string) string {
	if n, ok := Name(short); ok {
		return n + " (" + short + ")"
	}
	return short
}

// Hist accumulates Block counts for observed code points.
type Hist struct {
	counts map[string]int
}

// Observe records the Block of r.
func (h *Hist) Observe(r rune) {
	blk, ok := Block(r)
	if !ok {
		return
	}
	if h.counts == nil {
		h.counts = make(map[string]int)
	}
	h.counts[blk]++
}

// Map returns a copy of the block→count map, or nil if empty.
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
	Block string
	Count int
}

// Entries returns histogram rows sorted by count descending, then by
// block name ascending.
func (h *Hist) Entries() []Entry {
	return SortedEntries(h.counts)
}

// SortedEntries returns map rows sorted by count descending (magnitude),
// then by block name ascending.
func SortedEntries(counts map[string]int) []Entry {
	if len(counts) == 0 {
		return nil
	}
	out := make([]Entry, 0, len(counts))
	for blk, n := range counts {
		out = append(out, Entry{Block: blk, Count: n})
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Count != out[j].Count {
			return out[i].Count > out[j].Count
		}
		return out[i].Block < out[j].Block
	})
	return out
}
