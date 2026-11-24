/***********************************************************************
 SPDX-License-Identifier: MIT
 SPDX-FileCopyrightText: © 2026 Warren Young <https://tangentsoft.com/ucstat>
***********************************************************************/

package emoji

import "testing"

func TestEmojiGrinning(t *testing.T) {
	r := rune(0x1F600)
	if !Has(r, "Emoji") {
		t.Fatal("U+1F600 should be Emoji")
	}
	props := Props(r)
	if len(props) < 2 {
		t.Fatalf("Props(U+1F600)=%v want several", props)
	}
}

func TestClass(t *testing.T) {
	cases := []struct {
		r    rune
		want string
	}{
		{0x1F600, Standalone}, // grinning face (presentation)
		{0x1F913, Standalone}, // nerd face
		{'0', ""},             // keycap base: not reported
		{'#', ""},
		{'*', ""},
		{0x00A9, ""},         // © text-default: not Standalone
		{0x2764, ""},         // ❤ text-default: not Standalone
		{0x1F3FB, Composed},  // Fitzpatrick modifier
		{0x1F1E6, Composed},  // regional indicator
		{0x200D, Components}, // ZWJ
		{0xFE0F, Components}, // VS16
		{'A', ""},
	}
	for _, tc := range cases {
		if got := Class(tc.r); got != tc.want {
			t.Errorf("Class(%U)=%q want %q", tc.r, got, tc.want)
		}
	}
}

func TestReportProps(t *testing.T) {
	digit := ReportProps('0')
	if digit != nil {
		t.Fatalf("digit ReportProps=%v want nil", digit)
	}
	zwj := ReportProps(0x200D)
	if len(zwj) != 1 || zwj[0] != Components {
		t.Fatalf("ZWJ ReportProps=%v want [%s]", zwj, Components)
	}
	fitz := ReportProps(0x1F3FB)
	if !contains(fitz, Composed) || !contains(fitz, "Emoji_Modifier") {
		t.Fatalf("Fitzpatrick ReportProps=%v", fitz)
	}
	for _, leak := range []string{"Emoji", "Emoji_Component", "Emoji_Presentation", "Extended_Pictographic"} {
		if contains(fitz, leak) {
			t.Fatalf("Fitzpatrick ReportProps=%v still has %s", fitz, leak)
		}
	}
	face := ReportProps(0x1F600)
	if !contains(face, Standalone) {
		t.Fatalf("grinning ReportProps=%v missing Standalone", face)
	}
	if contains(face, "Extended_Pictographic") || contains(face, "Emoji_Presentation") {
		t.Fatalf("grinning should not re-emit pictographic/presentation: %v", face)
	}
	copy := ReportProps(0x00A9)
	if copy != nil {
		t.Fatalf("© ReportProps=%v want nil", copy)
	}
}

func TestHistClasses(t *testing.T) {
	var h Hist
	h.Observe(0x1F9D1) // person → Standalone
	h.Observe(0x1F3FB) // skin tone → Composed
	h.Observe(0x200D)  // ZWJ → Components
	h.Observe('1')     // keycap digit → omit
	h.Observe(0x00A9)  // © → omit
	m := h.Map()
	if m[Standalone] != 1 || m[Composed] != 1 || m[Components] != 1 {
		t.Fatalf("Hist Map=%v", m)
	}
	if _, ok := m["Emoji"]; ok {
		t.Fatalf("raw Emoji should be absent: %v", m)
	}
	if _, ok := m["Extended_Pictographic"]; ok {
		t.Fatalf("Extended_Pictographic should be absent: %v", m)
	}
}

func contains(ss []string, want string) bool {
	for _, s := range ss {
		if s == want {
			return true
		}
	}
	return false
}
