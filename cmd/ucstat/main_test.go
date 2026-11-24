/***********************************************************************
 SPDX-License-Identifier: MIT
 SPDX-FileCopyrightText: © 2026 Warren Young <https://tangentsoft.com/ucstat>
***********************************************************************/

package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Fixed width so category/script bar charts are deterministic in tests.
// Category leader for "Ll  Lowercase_Letter  " is 2+2+2+16+2=24; count tip
// "  1" is 3 → barMax = 40-24-3 = 13 when long names are present.
// Script leader for "Latn  Latin  " is 2+4+2+5+2=15 → barMax = 40-15-3 = 22;
// with Common (6) as longest, leader 16 → barMax = 21.
func withChartWidth(t *testing.T, cols int) {
	t.Helper()
	prev := outputColumns
	outputColumns = func() int { return cols }
	t.Cleanup(func() { outputColumns = prev })
}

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
	catBar := strings.Repeat("█", 13)
	scriptBar := strings.Repeat("█", 22)
	want := "U+00E9 'é'\n       Age: 1.1\n      Name: LATIN SMALL LETTER E WITH ACUTE\n  Category: Lowercase_Letter (Ll)\n    Script: Latin (Latn)\n\nMaximum age: 1.1\n   Assigned: 1/1\n\nCategories:\n  Ll  Lowercase_Letter  " + catBar + "  1\n\nScripts:\n  Latn  Latin  " + scriptBar + "  1\n"
	if out.String() != want {
		t.Fatalf("tabular detail:\n got %q\nwant %q", out.String(), want)
	}

	out.Reset()
	code = run([]string{"--json"}, strings.NewReader("é"), &out)
	if code != 0 {
		t.Fatalf("exit %d", code)
	}
	wantJSON := `{"chars":[{"cp":"U+00E9","char":"é","age":"1.1","name":"LATIN SMALL LETTER E WITH ACUTE","category":"Ll","script":"Latn"}],"age":"1.1","assigned":1,"categories":{"Ll":1},"scripts":{"Latn":1}}` + "\n"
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
	catBar := strings.Repeat("█", 13)
	scriptBar := strings.Repeat("█", 22)
	want := "U+0041 'A'\n       Age: ASCII\n      Name: LATIN CAPITAL LETTER A\n  Category: Uppercase_Letter (Lu)\n    Script: Latin (Latn)\n\nMaximum age: ASCII\n   Assigned: 1/1\n\nCategories:\n  Lu  Uppercase_Letter  " + catBar + "  1\n\nScripts:\n  Latn  Latin  " + scriptBar + "  1\n"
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
	catBar := strings.Repeat("█", 13)
	scriptBar := strings.Repeat("█", 21)
	want := "Maximum age: 2.1\n   Assigned: 2/2\n\nCategories:\n  Lu  Uppercase_Letter  " + catBar + "  1\n  Sc  Currency_Symbol   " + catBar + "  1\n\nScripts:\n  Latn  Latin   " + scriptBar + "  1\n  Zyyy  Common  " + scriptBar + "  1\n"
	if out.String() != want {
		t.Fatalf("tabular aggregate:\n got %q\nwant %q", out.String(), want)
	}

	out.Reset()
	code = run([]string{"--json"}, strings.NewReader("A€"), &out)
	if code != 0 {
		t.Fatalf("exit %d", code)
	}
	wantJSON := `{"age":"2.1","assigned":2,"chars":2,"categories":{"Lu":1,"Sc":1},"scripts":{"Latn":1,"Zyyy":1}}` + "\n"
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
	wantJSON := `{"age":"ASCII","assigned":2,"chars":2,"categories":{"Ll":1,"Lu":1},"scripts":{"Latn":2}}` + "\n"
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
	catBar := strings.Repeat("█", 13)
	scriptBar := strings.Repeat("█", 22)
	want := "U+0041 'A'\n       Age: ASCII\n      Name: LATIN CAPITAL LETTER A\n  Category: Uppercase_Letter (Lu)\n    Script: Latin (Latn)\n\nU+00E9 'é'\n       Age: 1.1\n      Name: LATIN SMALL LETTER E WITH ACUTE\n  Category: Lowercase_Letter (Ll)\n    Script: Latin (Latn)\n\nMaximum age: 1.1\n   Assigned: 2/2\n\nCategories:\n  Ll  Lowercase_Letter  " + catBar + "  1\n  Lu  Uppercase_Letter  " + catBar + "  1\n\nScripts:\n  Latn  Latin  " + scriptBar + "  2\n"
	if out.String() != want {
		t.Fatalf("tabular --details:\n got %q\nwant %q", out.String(), want)
	}

	out.Reset()
	code = run([]string{"--details", "--json"}, strings.NewReader("Aé"), &out)
	if code != 0 {
		t.Fatalf("exit %d", code)
	}
	wantJSON := `{"chars":[{"cp":"U+0041","char":"A","age":"ASCII","name":"LATIN CAPITAL LETTER A","category":"Lu","script":"Latn"},{"cp":"U+00E9","char":"é","age":"1.1","name":"LATIN SMALL LETTER E WITH ACUTE","category":"Ll","script":"Latn"}],"age":"1.1","assigned":2,"categories":{"Ll":1,"Lu":1},"scripts":{"Latn":2}}` + "\n"
	if out.String() != wantJSON {
		t.Fatalf("json --details:\n got %q\nwant %q", out.String(), wantJSON)
	}
}

func TestRunCategoryBarsScaled(t *testing.T) {
	withChartWidth(t, 40)
	// AAAAa → Lu:4 Ll:1; max bar 13; Ll gets round(1*13/4)=3
	// Scripts: all Latn → single bar of 22
	var out bytes.Buffer
	code := run([]string{}, strings.NewReader("AAAAa"), &out)
	if code != 0 {
		t.Fatalf("exit %d", code)
	}
	lu := strings.Repeat("█", 13)
	ll := strings.Repeat("█", 3)
	scriptBar := strings.Repeat("█", 22)
	want := "Maximum age: ASCII\n   Assigned: 5/5\n\nCategories:\n  Lu  Uppercase_Letter  " + lu + "  4\n  Ll  Lowercase_Letter  " + ll + "  1\n\nScripts:\n  Latn  Latin  " + scriptBar + "  5\n"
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
	catBar := strings.Repeat("█", 13)
	scriptBar := strings.Repeat("█", 22)
	want := "U+00E9 'é'\n       Age: 1.1\n      Name: LATIN SMALL LETTER E WITH ACUTE\n  Category: Lowercase_Letter (Ll)\n    Script: Latin (Latn)\n\nMaximum age: 1.1\n   Assigned: 1/1\n\nCategories:\n  Ll  Lowercase_Letter  " + catBar + "  1\n\nScripts:\n  Latn  Latin  " + scriptBar + "  1\n"
	if out.String() != want {
		t.Fatalf("file detail:\n got %q\nwant %q", out.String(), want)
	}
}
