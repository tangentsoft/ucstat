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
