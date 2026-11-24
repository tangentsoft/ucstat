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
		{'€', "ET"},
	}
	for _, tc := range cases {
		got, ok := Class(tc.r)
		if !ok || got != tc.want {
			t.Errorf("Class(%U)=(%q,%v) want %q", tc.r, got, ok, tc.want)
		}
	}
}

func TestHistEntriesSorted(t *testing.T) {
	var h Hist
	for _, r := range []rune{'A', 'A', 'א', '€'} {
		h.Observe(r)
	}
	got := h.Entries()
	want := []Entry{
		{Class: "L", Count: 2},
		{Class: "ET", Count: 1},
		{Class: "R", Count: 1},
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