/***********************************************************************
 internal/norm - Unicode normalization Quick_Check lookup and aggregate.

 SPDX-License-Identifier: MIT
 SPDX-FileCopyrightText: © 2026 Warren Young <https://tangentsoft.com/ucstat>
***********************************************************************/

package norm

import "strings"

// QC is a Quick_Check value: "Y", "N", or "M".
type QC string

const (
	Yes   QC = "Y"
	No    QC = "N"
	Maybe QC = "M"
)

// Form names the four Unicode normalization forms.
type Form int

const (
	NFC Form = iota
	NFD
	NFKC
	NFKD
)

// QuickCheck returns the Quick_Check property for form and r.
// Code points absent from the derived tables default to Y (Yes).
// ok is false only for out-of-range code points.
func QuickCheck(form Form, r rune) (QC, bool) {
	if r < 0 || r > 0x10FFFF {
		return "", false
	}
	var table []qcEntry
	switch form {
	case NFC:
		table = nfcQC
	case NFD:
		table = nfdQC
	case NFKC:
		table = nfkcQC
	case NFKD:
		table = nfkdQC
	default:
		return "", false
	}
	if i := searchRanges(table, r); i >= 0 {
		return QC(table[i].val), true
	}
	return Yes, true
}

// Checks holds all four Quick_Check values for one code point.
type Checks struct {
	NFC, NFD, NFKC, NFKD QC
}

// All returns Quick_Check values for every normalization form.
// ok is false only for out-of-range code points.
func All(r rune) (Checks, bool) {
	nfc, ok := QuickCheck(NFC, r)
	if !ok {
		return Checks{}, false
	}
	nfd, _ := QuickCheck(NFD, r)
	nfkc, _ := QuickCheck(NFKC, r)
	nfkd, _ := QuickCheck(NFKD, r)
	return Checks{NFC: nfc, NFD: nfd, NFKC: nfkc, NFKD: nfkd}, true
}

func searchRanges(table []qcEntry, r rune) int {
	lo, hi := 0, len(table)-1
	for lo <= hi {
		mid := (lo + hi) / 2
		e := table[mid]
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

// Verdict is the aggregate already-normalized assessment for one form.
// Values are "yes", "no", or "maybe".
type Verdict string

const (
	VerdictYes   Verdict = "yes"
	VerdictNo    Verdict = "no"
	VerdictMaybe Verdict = "maybe"
)

// Summary tracks Quick_Check observations across an input body.
type Summary struct {
	observed bool
	nfcN, nfcM bool
	nfdN, nfdM bool
	nfkcN, nfkcM bool
	nfkdN, nfkdM bool
}

// Observe records Quick_Check values for r.
func (s *Summary) Observe(r rune) {
	c, ok := All(r)
	if !ok {
		return
	}
	s.observed = true
	note(&s.nfcN, &s.nfcM, c.NFC)
	note(&s.nfdN, &s.nfdM, c.NFD)
	note(&s.nfkcN, &s.nfkcM, c.NFKC)
	note(&s.nfkdN, &s.nfkdM, c.NFKD)
}

func note(hasN, hasM *bool, v QC) {
	switch v {
	case No:
		*hasN = true
	case Maybe:
		*hasM = true
	}
}

func verdict(hasN, hasM bool) Verdict {
	if hasN {
		return VerdictNo
	}
	if hasM {
		return VerdictMaybe
	}
	return VerdictYes
}

// Map returns form→verdict for observed input, or nil if nothing was observed.
func (s *Summary) Map() map[string]string {
	if !s.observed {
		return nil
	}
	return map[string]string{
		"nfc":  string(verdict(s.nfcN, s.nfcM)),
		"nfd":  string(verdict(s.nfdN, s.nfdM)),
		"nfkc": string(verdict(s.nfkcN, s.nfkcM)),
		"nfkd": string(verdict(s.nfkdN, s.nfkdM)),
	}
}

// Label returns a single aggregate normalization description:
//   - "all" when the text is already NFC, NFD, NFKC, and NFKD
//   - a comma-separated list of forms that are already satisfied (e.g. "NFC, NFD")
//   - "maybe" when no form is certain but at least one Quick_Check is Maybe
//   - "no" when every form fails Quick_Check
// Empty string if nothing was observed.
//
// Many strings (ASCII, most punctuation) are unchanged by both NFC and NFD,
// so both can appear together; that means the forms coincide for this text,
// not that two different encodings are present.
func (s *Summary) Label() string {
	if !s.observed {
		return ""
	}
	type formVer struct {
		name string
		v    Verdict
	}
	forms := []formVer{
		{"NFC", verdict(s.nfcN, s.nfcM)},
		{"NFD", verdict(s.nfdN, s.nfdM)},
		{"NFKC", verdict(s.nfkcN, s.nfkcM)},
		{"NFKD", verdict(s.nfkdN, s.nfkdM)},
	}
	yes := make([]string, 0, 4)
	anyMaybe := false
	for _, f := range forms {
		switch f.v {
		case VerdictYes:
			yes = append(yes, f.name)
		case VerdictMaybe:
			anyMaybe = true
		}
	}
	switch {
	case len(yes) == 4:
		return "all"
	case len(yes) > 0:
		return strings.Join(yes, ", ")
	case anyMaybe:
		return "maybe"
	default:
		return "no"
	}
}
