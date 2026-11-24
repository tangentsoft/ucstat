/***********************************************************************
 SPDX-License-Identifier: MIT
 SPDX-FileCopyrightText: © 2026 Warren Young <https://tangentsoft.com/ucstat>
***********************************************************************/

package name

import "testing"

func TestNameKnown(t *testing.T) {
	cases := []struct {
		r    rune
		want string
		ok   bool
	}{
		{'A', "LATIN CAPITAL LETTER A", true},
		{'é', "LATIN SMALL LETTER E WITH ACUTE", true},
		{'€', "EURO SIGN", true},
		{0x4E12, "CJK UNIFIED IDEOGRAPH-4E12", true},
		{0x2F89F, "CJK COMPATIBILITY IDEOGRAPH-2F89F", true},
		{0xAC00, "HANGUL SYLLABLE GA", true},
		{0x0009, "CHARACTER TABULATION", true},
		{0x000A, "LINE FEED", true},
		{0x0007, "ALERT", true},
		{0x007F, "DELETE", true},
		{0x0080, "PADDING CHARACTER", true}, // C1 figment
		{0x0085, "NEXT LINE", true},         // C1 control
		{0x009B, "CONTROL SEQUENCE INTRODUCER", true},
		{0x01A2, "LATIN CAPITAL LETTER GHA", true}, // Name_Alias correction
		{0x0378, "", false},                        // unassigned in BMP
	}
	for _, tc := range cases {
		got, ok := Name(tc.r)
		if ok != tc.ok || got != tc.want {
			t.Errorf("Name(%U)=(%q,%v) want (%q,%v)", tc.r, got, ok, tc.want, tc.ok)
		}
	}
}
