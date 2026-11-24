/***********************************************************************
 internal/name - Unicode Name property lookup.

 SPDX-License-Identifier: MIT
 SPDX-FileCopyrightText: © 2026 Warren Young <https://tangentsoft.com/ucstat>
***********************************************************************/

package name

import (
	"fmt"
	"strings"
)

// Name returns the Unicode Name property for r. ASCII control codes
// U+0000–U+001F (ISO/IEC 2022 “C0” primary controls) and U+007F DELETE
// have no Name in DerivedName.txt; for those, the primary formal
// control alias from NameAliases.txt is returned instead. ok is false
// for other unlabeled points (private-use, surrogates, unassigned, …).
//
// Pattern entries from DerivedName.txt (names containing '*') are
// expanded by substituting the code point in 4- to 6-digit hex.
func Name(r rune) (string, bool) {
	if r < 0 || r > 0x10FFFF {
		return "", false
	}
	i := searchRanges(r)
	if i < 0 {
		return controlAlias(r)
	}
	n := names[i].name
	if strings.Contains(n, "*") {
		return strings.ReplaceAll(n, "*", fmt.Sprintf("%04X", r)), true
	}
	return n, true
}

func searchRanges(r rune) int {
	lo, hi := 0, len(names)-1
	for lo <= hi {
		mid := (lo + hi) / 2
		e := names[mid]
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
