/***********************************************************************
 internal/bidi - Long Bidi_Class aliases (PropertyValueAliases bc).

 SPDX-License-Identifier: MIT
 SPDX-FileCopyrightText: © 2026 Warren Young <https://tangentsoft.com/ucstat>
***********************************************************************/

package bidi

var longNames = map[string]string{
	"AL":  "Arabic_Letter",
	"AN":  "Arabic_Number",
	"B":   "Paragraph_Separator",
	"BN":  "Boundary_Neutral",
	"CS":  "Common_Separator",
	"EN":  "European_Number",
	"ES":  "European_Separator",
	"ET":  "European_Terminator",
	"FSI": "First_Strong_Isolate",
	"L":   "Left_To_Right",
	"LRE": "Left_To_Right_Embedding",
	"LRI": "Left_To_Right_Isolate",
	"LRO": "Left_To_Right_Override",
	"NSM": "Nonspacing_Mark",
	"ON":  "Other_Neutral",
	"PDF": "Pop_Directional_Format",
	"PDI": "Pop_Directional_Isolate",
	"R":   "Right_To_Left",
	"RLE": "Right_To_Left_Embedding",
	"RLI": "Right_To_Left_Isolate",
	"RLO": "Right_To_Left_Override",
	"S":   "Segment_Separator",
	"WS":  "White_Space",
}

// Name returns the long Bidi_Class alias for a short code (e.g. "L" →
// "Left_To_Right"). ok is false for unknown codes.
func Name(short string) (string, bool) {
	n, ok := longNames[short]
	return n, ok
}

// Label formats a short Bidi_Class code for human display:
// "Left_To_Right (L)". Unknown codes are returned unchanged.
func Label(short string) string {
	if n, ok := Name(short); ok {
		return n + " (" + short + ")"
	}
	return short
}