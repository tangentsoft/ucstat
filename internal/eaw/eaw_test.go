/***********************************************************************
 SPDX-License-Identifier: MIT
 SPDX-FileCopyrightText: © 2026 Warren Young <https://tangentsoft.com/ucstat>
***********************************************************************/

package eaw

import "testing"

func TestWidthKnown(t *testing.T) {
	cases := []struct {
		r    rune
		want string
	}{
		{'A', "Na"},
		{0x4E00, "W"},
	}
	for _, tc := range cases {
		got, ok := Width(tc.r)
		if !ok || got != tc.want {
			t.Errorf("Width(%U)=(%q,%v) want %q", tc.r, got, ok, tc.want)
		}
	}
}