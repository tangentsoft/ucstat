/***********************************************************************
 SPDX-License-Identifier: MIT
 SPDX-FileCopyrightText: © 2026 Warren Young <https://tangentsoft.com/ucstat>
***********************************************************************/

package bidi

import "testing"

func TestClassKnown(t *testing.T) {
	cases := []struct {
		r    rune
		want string
	}{
		{'A', "L"},
		{'א', "R"},
	}
	for _, tc := range cases {
		got, ok := Class(tc.r)
		if !ok || got != tc.want {
			t.Errorf("Class(%U)=(%q,%v) want %q", tc.r, got, ok, tc.want)
		}
	}
}