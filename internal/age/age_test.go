/***********************************************************************
 SPDX-License-Identifier: MIT
 SPDX-FileCopyrightText: © 2026 Warren Young <https://tangentsoft.com/ucstat>
***********************************************************************/

package age

import "testing"

func TestAgeKnown(t *testing.T) {
	cases := []struct {
		r    rune
		want string
		ok   bool
	}{
		{'A', "1.1", true},
		{'€', "2.1", true},
		{'₹', "6.0", true},
		{0x10FFFF, "2.0", true}, // noncharacter assigned in 2.0
		{0x0378, "", false},     // unassigned in BMP
	}
	for _, tc := range cases {
		got, ok := Age(tc.r)
		if ok != tc.ok || got != tc.want {
			t.Errorf("Age(%U)=(%q,%v) want (%q,%v)", tc.r, got, ok, tc.want, tc.ok)
		}
	}
}

func TestMax(t *testing.T) {
	var m Max
	for _, r := range []rune{'A', '€', '₹'} {
		m.Observe(r)
	}
	if m.Version() != "6.0" {
		t.Fatalf("max age: got %q want 6.0", m.Version())
	}
	if m.Assigned() != 3 {
		t.Fatalf("assigned: got %d want 3", m.Assigned())
	}
}

func TestMaxASCII(t *testing.T) {
	var m Max
	for _, r := range []rune{'A', 'z', 0x7F} {
		m.Observe(r)
	}
	if m.Version() != "ASCII" {
		t.Fatalf("max age: got %q want ASCII", m.Version())
	}
	if m.Assigned() != 3 {
		t.Fatalf("assigned: got %d want 3", m.Assigned())
	}
}

func TestMaxLatin1IsUnicode(t *testing.T) {
	var m Max
	m.Observe('A')
	m.Observe(0xA0) // NO-BREAK SPACE; Age 1.1 but > 0x7F
	if m.Version() != "1.1" {
		t.Fatalf("max age: got %q want 1.1", m.Version())
	}
}

func TestHist(t *testing.T) {
	var h Hist
	for _, r := range []rune{'A', 'B', '€'} {
		h.Observe(r)
	}
	got := h.Entries()
	want := []Entry{
		{Age: "ASCII", Count: 2},
		{Age: "2.1", Count: 1},
	}
	if len(got) != len(want) {
		t.Fatalf("Entries() len=%d want %d: %+v", len(got), len(want), got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("Entries()[%d]=%+v want %+v", i, got[i], want[i])
		}
	}
	var empty Hist
	empty.Observe(0x0378)
	if m := empty.Map(); m != nil {
		t.Fatalf("unassigned-only hist: got %v want nil", m)
	}
}

func TestMaxUnassigned(t *testing.T) {
	var m Max
	m.Observe(0x0378)
	if m.Version() != "" {
		t.Fatalf("expected empty max, got %q", m.Version())
	}
	if m.Unassigned() != 1 {
		t.Fatalf("unassigned: got %d want 1", m.Unassigned())
	}
}

func TestMaxMixedAssignedUnassigned(t *testing.T) {
	var m Max
	m.Observe('A')
	m.Observe(0x0378)
	if m.Assigned() != 1 || m.Unassigned() != 1 {
		t.Fatalf("assigned=%d unassigned=%d want 1/1", m.Assigned(), m.Unassigned())
	}
	if m.Version() != "ASCII" {
		t.Fatalf("max age: got %q want ASCII", m.Version())
	}
}
