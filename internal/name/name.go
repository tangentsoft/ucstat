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

// Name returns the Unicode Name property for r. Control codes with no
// Name in DerivedName.txt (C0 U+0000–U+001F, DELETE, and C1
// U+0080–U+009F) use the primary formal alias from NameAliases.txt.
// When NameAliases records a type "correction", that alias is preferred
// over the stable-but-defective Name. ok is false for other unlabeled
// points (private-use, surrogates, unassigned, …).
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
	if corr, ok := nameCorrection(r); ok {
		return corr, true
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
