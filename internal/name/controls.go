/***********************************************************************
 Formal Name_Alias labels for control codes and name corrections.

 SPDX-License-Identifier: MIT
 SPDX-FileCopyrightText: © 2026 Warren Young <https://tangentsoft.com/ucstat>
***********************************************************************/

package name

// controlAlias returns the primary NameAliases label for code points that
// have no Name property in DerivedName.txt: U+0000–U+001F (ISO/IEC 2022
// “C0” / primary control set), U+007F DELETE, and U+0080–U+009F (the
// secondary “C1” set). Prefer type "control"; for the three C1 figments
// (U+0080, U+0081, U+0099) use the figment alias. ok is false for other
// unlabeled points.
//
// “C0”/“C1” are ISO code-structure jargon (C = control set, 0/1 =
// primary/secondary), not general English acronyms.
func controlAlias(r rune) (string, bool) {
	if r >= 0 && r < rune(len(c0ControlNames)) {
		return c0ControlNames[r], true
	}
	if r == 0x7F {
		return "DELETE", true
	}
	if r >= 0x80 && r <= 0x9F {
		return c1ControlNames[r-0x80], true
	}
	return "", false
}

// nameCorrection returns the NameAliases type "correction" alias when
// Unicode records a formal replacement for a defective character name.
func nameCorrection(r rune) (string, bool) {
	n, ok := nameCorrections[r]
	return n, ok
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

// C1 control / figment aliases from NameAliases.txt for U+0080–U+009F
// (index 0 → U+0080). First "control" entry wins; figment where that is
// the only long-form alias (U+0080, U+0081, U+0099).
var c1ControlNames = [...]string{
	0x00: "PADDING CHARACTER",
	0x01: "HIGH OCTET PRESET",
	0x02: "BREAK PERMITTED HERE",
	0x03: "NO BREAK HERE",
	0x04: "INDEX",
	0x05: "NEXT LINE",
	0x06: "START OF SELECTED AREA",
	0x07: "END OF SELECTED AREA",
	0x08: "CHARACTER TABULATION SET",
	0x09: "CHARACTER TABULATION WITH JUSTIFICATION",
	0x0A: "LINE TABULATION SET",
	0x0B: "PARTIAL LINE FORWARD",
	0x0C: "PARTIAL LINE BACKWARD",
	0x0D: "REVERSE LINE FEED",
	0x0E: "SINGLE SHIFT TWO",
	0x0F: "SINGLE SHIFT THREE",
	0x10: "DEVICE CONTROL STRING",
	0x11: "PRIVATE USE ONE",
	0x12: "PRIVATE USE TWO",
	0x13: "SET TRANSMIT STATE",
	0x14: "CANCEL CHARACTER",
	0x15: "MESSAGE WAITING",
	0x16: "START OF GUARDED AREA",
	0x17: "END OF GUARDED AREA",
	0x18: "START OF STRING",
	0x19: "SINGLE GRAPHIC CHARACTER INTRODUCER",
	0x1A: "SINGLE CHARACTER INTRODUCER",
	0x1B: "CONTROL SEQUENCE INTRODUCER",
	0x1C: "STRING TERMINATOR",
	0x1D: "OPERATING SYSTEM COMMAND",
	0x1E: "PRIVACY MESSAGE",
	0x1F: "APPLICATION PROGRAM COMMAND",
}

// Formal NameAliases type "correction" replacements (Name property is
// stable and wrong; these aliases are preferred for display).
var nameCorrections = map[rune]string{
	0x01A2:  "LATIN CAPITAL LETTER GHA",
	0x01A3:  "LATIN SMALL LETTER GHA",
	0x0616:  "ARABIC SMALL HIGH LIGATURE ALEF WITH YEH BARREE",
	0x0709:  "SYRIAC SUBLINEAR COLON SKEWED LEFT",
	0x0CDE:  "KANNADA LETTER LLLA",
	0x0E9D:  "LAO LETTER FO FON",
	0x0E9F:  "LAO LETTER FO FAY",
	0x0EA3:  "LAO LETTER RO",
	0x0EA5:  "LAO LETTER LO",
	0x0FD0:  "TIBETAN MARK BKA- SHOG GI MGO RGYAN",
	0x11EC:  "HANGUL JONGSEONG YESIEUNG-KIYEOK",
	0x11ED:  "HANGUL JONGSEONG YESIEUNG-SSANGKIYEOK",
	0x11EE:  "HANGUL JONGSEONG SSANGYESIEUNG",
	0x11EF:  "HANGUL JONGSEONG YESIEUNG-KHIEUKH",
	0x1BBD:  "SUNDANESE LETTER ARCHAIC I",
	0x2118:  "WEIERSTRASS ELLIPTIC FUNCTION",
	0x2448:  "MICR ON US SYMBOL",
	0x2449:  "MICR DASH SYMBOL",
	0x2B7A:  "LEFTWARDS TRIANGLE-HEADED ARROW WITH DOUBLE VERTICAL STROKE",
	0x2B7C:  "RIGHTWARDS TRIANGLE-HEADED ARROW WITH DOUBLE VERTICAL STROKE",
	0xA015:  "YI SYLLABLE ITERATION MARK",
	0xAA6E:  "MYANMAR LETTER KHAMTI LLA",
	0xFE18:  "PRESENTATION FORM FOR VERTICAL RIGHT WHITE LENTICULAR BRACKET",
	0x122D4: "CUNEIFORM SIGN NU11 TENU",
	0x122D5: "CUNEIFORM SIGN NU11 OVER NU11 BUR OVER BUR",
	0x12327: "CUNEIFORM SIGN KALAM",
	0x1680B: "BAMUM LETTER PHASE-A MAEMGBIEE",
	0x16881: "BAMUM LETTER PHASE-B PUNGGAAM",
	0x1688E: "BAMUM LETTER PHASE-B NGGOM",
	0x168DC: "BAMUM LETTER PHASE-C SHETFON",
	0x1697D: "BAMUM LETTER PHASE-E NGGOP",
	0x16E56: "MEDEFAIDRIN CAPITAL LETTER H",
	0x16E57: "MEDEFAIDRIN CAPITAL LETTER NG",
	0x16E76: "MEDEFAIDRIN SMALL LETTER H",
	0x16E77: "MEDEFAIDRIN SMALL LETTER NG",
	0x1B001: "HENTAIGANA LETTER E-1",
	0x1D0C5: "BYZANTINE MUSICAL SYMBOL FTHORA SKLIRON CHROMA VASIS",
	0x1E899: "MENDE KIKAKUI SYLLABLE M172 MBO",
	0x1E89A: "MENDE KIKAKUI SYLLABLE M174 MBOO",
}
