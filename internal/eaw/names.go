/***********************************************************************
 internal/eaw - Long East_Asian_Width aliases.

 SPDX-License-Identifier: MIT
 SPDX-FileCopyrightText: © 2026 Warren Young <https://tangentsoft.com/ucstat>
***********************************************************************/

package eaw

var longNames = map[string]string{
	"N":  "Neutral",
	"A":  "Ambiguous",
	"H":  "Halfwidth",
	"W":  "Wide",
	"F":  "Fullwidth",
	"Na": "Narrow",
}

// Name returns the long East_Asian_Width alias for a short code
// (e.g. "N" → "Neutral"). ok is false for unknown codes.
func Name(short string) (string, bool) {
	n, ok := longNames[short]
	return n, ok
}

// Label formats a short East_Asian_Width code for human display:
// "Neutral (N)". Unknown codes are returned unchanged.
func Label(short string) string {
	if n, ok := Name(short); ok {
		return n + " (" + short + ")"
	}
	return short
}