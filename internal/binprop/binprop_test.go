/***********************************************************************
 SPDX-License-Identifier: MIT
 SPDX-FileCopyrightText: © 2026 Warren Young <https://tangentsoft.com/ucstat>
***********************************************************************/

package binprop

import "testing"

func TestPropsLatinLetter(t *testing.T) {
	props := Props('A')
	if !Has('A', "Alphabetic") {
		t.Fatal("A should be Alphabetic")
	}
	if len(props) == 0 {
		t.Fatal("expected props for A")
	}
}

func TestHistEntriesSorted(t *testing.T) {
	var h Hist
	for _, r := range []rune{'A', 'A', 'a'} {
		h.Observe(r)
	}
	got := h.Entries()
	if len(got) == 0 {
		t.Fatal("expected histogram entries")
	}
	// Alphabetic/Cased/Grapheme_Base/ID_*/XID_* appear on all three;
	// Uppercase on A×2; Lowercase on a×1.
	m := h.Map()
	if m["Alphabetic"] != 3 || m["Cased"] != 3 {
		t.Fatalf("Map Alphabetic/Cased=%v", m)
	}
	if m["Uppercase"] != 2 || m["Lowercase"] != 1 {
		t.Fatalf("Map case props=%v", m)
	}
	if got[0].Count < got[len(got)-1].Count {
		t.Fatalf("Entries not sorted by count desc: %+v", got)
	}
	// Tie-break: equal counts sorted by property name ascending.
	for i := 1; i < len(got); i++ {
		if got[i-1].Count == got[i].Count && got[i-1].Prop > got[i].Prop {
			t.Fatalf("tie order broken at %d: %+v then %+v", i-1, got[i-1], got[i])
		}
	}
}