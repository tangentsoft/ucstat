/***********************************************************************
 Formal control aliases for ASCII control codes (no Unicode Name).

 SPDX-License-Identifier: MIT
 SPDX-FileCopyrightText: © 2026 Warren Young <https://tangentsoft.com/ucstat>
***********************************************************************/

package name

// controlAlias returns the primary NameAliases type "control" label for
// the ASCII control codes that have no Name property in DerivedName.txt:
// U+0000–U+001F (ISO/IEC 2022 “C0” / primary control set) and U+007F
// DELETE. The aliases are the formal Unicode stand-ins for those points.
//
// “C0” is ISO code-structure jargon (C = control set, 0 = primary), not
// a general English acronym; the secondary “C1” set (U+0080–U+009F) is
// not covered here.
func controlAlias(r rune) (string, bool) {
	if r >= 0 && r < rune(len(c0ControlNames)) {
		return c0ControlNames[r], true
	}
	if r == 0x7F {
		return "DELETE", true
	}
	return "", false
}

// Primary control aliases from UCD NameAliases.txt (first "control"
// entry per code point) for U+0000–U+001F. U+0007 is ALERT, not BELL,
// to avoid colliding with U+1F514 BELL.
var c0ControlNames = [...]string{
	0x00: "NULL",
	0x01: "START OF HEADING",
	0x02: "START OF TEXT",
	0x03: "END OF TEXT",
	0x04: "END OF TRANSMISSION",
	0x05: "ENQUIRY",
	0x06: "ACKNOWLEDGE",
	0x07: "ALERT",
	0x08: "BACKSPACE",
	0x09: "CHARACTER TABULATION",
	0x0A: "LINE FEED",
	0x0B: "LINE TABULATION",
	0x0C: "FORM FEED",
	0x0D: "CARRIAGE RETURN",
	0x0E: "SHIFT OUT",
	0x0F: "SHIFT IN",
	0x10: "DATA LINK ESCAPE",
	0x11: "DEVICE CONTROL ONE",
	0x12: "DEVICE CONTROL TWO",
	0x13: "DEVICE CONTROL THREE",
	0x14: "DEVICE CONTROL FOUR",
	0x15: "NEGATIVE ACKNOWLEDGE",
	0x16: "SYNCHRONOUS IDLE",
	0x17: "END OF TRANSMISSION BLOCK",
	0x18: "CANCEL",
	0x19: "END OF MEDIUM",
	0x1A: "SUBSTITUTE",
	0x1B: "ESCAPE",
	0x1C: "INFORMATION SEPARATOR FOUR",
	0x1D: "INFORMATION SEPARATOR THREE",
	0x1E: "INFORMATION SEPARATOR TWO",
	0x1F: "INFORMATION SEPARATOR ONE",
}
