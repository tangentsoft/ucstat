/***********************************************************************
 SPDX-License-Identifier: MIT
 SPDX-FileCopyrightText: © 2026 Warren Young <https://tangentsoft.com/ucstat>
***********************************************************************/

package main

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
)

func withChartWidth(t *testing.T, cols int) {
	t.Helper()
	prev := outputColumns
	outputColumns = func() int { return cols }
	t.Cleanup(func() { outputColumns = prev })
}

func bar(n int) string { return strings.Repeat("█", n) }

func TestHorizontalBar(t *testing.T) {
	cases := []struct {
		count, max, width int
		want              string
	}{
		{0, 10, 10, ""},
		{10, 10, 10, strings.Repeat("█", 10)},
		{5, 10, 10, strings.Repeat("█", 5)},
		{1, 10, 10, "█"},
		{1, 100, 10, "█"}, // rounds down but non-zero → at least one
		{3, 3, 4, strings.Repeat("█", 4)},
	}
	for _, tc := range cases {
		got := horizontalBar(tc.count, tc.max, tc.width)
		if got != tc.want {
			t.Errorf("horizontalBar(%d,%d,%d)=%q want %q", tc.count, tc.max, tc.width, got, tc.want)
		}
	}
}

func TestWriteAggregateTabularAssignedFormats(t *testing.T) {
	withChartWidth(t, 40)
	two := 2
	one := 1
	var out bytes.Buffer
	a := aggregateResult{
		Encoding:   "UTF-8",
		Age:        "ASCII",
		Assigned:   &one,
		Unassigned: &one,
		Chars:      &two,
	}
	if err := writeAggregateTabular(&out, a); err != nil {
		t.Fatal(err)
	}
	got := out.String()
	if !strings.Contains(got, "Assigned: 1/2\n") {
		t.Fatalf("want Assigned 1/2, got %q", got)
	}
	if !strings.Contains(got, "Unassigned: 1\n") {
		t.Fatalf("want Unassigned 1, got %q", got)
	}

	out.Reset()
	all := 2
	zero := 0
	a = aggregateResult{
		Encoding:   "UTF-8",
		Age:        "ASCII",
		Assigned:   &all,
		Unassigned: &zero,
		Chars:      &all,
	}
	if err := writeAggregateTabular(&out, a); err != nil {
		t.Fatal(err)
	}
	got = out.String()
	if !strings.Contains(got, "Assigned: 2 (all)\n") {
		t.Fatalf("want Assigned N (all), got %q", got)
	}
	if strings.Contains(got, "Unassigned:") {
		t.Fatalf("zero unassigned should omit line, got %q", got)
	}
}

func TestWriteAggregateTabularHistogramBars(t *testing.T) {
	withChartWidth(t, 40)
	// Fixture maps only — no UCD observation. Lu:4 Ll:1 → bars 13 and 3.
	var out bytes.Buffer
	a := aggregateResult{
		Categories: map[string]int{"Lu": 4, "Ll": 1},
	}
	if err := writeAggregateTabular(&out, a); err != nil {
		t.Fatal(err)
	}
	got := out.String()
	lu := bar(13)
	ll := bar(3)
	wantFrag := "Categories:\n  Lu  Uppercase_Letter  " + lu + "  4\n  Ll  Lowercase_Letter  " + ll + "  1\n"
	if !strings.Contains(got, wantFrag) {
		t.Fatalf("scaled category bars:\n got %q\nwant fragment %q", got, wantFrag)
	}
}

func TestWriteAggregateTabularEncodingMap(t *testing.T) {
	withChartWidth(t, 40)
	var out bytes.Buffer
	a := aggregateResult{
		Encodings: map[string]string{
			"b.txt": "UTF-16LE",
			"a.txt": "UTF-8",
		},
	}
	if err := writeAggregateTabular(&out, a); err != nil {
		t.Fatal(err)
	}
	got := out.String()
	want := "Encoding:\n  a.txt: UTF-8\n  b.txt: UTF-16LE\n"
	if !strings.Contains(got, want) {
		t.Fatalf("encoding map sorted by path:\n got %q\nwant fragment %q", got, want)
	}
}

func TestWriteDetailTabularCharLabels(t *testing.T) {
	withChartWidth(t, 40)
	var out bytes.Buffer
	d := detailResult{
		Chars: []charRecord{{
			CP:       "U+0041",
			Char:     "A",
			Age:      "ASCII",
			Name:     "LATIN CAPITAL LETTER A",
			Category: "Lu",
			Block:    "ASCII",
			Script:   "Latn",
			EAW:      "Na",
			Bidi:     "L",
			Numeric:  "None",
			NFCQC:    "Y",
			NFDQC:    "Y",
			NFKCQC:   "Y",
			NFKDQC:   "Y",
		}},
		groups: []detailGroup{{
			name:     "-",
			encoding: "UTF-8",
			chars: []charRecord{{
				CP:       "U+0041",
				Char:     "A",
				Age:      "ASCII",
				Name:     "LATIN CAPITAL LETTER A",
				Category: "Lu",
				Block:    "ASCII",
				Script:   "Latn",
				EAW:      "Na",
				Bidi:     "L",
				Numeric:  "None",
				NFCQC:    "Y",
				NFDQC:    "Y",
				NFKCQC:   "Y",
				NFKDQC:   "Y",
			}},
		}},
		Encoding: "UTF-8",
		Age:      "ASCII",
	}
	if err := writeDetailTabular(&out, d); err != nil {
		t.Fatal(err)
	}
	got := out.String()
	if !strings.Contains(got, "Encoding: UTF-8\n") {
		t.Fatalf("missing per-source encoding: %q", got)
	}
	if !strings.Contains(got, "U+0041 'A'\n") {
		t.Fatalf("missing char header: %q", got)
	}
	if !strings.Contains(got, "Category: Uppercase_Letter (Lu)\n") {
		t.Fatalf("want long category label, got %q", got)
	}
	if !strings.Contains(got, "Block: Basic_Latin (ASCII)\n") {
		t.Fatalf("want long block label, got %q", got)
	}
	if !strings.Contains(got, "Script: Latin (Latn)\n") {
		t.Fatalf("want long script label, got %q", got)
	}
	if !strings.Contains(got, "Width: Narrow (Na)\n") {
		t.Fatalf("want long width label, got %q", got)
	}
	if !strings.Contains(got, "Bidi: Left_To_Right (L)\n") {
		t.Fatalf("want long bidi label, got %q", got)
	}
}

func TestWriteDetailTabularMultiFileHeaders(t *testing.T) {
	withChartWidth(t, 40)
	rec := charRecord{CP: "U+0041", Char: "A", Age: "ASCII"}
	d := detailResult{
		Chars: []charRecord{rec, rec},
		groups: []detailGroup{
			{name: "a.txt", encoding: "UTF-8", chars: []charRecord{rec}},
			{name: "b.txt", encoding: "UTF-16LE", chars: []charRecord{rec}},
		},
		Encodings: map[string]string{"a.txt": "UTF-8", "b.txt": "UTF-16LE"},
		Age:       "ASCII",
	}
	var out bytes.Buffer
	if err := writeDetailTabular(&out, d); err != nil {
		t.Fatal(err)
	}
	got := out.String()
	if !strings.Contains(got, "a.txt\nEncoding: UTF-8\n") {
		t.Fatalf("missing a.txt header:\n%s", got)
	}
	if !strings.Contains(got, "b.txt\nEncoding: UTF-16LE\n") {
		t.Fatalf("missing b.txt header:\n%s", got)
	}
}

func TestWriteJSONAggregateOmitempty(t *testing.T) {
	zero := 0
	var out bytes.Buffer
	if err := writeJSON(&out, aggregateResult{Chars: &zero}); err != nil {
		t.Fatal(err)
	}
	want := `{"chars":0}` + "\n"
	if out.String() != want {
		t.Fatalf("got %q want %q", out.String(), want)
	}
}

func TestWriteJSONDetailOmitempty(t *testing.T) {
	var out bytes.Buffer
	if err := writeJSON(&out, detailResult{Chars: []charRecord{}}); err != nil {
		t.Fatal(err)
	}
	want := `{"chars":[]}` + "\n"
	if out.String() != want {
		t.Fatalf("got %q want %q", out.String(), want)
	}
}

func TestWriteJSONEncodingVsEncodings(t *testing.T) {
	var out bytes.Buffer
	if err := writeJSON(&out, aggregateResult{
		Encoding: "UTF-8",
		Age:      "ASCII",
	}); err != nil {
		t.Fatal(err)
	}
	var m map[string]any
	if err := json.Unmarshal(out.Bytes(), &m); err != nil {
		t.Fatal(err)
	}
	if m["encoding"] != "UTF-8" {
		t.Fatalf("encoding=%v", m["encoding"])
	}
	if _, ok := m["encodings"]; ok {
		t.Fatalf("encodings should be omitted when Encoding set: %s", out.String())
	}

	out.Reset()
	if err := writeJSON(&out, aggregateResult{
		Encodings: map[string]string{"a": "UTF-8", "b": "UTF-16LE"},
	}); err != nil {
		t.Fatal(err)
	}
	m = nil
	if err := json.Unmarshal(out.Bytes(), &m); err != nil {
		t.Fatal(err)
	}
	if _, ok := m["encoding"]; ok {
		t.Fatalf("encoding should be omitted for mixed map: %s", out.String())
	}
	encs, ok := m["encodings"].(map[string]any)
	if !ok || encs["a"] != "UTF-8" || encs["b"] != "UTF-16LE" {
		t.Fatalf("encodings=%v", m["encodings"])
	}
}

func TestWriteJSONDetailGroupsNotExported(t *testing.T) {
	var out bytes.Buffer
	d := detailResult{
		Chars: []charRecord{{CP: "U+0041"}},
		groups: []detailGroup{
			{name: "secret", encoding: "UTF-8", chars: []charRecord{{CP: "U+0041"}}},
		},
	}
	if err := writeJSON(&out, d); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(out.String(), "secret") || strings.Contains(out.String(), "groups") {
		t.Fatalf("unexported groups must not appear in JSON: %s", out.String())
	}
}
