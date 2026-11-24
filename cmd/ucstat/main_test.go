/***********************************************************************
 SPDX-License-Identifier: MIT
 SPDX-FileCopyrightText: © 2026 Warren Young <https://tangentsoft.com/ucstat>
***********************************************************************/

package main

import (
	"bytes"
	"encoding/binary"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Fixed width so category/block/script bar charts are deterministic in tests.
// Category leader for "Ll  Lowercase_Letter  " is 2+2+2+16+2=24; count tip
// "  1" is 3 → barMax = 40-24-3 = 13 when long names are present.
// Block charts omit the long-name column: "ASCII  " leader is 2+5+2=9 →
// barMax = 28; Latin_1_Sup leader 15 → 22; Currency_Symbols (16) → 17.
// Script leader for "Latn  Latin  " is 2+4+2+5+2=15 → barMax = 40-15-3 = 22;
// with Common (6) as longest, leader 16 → barMax = 21.
func withChartWidth(t *testing.T, cols int) {
	t.Helper()
	prev := outputColumns
	outputColumns = func() int { return cols }
	t.Cleanup(func() { outputColumns = prev })
}

// bar is strings.Repeat pre-bound to the full-block chart glyph.
func bar(n int) string { return strings.Repeat("█", n) }

func TestRunEmpty(t *testing.T) {
	var out bytes.Buffer
	code := run([]string{}, strings.NewReader(""), &out)
	if code != 0 {
		t.Fatalf("exit %d", code)
	}
	if out.Len() != 0 {
		t.Fatalf("tabular empty want silence, got %q", out.String())
	}

	out.Reset()
	code = run([]string{"--json"}, strings.NewReader(""), &out)
	if code != 0 {
		t.Fatalf("exit %d", code)
	}
	want := `{"chars":0}` + "\n"
	if out.String() != want {
		t.Fatalf("json empty:\n got %q\nwant %q", out.String(), want)
	}
}

func TestRunOneRuneDetail(t *testing.T) {
	withChartWidth(t, 40)
	var out bytes.Buffer
	code := run([]string{}, strings.NewReader("é"), &out)
	if code != 0 {
		t.Fatalf("exit %d", code)
	}
	catBar := bar(13)
	blockBar := bar(22)
	scriptBar := bar(22)
	ageBar := bar(30)
	eawBar := bar(21)
	bidiBar := bar(17)
	numBar := bar(23)
	propBar := bar(20)
	want := "Encoding: UTF-8\nU+00E9 'é'\n       Age: 1.1\n      Name: LATIN SMALL LETTER E WITH ACUTE\n  Category: Lowercase_Letter (Ll)\n     Block: Latin_1_Supplement (Latin_1_Sup)\n    Script: Latin (Latn)\n     Width: Ambiguous (A)\n      Bidi: Left_To_Right (L)\n   Numeric: None\n     Props: Alphabetic, Cased, Grapheme_Base, ID_Continue, ID_Start, Lowercase, XID_Continue, XID_Start\n    NFC_QC: Y\n    NFD_QC: N\n   NFKC_QC: Y\n   NFKD_QC: N\n\n   Encoding: UTF-8\nMaximum age: 1.1\n   Assigned: 1 (all)\n Normalized: NFC, NFKC\n\nAges:\n  1.1  " + ageBar + "  1\n\nCategories:\n  Ll  Lowercase_Letter  " + catBar + "  1\n\nBlocks:\n  Latin_1_Sup  " + blockBar + "  1\n\nScripts:\n  Latn  Latin  " + scriptBar + "  1\n\nWidths:\n  A  Ambiguous  " + eawBar + "  1\n\nBidi classes:\n  L  Left_To_Right  " + bidiBar + "  1\n\nNumeric types:\n  None  None  " + numBar + "  1\n\nProperties:\n  Alphabetic     " + propBar + "  1\n  Cased          " + propBar + "  1\n  Grapheme_Base  " + propBar + "  1\n  ID_Continue    " + propBar + "  1\n  ID_Start       " + propBar + "  1\n  Lowercase      " + propBar + "  1\n  XID_Continue   " + propBar + "  1\n  XID_Start      " + propBar + "  1\n"
	if out.String() != want {
		t.Fatalf("tabular detail:\n got %q\nwant %q", out.String(), want)
	}

	out.Reset()
	code = run([]string{"--json"}, strings.NewReader("é"), &out)
	if code != 0 {
		t.Fatalf("exit %d", code)
	}
	wantJSON := `{"chars":[{"cp":"U+00E9","char":"é","age":"1.1","name":"LATIN SMALL LETTER E WITH ACUTE","category":"Ll","block":"Latin_1_Sup","script":"Latn","eaw":"A","bidi":"L","numeric":"None","props":["Alphabetic","Cased","Grapheme_Base","ID_Continue","ID_Start","Lowercase","XID_Continue","XID_Start"],"nfc_qc":"Y","nfd_qc":"N","nfkc_qc":"Y","nfkd_qc":"N"}],"encoding":"UTF-8","age":"1.1","assigned":1,"unassigned":0,"ages":{"1.1":1},"categories":{"Ll":1},"blocks":{"Latin_1_Sup":1},"scripts":{"Latn":1},"eaw":{"A":1},"bidi":{"L":1},"numeric":{"None":1},"props":{"Alphabetic":1,"Cased":1,"Grapheme_Base":1,"ID_Continue":1,"ID_Start":1,"Lowercase":1,"XID_Continue":1,"XID_Start":1},"normalized":"NFC, NFKC","norm":{"nfc":"yes","nfd":"no","nfkc":"yes","nfkd":"no"}}` + "\n"
	if out.String() != wantJSON {
		t.Fatalf("json detail:\n got %q\nwant %q", out.String(), wantJSON)
	}
}

func TestRunOneRuneASCII(t *testing.T) {
	withChartWidth(t, 40)
	var out bytes.Buffer
	code := run([]string{}, strings.NewReader("A"), &out)
	if code != 0 {
		t.Fatalf("exit %d", code)
	}
	catBar := bar(13)
	blockBar := bar(28)
	scriptBar := bar(22)
	ageBar := bar(28)
	eawBar := bar(23)
	bidiBar := bar(17)
	numBar := bar(23)
	propBar := bar(10)
	want := "Encoding: UTF-8\nU+0041 'A'\n       Age: ASCII\n      Name: LATIN CAPITAL LETTER A\n  Category: Uppercase_Letter (Lu)\n     Block: Basic_Latin (ASCII)\n    Script: Latin (Latn)\n     Width: Narrow (Na)\n      Bidi: Left_To_Right (L)\n   Numeric: None\n     Props: ASCII_Hex_Digit, Alphabetic, Cased, Changes_When_Casefolded, Grapheme_Base, Hex_Digit, ID_Continue, ID_Start, Uppercase, XID_Continue, XID_Start\n    NFC_QC: Y\n    NFD_QC: Y\n   NFKC_QC: Y\n   NFKD_QC: Y\n\n   Encoding: UTF-8\nMaximum age: ASCII\n   Assigned: 1 (all)\n Normalized: all\n\nAges:\n  ASCII  " + ageBar + "  1\n\nCategories:\n  Lu  Uppercase_Letter  " + catBar + "  1\n\nBlocks:\n  ASCII  " + blockBar + "  1\n\nScripts:\n  Latn  Latin  " + scriptBar + "  1\n\nWidths:\n  Na  Narrow  " + eawBar + "  1\n\nBidi classes:\n  L  Left_To_Right  " + bidiBar + "  1\n\nNumeric types:\n  None  None  " + numBar + "  1\n\nProperties:\n  ASCII_Hex_Digit          " + propBar + "  1\n  Alphabetic               " + propBar + "  1\n  Cased                    " + propBar + "  1\n  Changes_When_Casefolded  " + propBar + "  1\n  Grapheme_Base            " + propBar + "  1\n  Hex_Digit                " + propBar + "  1\n  ID_Continue              " + propBar + "  1\n  ID_Start                 " + propBar + "  1\n  Uppercase                " + propBar + "  1\n  XID_Continue             " + propBar + "  1\n  XID_Start                " + propBar + "  1\n"
	if out.String() != want {
		t.Fatalf("tabular ASCII detail:\n got %q\nwant %q", out.String(), want)
	}
}

func TestRunAggregate(t *testing.T) {
	withChartWidth(t, 40)
	var out bytes.Buffer
	code := run([]string{}, strings.NewReader("A€"), &out)
	if code != 0 {
		t.Fatalf("exit %d", code)
	}
	catBar := bar(13)
	blockBar := bar(17)
	scriptBar := bar(21)
	ageBar := bar(28)
	eawBar := bar(20)
	bidiBar := bar(10)
	numBar := bar(23)
	propBar2 := bar(10)
	propBar1 := bar(5)
	want := "   Encoding: UTF-8\nMaximum age: 2.1\n   Assigned: 2 (all)\n Normalized: all\n\nAges:\n  2.1    " + ageBar + "  1\n  ASCII  " + ageBar + "  1\n\nCategories:\n  Lu  Uppercase_Letter  " + catBar + "  1\n  Sc  Currency_Symbol   " + catBar + "  1\n\nBlocks:\n  ASCII             " + blockBar + "  1\n  Currency_Symbols  " + blockBar + "  1\n\nScripts:\n  Latn  Latin   " + scriptBar + "  1\n  Zyyy  Common  " + scriptBar + "  1\n\nWidths:\n  A   Ambiguous  " + eawBar + "  1\n  Na  Narrow     " + eawBar + "  1\n\nBidi classes:\n  ET  European_Terminator  " + bidiBar + "  1\n  L   Left_To_Right        " + bidiBar + "  1\n\nNumeric types:\n  None  None  " + numBar + "  2\n\nProperties:\n  Grapheme_Base            " + propBar2 + "  2\n  ASCII_Hex_Digit          " + propBar1 + "  1\n  Alphabetic               " + propBar1 + "  1\n  Cased                    " + propBar1 + "  1\n  Changes_When_Casefolded  " + propBar1 + "  1\n  Hex_Digit                " + propBar1 + "  1\n  ID_Continue              " + propBar1 + "  1\n  ID_Start                 " + propBar1 + "  1\n  Uppercase                " + propBar1 + "  1\n  XID_Continue             " + propBar1 + "  1\n  XID_Start                " + propBar1 + "  1\n"
	if out.String() != want {
		t.Fatalf("tabular aggregate:\n got %q\nwant %q", out.String(), want)
	}

	out.Reset()
	code = run([]string{"--json"}, strings.NewReader("A€"), &out)
	if code != 0 {
		t.Fatalf("exit %d", code)
	}
	wantJSON := `{"encoding":"UTF-8","age":"2.1","assigned":2,"unassigned":0,"chars":2,"ages":{"2.1":1,"ASCII":1},"categories":{"Lu":1,"Sc":1},"blocks":{"ASCII":1,"Currency_Symbols":1},"scripts":{"Latn":1,"Zyyy":1},"eaw":{"A":1,"Na":1},"bidi":{"ET":1,"L":1},"numeric":{"None":2},"props":{"ASCII_Hex_Digit":1,"Alphabetic":1,"Cased":1,"Changes_When_Casefolded":1,"Grapheme_Base":2,"Hex_Digit":1,"ID_Continue":1,"ID_Start":1,"Uppercase":1,"XID_Continue":1,"XID_Start":1},"normalized":"all","norm":{"nfc":"yes","nfd":"yes","nfkc":"yes","nfkd":"yes"}}` + "\n"
	if out.String() != wantJSON {
		t.Fatalf("json aggregate:\n got %q\nwant %q", out.String(), wantJSON)
	}
}

func TestRunAggregateASCII(t *testing.T) {
	var out bytes.Buffer
	code := run([]string{"--json"}, strings.NewReader("Az"), &out)
	if code != 0 {
		t.Fatalf("exit %d", code)
	}
	wantJSON := `{"encoding":"UTF-8","age":"ASCII","assigned":2,"unassigned":0,"chars":2,"ages":{"ASCII":2},"categories":{"Ll":1,"Lu":1},"blocks":{"ASCII":2},"scripts":{"Latn":2},"eaw":{"Na":2},"bidi":{"L":2},"numeric":{"None":2},"props":{"ASCII_Hex_Digit":1,"Alphabetic":2,"Cased":2,"Changes_When_Casefolded":1,"Grapheme_Base":2,"Hex_Digit":1,"ID_Continue":2,"ID_Start":2,"Lowercase":1,"Uppercase":1,"XID_Continue":2,"XID_Start":2},"normalized":"all","norm":{"nfc":"yes","nfd":"yes","nfkc":"yes","nfkd":"yes"}}` + "\n"
	if out.String() != wantJSON {
		t.Fatalf("json ASCII aggregate:\n got %q\nwant %q", out.String(), wantJSON)
	}
}

func TestRunDetailsFlag(t *testing.T) {
	withChartWidth(t, 40)
	var out bytes.Buffer
	code := run([]string{"--details"}, strings.NewReader("Aé"), &out)
	if code != 0 {
		t.Fatalf("exit %d", code)
	}
	catBar := bar(13)
	blockBar := bar(22)
	scriptBar := bar(22)
	ageBar := bar(28)
	eawBar := bar(20)
	bidiBar := bar(17)
	numBar := bar(23)
	propBar2 := bar(10)
	propBar1 := bar(5)
	want := "Encoding: UTF-8\nU+0041 'A'\n       Age: ASCII\n      Name: LATIN CAPITAL LETTER A\n  Category: Uppercase_Letter (Lu)\n     Block: Basic_Latin (ASCII)\n    Script: Latin (Latn)\n     Width: Narrow (Na)\n      Bidi: Left_To_Right (L)\n   Numeric: None\n     Props: ASCII_Hex_Digit, Alphabetic, Cased, Changes_When_Casefolded, Grapheme_Base, Hex_Digit, ID_Continue, ID_Start, Uppercase, XID_Continue, XID_Start\n    NFC_QC: Y\n    NFD_QC: Y\n   NFKC_QC: Y\n   NFKD_QC: Y\n\nU+00E9 'é'\n       Age: 1.1\n      Name: LATIN SMALL LETTER E WITH ACUTE\n  Category: Lowercase_Letter (Ll)\n     Block: Latin_1_Supplement (Latin_1_Sup)\n    Script: Latin (Latn)\n     Width: Ambiguous (A)\n      Bidi: Left_To_Right (L)\n   Numeric: None\n     Props: Alphabetic, Cased, Grapheme_Base, ID_Continue, ID_Start, Lowercase, XID_Continue, XID_Start\n    NFC_QC: Y\n    NFD_QC: N\n   NFKC_QC: Y\n   NFKD_QC: N\n\n   Encoding: UTF-8\nMaximum age: 1.1\n   Assigned: 2 (all)\n Normalized: NFC, NFKC\n\nAges:\n  1.1    " + ageBar + "  1\n  ASCII  " + ageBar + "  1\n\nCategories:\n  Ll  Lowercase_Letter  " + catBar + "  1\n  Lu  Uppercase_Letter  " + catBar + "  1\n\nBlocks:\n  ASCII        " + blockBar + "  1\n  Latin_1_Sup  " + blockBar + "  1\n\nScripts:\n  Latn  Latin  " + scriptBar + "  2\n\nWidths:\n  A   Ambiguous  " + eawBar + "  1\n  Na  Narrow     " + eawBar + "  1\n\nBidi classes:\n  L  Left_To_Right  " + bidiBar + "  2\n\nNumeric types:\n  None  None  " + numBar + "  2\n\nProperties:\n  Alphabetic               " + propBar2 + "  2\n  Cased                    " + propBar2 + "  2\n  Grapheme_Base            " + propBar2 + "  2\n  ID_Continue              " + propBar2 + "  2\n  ID_Start                 " + propBar2 + "  2\n  XID_Continue             " + propBar2 + "  2\n  XID_Start                " + propBar2 + "  2\n  ASCII_Hex_Digit          " + propBar1 + "  1\n  Changes_When_Casefolded  " + propBar1 + "  1\n  Hex_Digit                " + propBar1 + "  1\n  Lowercase                " + propBar1 + "  1\n  Uppercase                " + propBar1 + "  1\n"
	if out.String() != want {
		t.Fatalf("tabular --details:\n got %q\nwant %q", out.String(), want)
	}

	out.Reset()
	code = run([]string{"--details", "--json"}, strings.NewReader("Aé"), &out)
	if code != 0 {
		t.Fatalf("exit %d", code)
	}
	wantJSON := `{"chars":[{"cp":"U+0041","char":"A","age":"ASCII","name":"LATIN CAPITAL LETTER A","category":"Lu","block":"ASCII","script":"Latn","eaw":"Na","bidi":"L","numeric":"None","props":["ASCII_Hex_Digit","Alphabetic","Cased","Changes_When_Casefolded","Grapheme_Base","Hex_Digit","ID_Continue","ID_Start","Uppercase","XID_Continue","XID_Start"],"nfc_qc":"Y","nfd_qc":"Y","nfkc_qc":"Y","nfkd_qc":"Y"},{"cp":"U+00E9","char":"é","age":"1.1","name":"LATIN SMALL LETTER E WITH ACUTE","category":"Ll","block":"Latin_1_Sup","script":"Latn","eaw":"A","bidi":"L","numeric":"None","props":["Alphabetic","Cased","Grapheme_Base","ID_Continue","ID_Start","Lowercase","XID_Continue","XID_Start"],"nfc_qc":"Y","nfd_qc":"N","nfkc_qc":"Y","nfkd_qc":"N"}],"encoding":"UTF-8","age":"1.1","assigned":2,"unassigned":0,"ages":{"1.1":1,"ASCII":1},"categories":{"Ll":1,"Lu":1},"blocks":{"ASCII":1,"Latin_1_Sup":1},"scripts":{"Latn":2},"eaw":{"A":1,"Na":1},"bidi":{"L":2},"numeric":{"None":2},"props":{"ASCII_Hex_Digit":1,"Alphabetic":2,"Cased":2,"Changes_When_Casefolded":1,"Grapheme_Base":2,"Hex_Digit":1,"ID_Continue":2,"ID_Start":2,"Lowercase":1,"Uppercase":1,"XID_Continue":2,"XID_Start":2},"normalized":"NFC, NFKC","norm":{"nfc":"yes","nfd":"no","nfkc":"yes","nfkd":"no"}}` + "\n"
	if out.String() != wantJSON {
		t.Fatalf("json --details:\n got %q\nwant %q", out.String(), wantJSON)
	}
}

func TestRunCategoryBarsScaled(t *testing.T) {
	withChartWidth(t, 40)
	// AAAAa → Lu:4 Ll:1; max bar 13; Ll gets round(1*13/4)=3
	// Blocks: all ASCII → single bar of 28; Scripts: all Latn → 22
	var out bytes.Buffer
	code := run([]string{}, strings.NewReader("AAAAa"), &out)
	if code != 0 {
		t.Fatalf("exit %d", code)
	}
	lu := bar(13)
	ll := bar(3)
	blockBar := bar(28)
	scriptBar := bar(22)
	ageBar := bar(28)
	eawBar := bar(23)
	bidiBar := bar(17)
	numBar := bar(23)
	propBar5 := bar(10)
	propBar4 := bar(8)
	propBar1 := bar(2)
	want := "   Encoding: UTF-8\nMaximum age: ASCII\n   Assigned: 5 (all)\n Normalized: all\n\nAges:\n  ASCII  " + ageBar + "  5\n\nCategories:\n  Lu  Uppercase_Letter  " + lu + "  4\n  Ll  Lowercase_Letter  " + ll + "  1\n\nBlocks:\n  ASCII  " + blockBar + "  5\n\nScripts:\n  Latn  Latin  " + scriptBar + "  5\n\nWidths:\n  Na  Narrow  " + eawBar + "  5\n\nBidi classes:\n  L  Left_To_Right  " + bidiBar + "  5\n\nNumeric types:\n  None  None  " + numBar + "  5\n\nProperties:\n  ASCII_Hex_Digit          " + propBar5 + "  5\n  Alphabetic               " + propBar5 + "  5\n  Cased                    " + propBar5 + "  5\n  Grapheme_Base            " + propBar5 + "  5\n  Hex_Digit                " + propBar5 + "  5\n  ID_Continue              " + propBar5 + "  5\n  ID_Start                 " + propBar5 + "  5\n  XID_Continue             " + propBar5 + "  5\n  XID_Start                " + propBar5 + "  5\n  Changes_When_Casefolded  " + propBar4 + "  4\n  Uppercase                " + propBar4 + "  4\n  Lowercase                " + propBar1 + "  1\n"
	if out.String() != want {
		t.Fatalf("scaled bars:\n got %q\nwant %q", out.String(), want)
	}
}

func TestRunDetailsEmptyJSON(t *testing.T) {
	var out bytes.Buffer
	code := run([]string{"--details", "--json"}, strings.NewReader(""), &out)
	if code != 0 {
		t.Fatalf("exit %d", code)
	}
	want := `{"chars":[]}` + "\n"
	if out.String() != want {
		t.Fatalf("json --details empty:\n got %q\nwant %q", out.String(), want)
	}
}

func TestRunFile(t *testing.T) {
	withChartWidth(t, 40)
	dir := t.TempDir()
	path := filepath.Join(dir, "in.txt")
	if err := os.WriteFile(path, []byte("é"), 0o644); err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	code := run([]string{path}, strings.NewReader(""), &out)
	if code != 0 {
		t.Fatalf("exit %d", code)
	}
	catBar := bar(13)
	blockBar := bar(22)
	scriptBar := bar(22)
	ageBar := bar(30)
	eawBar := bar(21)
	bidiBar := bar(17)
	numBar := bar(23)
	propBar := bar(20)
	want := "Encoding: UTF-8\nU+00E9 'é'\n       Age: 1.1\n      Name: LATIN SMALL LETTER E WITH ACUTE\n  Category: Lowercase_Letter (Ll)\n     Block: Latin_1_Supplement (Latin_1_Sup)\n    Script: Latin (Latn)\n     Width: Ambiguous (A)\n      Bidi: Left_To_Right (L)\n   Numeric: None\n     Props: Alphabetic, Cased, Grapheme_Base, ID_Continue, ID_Start, Lowercase, XID_Continue, XID_Start\n    NFC_QC: Y\n    NFD_QC: N\n   NFKC_QC: Y\n   NFKD_QC: N\n\n   Encoding: UTF-8\nMaximum age: 1.1\n   Assigned: 1 (all)\n Normalized: NFC, NFKC\n\nAges:\n  1.1  " + ageBar + "  1\n\nCategories:\n  Ll  Lowercase_Letter  " + catBar + "  1\n\nBlocks:\n  Latin_1_Sup  " + blockBar + "  1\n\nScripts:\n  Latn  Latin  " + scriptBar + "  1\n\nWidths:\n  A  Ambiguous  " + eawBar + "  1\n\nBidi classes:\n  L  Left_To_Right  " + bidiBar + "  1\n\nNumeric types:\n  None  None  " + numBar + "  1\n\nProperties:\n  Alphabetic     " + propBar + "  1\n  Cased          " + propBar + "  1\n  Grapheme_Base  " + propBar + "  1\n  ID_Continue    " + propBar + "  1\n  ID_Start       " + propBar + "  1\n  Lowercase      " + propBar + "  1\n  XID_Continue   " + propBar + "  1\n  XID_Start      " + propBar + "  1\n"
	if out.String() != want {
		t.Fatalf("file detail:\n got %q\nwant %q", out.String(), want)
	}
}

func utf16LEWithBOM(runes ...rune) []byte {
	var buf bytes.Buffer
	_ = binary.Write(&buf, binary.LittleEndian, uint16(0xFEFF))
	for _, r := range runes {
		if r > 0xFFFF {
			r1, r2 := utf16SurrogatePair(r)
			_ = binary.Write(&buf, binary.LittleEndian, r1)
			_ = binary.Write(&buf, binary.LittleEndian, r2)
			continue
		}
		_ = binary.Write(&buf, binary.LittleEndian, uint16(r))
	}
	return buf.Bytes()
}

func utf16SurrogatePair(r rune) (uint16, uint16) {
	r -= 0x10000
	return uint16(0xD800 + (r >> 10)), uint16(0xDC00 + (r & 0x3FF))
}

func TestRunUTF16LEDetail(t *testing.T) {
	withChartWidth(t, 40)
	var out bytes.Buffer
	code := run([]string{}, bytes.NewReader(utf16LEWithBOM('é')), &out)
	if code != 0 {
		t.Fatalf("exit %d", code)
	}
	catBar := bar(13)
	blockBar := bar(22)
	scriptBar := bar(22)
	ageBar := bar(30)
	eawBar := bar(21)
	bidiBar := bar(17)
	numBar := bar(23)
	propBar := bar(20)
	want := "Encoding: UTF-16LE\nU+00E9 'é'\n       Age: 1.1\n      Name: LATIN SMALL LETTER E WITH ACUTE\n  Category: Lowercase_Letter (Ll)\n     Block: Latin_1_Supplement (Latin_1_Sup)\n    Script: Latin (Latn)\n     Width: Ambiguous (A)\n      Bidi: Left_To_Right (L)\n   Numeric: None\n     Props: Alphabetic, Cased, Grapheme_Base, ID_Continue, ID_Start, Lowercase, XID_Continue, XID_Start\n    NFC_QC: Y\n    NFD_QC: N\n   NFKC_QC: Y\n   NFKD_QC: N\n\n   Encoding: UTF-16LE\nMaximum age: 1.1\n   Assigned: 1 (all)\n Normalized: NFC, NFKC\n\nAges:\n  1.1  " + ageBar + "  1\n\nCategories:\n  Ll  Lowercase_Letter  " + catBar + "  1\n\nBlocks:\n  Latin_1_Sup  " + blockBar + "  1\n\nScripts:\n  Latn  Latin  " + scriptBar + "  1\n\nWidths:\n  A  Ambiguous  " + eawBar + "  1\n\nBidi classes:\n  L  Left_To_Right  " + bidiBar + "  1\n\nNumeric types:\n  None  None  " + numBar + "  1\n\nProperties:\n  Alphabetic     " + propBar + "  1\n  Cased          " + propBar + "  1\n  Grapheme_Base  " + propBar + "  1\n  ID_Continue    " + propBar + "  1\n  ID_Start       " + propBar + "  1\n  Lowercase      " + propBar + "  1\n  XID_Continue   " + propBar + "  1\n  XID_Start      " + propBar + "  1\n"
	if out.String() != want {
		t.Fatalf("UTF-16LE detail:\n got %q\nwant %q", out.String(), want)
	}

	out.Reset()
	code = run([]string{"--json"}, bytes.NewReader(utf16LEWithBOM('é')), &out)
	if code != 0 {
		t.Fatalf("exit %d", code)
	}
	wantJSON := `{"chars":[{"cp":"U+00E9","char":"é","age":"1.1","name":"LATIN SMALL LETTER E WITH ACUTE","category":"Ll","block":"Latin_1_Sup","script":"Latn","eaw":"A","bidi":"L","numeric":"None","props":["Alphabetic","Cased","Grapheme_Base","ID_Continue","ID_Start","Lowercase","XID_Continue","XID_Start"],"nfc_qc":"Y","nfd_qc":"N","nfkc_qc":"Y","nfkd_qc":"N"}],"encoding":"UTF-16LE","age":"1.1","assigned":1,"unassigned":0,"ages":{"1.1":1},"categories":{"Ll":1},"blocks":{"Latin_1_Sup":1},"scripts":{"Latn":1},"eaw":{"A":1},"bidi":{"L":1},"numeric":{"None":1},"props":{"Alphabetic":1,"Cased":1,"Grapheme_Base":1,"ID_Continue":1,"ID_Start":1,"Lowercase":1,"XID_Continue":1,"XID_Start":1},"normalized":"NFC, NFKC","norm":{"nfc":"yes","nfd":"no","nfkc":"yes","nfkd":"no"}}` + "\n"
	if out.String() != wantJSON {
		t.Fatalf("UTF-16LE json:\n got %q\nwant %q", out.String(), wantJSON)
	}
}

func utf32LENoBOM(runes ...rune) []byte {
	var buf bytes.Buffer
	for _, r := range runes {
		_ = binary.Write(&buf, binary.LittleEndian, uint32(r))
	}
	return buf.Bytes()
}

func TestRunEncodingFlagUTF32LE(t *testing.T) {
	withChartWidth(t, 40)
	var out bytes.Buffer
	code := run([]string{"--encoding=utf-32le", "--json"}, bytes.NewReader(utf32LENoBOM('é')), &out)
	if code != 0 {
		t.Fatalf("exit %d", code)
	}
	wantJSON := `{"chars":[{"cp":"U+00E9","char":"é","age":"1.1","name":"LATIN SMALL LETTER E WITH ACUTE","category":"Ll","block":"Latin_1_Sup","script":"Latn","eaw":"A","bidi":"L","numeric":"None","props":["Alphabetic","Cased","Grapheme_Base","ID_Continue","ID_Start","Lowercase","XID_Continue","XID_Start"],"nfc_qc":"Y","nfd_qc":"N","nfkc_qc":"Y","nfkd_qc":"N"}],"encoding":"UTF-32LE","age":"1.1","assigned":1,"unassigned":0,"ages":{"1.1":1},"categories":{"Ll":1},"blocks":{"Latin_1_Sup":1},"scripts":{"Latn":1},"eaw":{"A":1},"bidi":{"L":1},"numeric":{"None":1},"props":{"Alphabetic":1,"Cased":1,"Grapheme_Base":1,"ID_Continue":1,"ID_Start":1,"Lowercase":1,"XID_Continue":1,"XID_Start":1},"normalized":"NFC, NFKC","norm":{"nfc":"yes","nfd":"no","nfkc":"yes","nfkd":"no"}}` + "\n"
	if out.String() != wantJSON {
		t.Fatalf("forced UTF-32LE json:\n got %q\nwant %q", out.String(), wantJSON)
	}
}

func TestRunEncodingFlagBOMOverride(t *testing.T) {
	// --encoding=utf-8 but stream is UTF-16LE with BOM → obey BOM.
	var out bytes.Buffer
	code := run([]string{"--encoding=utf-8", "--json"}, bytes.NewReader(utf16LEWithBOM('é')), &out)
	if code != 0 {
		t.Fatalf("exit %d", code)
	}
	wantJSON := `{"chars":[{"cp":"U+00E9","char":"é","age":"1.1","name":"LATIN SMALL LETTER E WITH ACUTE","category":"Ll","block":"Latin_1_Sup","script":"Latn","eaw":"A","bidi":"L","numeric":"None","props":["Alphabetic","Cased","Grapheme_Base","ID_Continue","ID_Start","Lowercase","XID_Continue","XID_Start"],"nfc_qc":"Y","nfd_qc":"N","nfkc_qc":"Y","nfkd_qc":"N"}],"encoding":"UTF-16LE","age":"1.1","assigned":1,"unassigned":0,"ages":{"1.1":1},"categories":{"Ll":1},"blocks":{"Latin_1_Sup":1},"scripts":{"Latn":1},"eaw":{"A":1},"bidi":{"L":1},"numeric":{"None":1},"props":{"Alphabetic":1,"Cased":1,"Grapheme_Base":1,"ID_Continue":1,"ID_Start":1,"Lowercase":1,"XID_Continue":1,"XID_Start":1},"normalized":"NFC, NFKC","norm":{"nfc":"yes","nfd":"no","nfkc":"yes","nfkd":"no"}}` + "\n"
	if out.String() != wantJSON {
		t.Fatalf("BOM override json:\n got %q\nwant %q", out.String(), wantJSON)
	}
}

func TestRunEncodingFlagMultiInputBOMWins(t *testing.T) {
	// Global --encoding=utf-8: BOM-less file uses it; UTF-16LE BOM file overrides per source.
	dir := t.TempDir()
	utf8Path := filepath.Join(dir, "plain.txt")
	utf16Path := filepath.Join(dir, "bom.txt")
	if err := os.WriteFile(utf8Path, []byte("A"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(utf16Path, utf16LEWithBOM('B'), 0o644); err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	code := run([]string{"--encoding=utf-8", "--json", utf8Path, utf16Path}, strings.NewReader(""), &out)
	if code != 0 {
		t.Fatalf("exit %d", code)
	}
	got := out.String()
	if !strings.Contains(got, `"encodings":`) {
		t.Fatalf("want per-path encodings, got %s", got)
	}
	if !strings.Contains(got, `"UTF-8"`) || !strings.Contains(got, `"UTF-16LE"`) {
		t.Fatalf("want UTF-8 (forced) and UTF-16LE (BOM), got %s", got)
	}
}

func TestRunUnassigned(t *testing.T) {
	withChartWidth(t, 40)
	// U+0378 is unassigned in the BMP.
	input := "A\u0378"
	var out bytes.Buffer
	code := run([]string{"--json"}, strings.NewReader(input), &out)
	if code != 0 {
		t.Fatalf("exit %d", code)
	}
	got := out.String()
	if !strings.Contains(got, `"assigned":1`) || !strings.Contains(got, `"unassigned":1`) || !strings.Contains(got, `"chars":2`) {
		t.Fatalf("want assigned=1 unassigned=1 chars=2, got %s", got)
	}

	out.Reset()
	code = run([]string{}, strings.NewReader(input), &out)
	if code != 0 {
		t.Fatalf("exit %d", code)
	}
	tabular := out.String()
	if !strings.Contains(tabular, "Assigned: 1/2\n") {
		t.Fatalf("want Assigned 1/2, got %s", tabular)
	}
	if !strings.Contains(tabular, "Unassigned: 1\n") {
		t.Fatalf("want Unassigned 1, got %s", tabular)
	}
}

func TestRunC1ControlName(t *testing.T) {
	withChartWidth(t, 40)
	var out bytes.Buffer
	code := run([]string{"--json"}, strings.NewReader("\u0085"), &out)
	if code != 0 {
		t.Fatalf("exit %d", code)
	}
	got := out.String()
	if !strings.Contains(got, `"name":"NEXT LINE"`) {
		t.Fatalf("want C1 Name_Alias NEXT LINE, got %s", got)
	}
}

func TestRunEncodingFlagInvalid(t *testing.T) {
	var out bytes.Buffer
	code := run([]string{"--encoding=latin1"}, strings.NewReader("a"), &out)
	if code != 1 {
		t.Fatalf("exit %d want 1", code)
	}
	if out.Len() != 0 {
		t.Fatalf("stdout should be empty on error, got %q", out.String())
	}
}

func TestRunEncodingFlagAmbiguous(t *testing.T) {
	var out bytes.Buffer
	code := run([]string{"--encoding=utf-16"}, strings.NewReader("a"), &out)
	if code != 1 {
		t.Fatalf("exit %d want 1", code)
	}
}

func TestRunMultiFileEncodings(t *testing.T) {
	withChartWidth(t, 40)
	dir := t.TempDir()
	utf8Path := filepath.Join(dir, "a.txt")
	utf16Path := filepath.Join(dir, "b.txt")
	if err := os.WriteFile(utf8Path, []byte("A"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(utf16Path, utf16LEWithBOM('B'), 0o644); err != nil {
		t.Fatal(err)
	}

	var out bytes.Buffer
	code := run([]string{"--details", utf8Path, utf16Path}, strings.NewReader(""), &out)
	if code != 0 {
		t.Fatalf("exit %d", code)
	}
	got := out.String()
	if !strings.Contains(got, utf8Path+"\nEncoding: UTF-8\n") {
		t.Fatalf("missing UTF-8 source header:\n%s", got)
	}
	if !strings.Contains(got, utf16Path+"\nEncoding: UTF-16LE\n") {
		t.Fatalf("missing UTF-16LE source header:\n%s", got)
	}
	if !strings.Contains(got, "Encoding:\n  "+utf8Path+": UTF-8\n  "+utf16Path+": UTF-16LE\n") {
		t.Fatalf("missing aggregate encoding map:\n%s", got)
	}

	out.Reset()
	code = run([]string{"--json", utf8Path, utf16Path}, strings.NewReader(""), &out)
	if code != 0 {
		t.Fatalf("exit %d", code)
	}
	gotJSON := out.String()
	if !strings.Contains(gotJSON, `"encodings":`) {
		t.Fatalf("want encodings map, got %s", gotJSON)
	}
	if !strings.Contains(gotJSON, `"UTF-8"`) || !strings.Contains(gotJSON, `"UTF-16LE"`) {
		t.Fatalf("want both encodings, got %s", gotJSON)
	}
	if strings.Contains(gotJSON, `"encoding":`) {
		t.Fatalf("unanimous encoding key should be absent, got %s", gotJSON)
	}
}

func TestRunEmojiClasses(t *testing.T) {
	withChartWidth(t, 40)
	var out bytes.Buffer
	// ASCII keycap bases must not leak into the emoji report.
	code := run([]string{"--json"}, strings.NewReader("01#*"), &out)
	if code != 0 {
		t.Fatalf("exit %d", code)
	}
	got := out.String()
	if strings.Contains(got, `"emoji"`) {
		t.Fatalf("keycap bases should omit emoji map, got %s", got)
	}

	out.Reset()
	// Person (Standalone) + Fitzpatrick (Composed).
	code = run([]string{"--json"}, strings.NewReader("\U0001F9D1\U0001F3FB"), &out)
	if code != 0 {
		t.Fatalf("exit %d", code)
	}
	got = out.String()
	if !strings.Contains(got, `"Standalone":1`) || !strings.Contains(got, `"Composed":1`) {
		t.Fatalf("want Standalone:1 and Composed:1, got %s", got)
	}
	if strings.Contains(got, `"Extended_Pictographic"`) || strings.Contains(got, `"Emoji_Presentation"`) {
		t.Fatalf("pictographic/presentation should not re-count, got %s", got)
	}

	out.Reset()
	// ZWJ alone → stray Components.
	code = run([]string{"--json"}, strings.NewReader("A\u200D"), &out)
	if code != 0 {
		t.Fatalf("exit %d", code)
	}
	got = out.String()
	if !strings.Contains(got, `"Components":1`) {
		t.Fatalf("want Components:1 for ZWJ, got %s", got)
	}

	out.Reset()
	// © is Emoji in UCD but text-default; must not count as Standalone.
	code = run([]string{"--json"}, strings.NewReader("©🤓"), &out)
	if code != 0 {
		t.Fatalf("exit %d", code)
	}
	got = out.String()
	if !strings.Contains(got, `"Standalone":1`) {
		t.Fatalf("want only the presentation emoji as Standalone, got %s", got)
	}
}
