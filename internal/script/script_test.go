/***********************************************************************
 SPDX-License-Identifier: MIT
 SPDX-FileCopyrightText: © 2026 Warren Young <https://tangentsoft.com/ucstat>
***********************************************************************/

package script

import "testing"

func TestScriptKnown(t *testing.T) {
	cases := []struct {
		r    rune
		want string
		ok   bool
	}{
		{'A', "Latn", true},
		{'a', "Latn", true},
		{'é', "Latn", true},
		{'€', "Zyyy", true}, // Common
		{0x0300, "Zinh", true}, // COMBINING GRAVE ACCENT — Inherited
		{0x0009, "Zyyy", true}, // Common
		{0x0378, "Zzzz", true}, // unassigned → Unknown
		{-1, "", false},
		{0x110000, "", false},
	}
	for _, tc := range cases {
		got, ok := Script(tc.r)
		if ok != tc.ok || got != tc.want {
			t.Errorf("Script(%U)=(%q,%v) want (%q,%v)", tc.r, got, ok, tc.want, tc.ok)
		}
	}
}

func TestNameAndLabel(t *testing.T) {
	n, ok := Name("Latn")
	if !ok || n != "Latin" {
		t.Fatalf("Name(Latn)=(%q,%v)", n, ok)
	}
	n, ok = Name("Zyyy")
	if !ok || n != "Common" {
		t.Fatalf("Name(Zyyy)=(%q,%v)", n, ok)
	}
	n, ok = Name("Zinh")
	if !ok || n != "Inherited" {
		t.Fatalf("Name(Zinh)=(%q,%v)", n, ok)
	}
	n, ok = Name("Zzzz")
	if !ok || n != "Unknown" {
		t.Fatalf("Name(Zzzz)=(%q,%v)", n, ok)
	}
	if _, ok := Name("XXXX"); ok {
		t.Fatal("Name(XXXX) unexpectedly ok")
	}
	if got := Label("Latn"); got != "Latin (Latn)" {
		t.Fatalf("Label(Latn)=%q", got)
	}
	if got := Label("XXXX"); got != "XXXX" {
		t.Fatalf("Label(XXXX)=%q", got)
	}
}

func TestAllTableScriptsHaveLongNames(t *testing.T) {
	seen := make(map[string]bool)
	for _, e := range scripts {
		seen[e.script] = true
	}
	seen["Zzzz"] = true // default for unlisted code points
	for sc := range seen {
		if _, ok := Name(sc); !ok {
			t.Errorf("abbreviated script %q from tables has no long name", sc)
		}
	}
}

func TestHistEntriesSorted(t *testing.T) {
	var h Hist
	for _, r := range []rune{'A', 'B', 'a', '€', 'A'} {
		h.Observe(r)
	}
	got := h.Entries()
	// A, B, a, €, A → Latn:4, Zyyy:1
	want := []Entry{
		{Script: "Latn", Count: 4},
		{Script: "Zyyy", Count: 1},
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
