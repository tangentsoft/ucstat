/***********************************************************************
 SPDX-License-Identifier: MIT
 SPDX-FileCopyrightText: © 2026 Warren Young <https://tangentsoft.com/ucstat>
***********************************************************************/

package category

import "testing"

func TestCategoryKnown(t *testing.T) {
	cases := []struct {
		r    rune
		want string
		ok   bool
	}{
		{'A', "Lu", true},
		{'a', "Ll", true},
		{'é', "Ll", true},
		{'€', "Sc", true},
		{0x0009, "Cc", true},
		{0x0020, "Zs", true},
		{0x0378, "Cn", true}, // unassigned in BMP
		{-1, "", false},
		{0x110000, "", false},
	}
	for _, tc := range cases {
		got, ok := Category(tc.r)
		if ok != tc.ok || got != tc.want {
			t.Errorf("Category(%U)=(%q,%v) want (%q,%v)", tc.r, got, ok, tc.want, tc.ok)
		}
	}
}

func TestNameAndLabel(t *testing.T) {
	n, ok := Name("Ll")
	if !ok || n != "Lowercase_Letter" {
		t.Fatalf("Name(Ll)=(%q,%v)", n, ok)
	}
	n, ok = Name("Ps")
	if !ok || n != "Open_Punctuation" {
		t.Fatalf("Name(Ps)=(%q,%v)", n, ok)
	}
	if _, ok := Name("XX"); ok {
		t.Fatal("Name(XX) unexpectedly ok")
	}
	if got := Label("Ll"); got != "Lowercase_Letter (Ll)" {
		t.Fatalf("Label(Ll)=%q", got)
	}
	if got := Label("XX"); got != "XX" {
		t.Fatalf("Label(XX)=%q", got)
	}
}

func TestAllTableCategoriesHaveLongNames(t *testing.T) {
	seen := make(map[string]bool)
	for _, e := range cats {
		seen[e.cat] = true
	}
	for cat := range seen {
		if _, ok := Name(cat); !ok {
			t.Errorf("short category %q from tables has no long name", cat)
		}
	}
	if len(longNames) != len(seen) {
		t.Errorf("longNames has %d entries but tables use %d distinct short codes", len(longNames), len(seen))
	}
}

func TestHistEntriesSorted(t *testing.T) {
	var h Hist
	for _, r := range []rune{'A', 'B', 'a', '€', 'A'} {
		h.Observe(r)
	}
	got := h.Entries()
	want := []Entry{
		{Category: "Lu", Count: 3}, // A, B, A
		{Category: "Ll", Count: 1},
		{Category: "Sc", Count: 1},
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
