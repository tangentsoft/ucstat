/***********************************************************************
 internal/emoji - UTS #51 emoji-data binary properties.

 SPDX-License-Identifier: MIT
 SPDX-FileCopyrightText: © 2026 Warren Young <https://tangentsoft.com/ucstat>
***********************************************************************/

package emoji

import "sort"

// Local labels for the Emoji / Emoji_Component relationship.
const (
	Standalone = "Standalone" // presentation emoji, not a component
	Composed   = "Composed"   // non-ASCII emoji that is also a component
	Components = "Components" // component-only (ZWJ, VS16, tags, …)
)

// UCD props still useful beside the local Standalone/Composed/Components
// trichotomy. Emoji / Emoji_Component are replaced by Class; Presentation
// and Extended_Pictographic are omitted so they do not re-count the same
// characters under extra histogram rows.
var reportExtraProps = []string{
	"Emoji_Modifier",
	"Emoji_Modifier_Base",
	"Regional_Indicator",
}

// Has reports whether r has the named emoji property (e.g. "Emoji").
func Has(r rune, prop string) bool {
	ranges, ok := propTable[prop]
	if !ok {
		return false
	}
	return inRanges(r, ranges)
}

// Props returns the true emoji properties for r, sorted by name.
func Props(r rune) []string {
	if r < 0 || r > 0x10FFFF {
		return nil
	}
	out := make([]string, 0, 2)
	for _, p := range allProps {
		if Has(r, p) {
			out = append(out, p)
		}
	}
	sort.Strings(out)
	return out
}

// keycapBase reports ASCII #, *, and digits — UCD Emoji∧Component only
// so they can form keycap sequences, not because they are emoji alone.
func keycapBase(r rune) bool {
	return r == '#' || r == '*' || (r >= '0' && r <= '9')
}

// Class returns Standalone, Composed, or Components for r, or "" when
// the character should not appear under the local emoji trichotomy.
//
// ASCII keycap bases and text-default symbols that carry Emoji without
// Emoji_Presentation (©, ❤, …) are omitted so ordinary prose does not
// flood the emoji report.
func Class(r rune) string {
	isEmoji := Has(r, "Emoji")
	isComponent := Has(r, "Emoji_Component")
	switch {
	case isEmoji && isComponent:
		if keycapBase(r) {
			return ""
		}
		return Composed
	case isEmoji:
		if !Has(r, "Emoji_Presentation") {
			return ""
		}
		return Standalone
	case isComponent:
		return Components
	default:
		return ""
	}
}

// ReportProps returns display properties for r: Class (when set) plus
// modifier / regional-indicator flags. Raw Emoji, Emoji_Component,
// Emoji_Presentation, and Extended_Pictographic are not included.
func ReportProps(r rune) []string {
	class := Class(r)
	out := make([]string, 0, 1+len(reportExtraProps))
	if class != "" {
		out = append(out, class)
	}
	for _, p := range reportExtraProps {
		if Has(r, p) {
			out = append(out, p)
		}
	}
	if len(out) == 0 {
		return nil
	}
	sort.Strings(out)
	return out
}

// Label returns the property name for display (already a UCD long name
// or a local Standalone/Composed/Components label).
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

// Hist counts how many observed runes have each report property.
type Hist struct {
	counts map[string]int
}

// Observe records the report properties of r.
func (h *Hist) Observe(r rune) {
	for _, p := range ReportProps(r) {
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
