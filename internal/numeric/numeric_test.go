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

func TestHistEntriesSorted(t *testing.T) {
	var h Hist
	for _, r := range []rune{'A', '5', '5', 'B'} {
		h.Observe(r)
	}
	got := h.Entries()
	// Equal counts: sorted by type name ascending → Decimal before None.
	want := []Entry{
		{Type: "Decimal", Count: 2},
		{Type: "None", Count: 2},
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