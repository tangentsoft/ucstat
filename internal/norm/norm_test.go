/***********************************************************************
 SPDX-License-Identifier: MIT
 SPDX-FileCopyrightText: © 2026 Warren Young <https://tangentsoft.com/ucstat>
***********************************************************************/

package norm

import "testing"

func TestQuickCheckKnown(t *testing.T) {
	cases := []struct {
		form Form
		r    rune
		want QC
		ok   bool
	}{
		{NFC, 'A', Yes, true},         // ASCII letter: default Yes
		{NFD, 'A', Yes, true},
		{NFD, 'é', No, true},           // precomposed → NFD_QC=N
		{NFC, 'é', Yes, true},          // already NFC
		{NFC, 0x0300, Maybe, true},     // combining grave → NFC_QC=M
		{NFD, 0x0300, Yes, true},
		{NFC, -1, "", false},
		{NFC, 0x110000, "", false},
	}
	for _, tc := range cases {
		got, ok := QuickCheck(tc.form, tc.r)
		if ok != tc.ok || got != tc.want {
			t.Errorf("QuickCheck(%v,%U)=(%q,%v) want (%q,%v)", tc.form, tc.r, got, ok, tc.want, tc.ok)
		}
	}
}

func TestAll(t *testing.T) {
	c, ok := All('é')
	if !ok {
		t.Fatal("All(é) not ok")
	}
	if c.NFC != Yes || c.NFD != No {
		t.Fatalf("All(é)=%+v", c)
	}
}

func TestSummaryVerdicts(t *testing.T) {
	var s Summary
	if s.Map() != nil {
		t.Fatal("empty Summary.Map should be nil")
	}
	if s.Label() != "" {
		t.Fatal("empty Summary.Label should be empty")
	}
	s.Observe('A')
	s.Observe('B')
	got := s.Map()
	want := map[string]string{"nfc": "yes", "nfd": "yes", "nfkc": "yes", "nfkd": "yes"}
	for k, v := range want {
		if got[k] != v {
			t.Errorf("ASCII %s=%q want %q (map=%v)", k, got[k], v, got)
		}
	}
	if got := s.Label(); got != "all" {
		t.Fatalf("ASCII Label=%q want all", got)
	}

	var composed Summary
	composed.Observe('é') // NFD_QC=N, NFC_QC=Y; NFKD_QC=N, NFKC_QC=Y
	got = composed.Map()
	if got["nfc"] != "yes" || got["nfd"] != "no" {
		t.Fatalf("composed é verdicts: %v", got)
	}
	if got := composed.Label(); got != "NFC, NFKC" {
		t.Fatalf("composed é Label=%q want NFC, NFKC", got)
	}

	var maybe Summary
	maybe.Observe(0x0300) // NFC_QC=M; NFD_QC=Y → list yes forms
	if m := maybe.Map(); m["nfc"] != "maybe" || m["nfd"] != "yes" {
		t.Fatalf("combining grave map=%v", m)
	}
	if got := maybe.Label(); got != "NFD, NFKD" {
		t.Fatalf("combining grave Label=%q want NFD, NFKD", got)
	}

	var mixed Summary
	mixed.Observe('é')    // NFD N
	mixed.Observe(0x0300) // NFC M
	got = mixed.Map()
	if got["nfd"] != "no" || got["nfc"] != "maybe" {
		t.Fatalf("mixed verdicts: %v", got)
	}
}
