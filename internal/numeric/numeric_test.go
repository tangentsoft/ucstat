/***********************************************************************
 SPDX-License-Identifier: MIT
 SPDX-FileCopyrightText: © 2026 Warren Young <https://tangentsoft.com/ucstat>
***********************************************************************/

package numeric

import "testing"

func TestTypeKnown(t *testing.T) {
	cases := []struct {
		r    rune
		want string
	}{
		{'A', "None"},
		{'5', "Decimal"},
	}
	for _, tc := range cases {
		got, ok := Type(tc.r)
		if !ok || got != tc.want {
			t.Errorf("Type(%U)=(%q,%v) want %q", tc.r, got, ok, tc.want)
		}
	}
}