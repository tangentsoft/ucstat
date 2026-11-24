/***********************************************************************
 internal/age - Unicode Age property lookup and MaxAge accumulator.

 SPDX-License-Identifier: MIT
 SPDX-FileCopyrightText: © 2026 Warren Young <https://tangentsoft.com/ucstat>
***********************************************************************/

package age

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
)

// Age returns the Unicode Age (e.g. "1.1", "6.0") for an assigned code
// point. ok is false for unassigned (Age NA) code points.
func Age(r rune) (ver string, ok bool) {
	if r < 0 || r > 0x10FFFF {
		return "", false
	}
	i := searchRanges(r)
	if i < 0 {
		return "", false
	}
	return ages[i].ver, true
}

func searchRanges(r rune) int {
	lo, hi := 0, len(ages)-1
	for lo <= hi {
		mid := (lo + hi) / 2
		e := ages[mid]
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

// Max tracks the maximum Age among observed assigned code points.
// ASCII-only input (no assigned code point > 0x7F) reports "ASCII"
// instead of Unicode Age "1.1".
type Max struct {
	ver        string
	maj, min   int
	unassigned int
	assigned   int
	nonASCII   bool
}

// Observe records r. Unassigned code points increment Unassigned().
func (m *Max) Observe(r rune) {
	ver, ok := Age(r)
	if !ok {
		m.unassigned++
		return
	}
	m.assigned++
	if r <= 0x7F {
		return
	}
	m.nonASCII = true
	maj, min, err := parseAge(ver)
	if err != nil {
		return
	}
	if m.ver == "" || maj > m.maj || (maj == m.maj && min > m.min) {
		m.ver = ver
		m.maj = maj
		m.min = min
	}
}

// Version returns the maximum Age string, "ASCII" when all assigned
// code points are ≤ 0x7F, or "" if none were observed.
func (m *Max) Version() string {
	if m.assigned == 0 {
		return ""
	}
	if !m.nonASCII {
		return "ASCII"
	}
	return m.ver
}

// Unassigned returns the number of unassigned code points observed.
func (m *Max) Unassigned() int { return m.unassigned }

// Assigned returns the number of assigned code points observed.
func (m *Max) Assigned() int { return m.assigned }

// Hist accumulates Age labels for observed assigned code points.
// Code points ≤ 0x7F count as "ASCII"; unassigned code points are skipped.
type Hist struct {
	counts map[string]int
}

// Observe records the Age of r when assigned.
func (h *Hist) Observe(r rune) {
	ver, ok := Age(r)
	if !ok {
		return
	}
	label := ver
	if r <= 0x7F {
		label = "ASCII"
	}
	if h.counts == nil {
		h.counts = make(map[string]int)
	}
	h.counts[label]++
}

// Map returns a copy of the age→count map, or nil if empty.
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
	Age   string
	Count int
}

// Entries returns histogram rows sorted by count descending, then by
// age label ascending.
func (h *Hist) Entries() []Entry {
	return SortedEntries(h.counts)
}

// SortedEntries returns map rows sorted by count descending (magnitude),
// then by age label ascending.
func SortedEntries(counts map[string]int) []Entry {
	if len(counts) == 0 {
		return nil
	}
	out := make([]Entry, 0, len(counts))
	for age, n := range counts {
		out = append(out, Entry{Age: age, Count: n})
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Count != out[j].Count {
			return out[i].Count > out[j].Count
		}
		return out[i].Age < out[j].Age
	})
	return out
}

func parseAge(ver string) (maj, min int, err error) {
	parts := strings.Split(ver, ".")
	if len(parts) != 2 {
		return 0, 0, fmt.Errorf("bad age %q", ver)
	}
	maj, err = strconv.Atoi(parts[0])
	if err != nil {
		return 0, 0, err
	}
	min, err = strconv.Atoi(parts[1])
	if err != nil {
		return 0, 0, err
	}
	return maj, min, nil
}
