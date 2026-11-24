/***********************************************************************
 SPDX-License-Identifier: MIT
 SPDX-FileCopyrightText: © 2026 Warren Young <https://tangentsoft.com/ucstat>
***********************************************************************/

package block

import "testing"

func TestBlockKnown(t *testing.T) {
	cases := []struct {
		r    rune
		want string
		ok   bool
	}{
		{'A', "ASCII", true},
		{'a', "ASCII", true},
		{'é', "Latin_1_Sup", true},
		{'€', "Currency_Symbols", true},
		{0x0378, "Greek", true}, // unassigned but still in Greek and Coptic
		{0x0870, "Arabic_Ext_B", true},
		{-1, "", false},
		{0x110000, "", false},
	}
	for _, tc := range cases {
		got, ok := Block(tc.r)
		if ok != tc.ok || got != tc.want {
			t.Errorf("Block(%U)=(%q,%v) want (%q,%v)", tc.r, got, ok, tc.want, tc.ok)
		}
	}
}

func TestBlockNoBlockGaps(t *testing.T) {
	// Between Tags (E0000..E007F) and Variation Selectors Supplement
	// (E0100..E01EF) lies a No_Block gap.
	got, ok := Block(0xE0080)
	if !ok || got != "NB" {
		t.Fatalf("Block(U+E0080)=(%q,%v) want (NB,true)", got, ok)
	}
}

func TestNameAndLabel(t *testing.T) {
	n, ok := Name("ASCII")
	if !ok || n != "Basic_Latin" {
		t.Fatalf("Name(ASCII)=(%q,%v)", n, ok)
	}
	n, ok = Name("Latin_1_Sup")
	if !ok || n != "Latin_1_Supplement" {
		t.Fatalf("Name(Latin_1_Sup)=(%q,%v)", n, ok)
	}
	n, ok = Name("NB")
	if !ok || n != "No_Block" {
		t.Fatalf("Name(NB)=(%q,%v)", n, ok)
	}
	if _, ok := Name("XXXX"); ok {
		t.Fatal("Name(XXXX) unexpectedly ok")
	}
	if got := Label("ASCII"); got != "Basic_Latin (ASCII)" {
		t.Fatalf("Label(ASCII)=%q", got)
	}
	if got := Label("XXXX"); got != "XXXX" {
		t.Fatalf("Label(XXXX)=%q", got)
	}
}

func TestAllTableBlocksHaveLongNames(t *testing.T) {
	seen := make(map[string]bool)
	for _, e := range blocks {
		seen[e.block] = true
	}
	seen["NB"] = true // default for unlisted code points
	for blk := range seen {
		if _, ok := Name(blk); !ok {
			t.Errorf("abbreviated block %q from tables has no long name", blk)
		}
	}
}

func TestHistEntriesSorted(t *testing.T) {
	var h Hist
	for _, r := range []rune{'A', 'B', 'a', '€', 'A'} {
		h.Observe(r)
	}
	got := h.Entries()
	// A, B, a, €, A → ASCII:4, Currency_Symbols:1
	want := []Entry{
		{Block: "ASCII", Count: 4},
		{Block: "Currency_Symbols", Count: 1},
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
