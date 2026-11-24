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
		{'é', "A"},
	}
	for _, tc := range cases {
		got, ok := Width(tc.r)
		if !ok || got != tc.want {
			t.Errorf("Width(%U)=(%q,%v) want %q", tc.r, got, ok, tc.want)
		}
	}
}

func TestHistEntriesSorted(t *testing.T) {
	var h Hist
	for _, r := range []rune{'A', 'A', 0x4E00, 'é'} {
		h.Observe(r)
	}
	got := h.Entries()
	want := []Entry{
		{Width: "Na", Count: 2},
		{Width: "A", Count: 1},
		{Width: "W", Count: 1},
	}
	if len(got) != len(want) {
		t.Fatalf("Entries() len=%d want %d: %+v", len(got), len(want), got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("Entries()[%d]=%+v want %+v", i, got[i], want[i])
		}
	}
}