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
	var out bytes.Buffer
	code := run([]string{}, strings.NewReader("é"), &out)
	if code != 0 {
		t.Fatalf("exit %d", code)
	}
	want := "U+00E9 'é'\n   Age: 1.1\n  Name: LATIN SMALL LETTER E WITH ACUTE\n\nMaximum age: 1.1\n   Assigned: 1/1\n"
	if out.String() != want {
		t.Fatalf("tabular detail:\n got %q\nwant %q", out.String(), want)
	}

	out.Reset()
	code = run([]string{"--json"}, strings.NewReader("é"), &out)
	if code != 0 {
		t.Fatalf("exit %d", code)
	}
	wantJSON := `{"chars":[{"cp":"U+00E9","char":"é","age":"1.1","name":"LATIN SMALL LETTER E WITH ACUTE"}],"age":"1.1","assigned":1}` + "\n"
	if out.String() != wantJSON {
		t.Fatalf("json detail:\n got %q\nwant %q", out.String(), wantJSON)
	}
}

func TestRunOneRuneASCII(t *testing.T) {
	var out bytes.Buffer
	code := run([]string{}, strings.NewReader("A"), &out)
	if code != 0 {
		t.Fatalf("exit %d", code)
	}
	want := "U+0041 'A'\n   Age: ASCII\n  Name: LATIN CAPITAL LETTER A\n\nMaximum age: ASCII\n   Assigned: 1/1\n"
	if out.String() != want {
		t.Fatalf("tabular ASCII detail:\n got %q\nwant %q", out.String(), want)
	}
}

func TestRunAggregate(t *testing.T) {
	var out bytes.Buffer
	code := run([]string{}, strings.NewReader("A€"), &out)
	if code != 0 {
		t.Fatalf("exit %d", code)
	}
	want := "Maximum age: 2.1\n   Assigned: 2/2\n"
	if out.String() != want {
		t.Fatalf("tabular aggregate:\n got %q\nwant %q", out.String(), want)
	}

	out.Reset()
	code = run([]string{"--json"}, strings.NewReader("A€"), &out)
	if code != 0 {
		t.Fatalf("exit %d", code)
	}
	wantJSON := `{"age":"2.1","assigned":2,"chars":2}` + "\n"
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
	wantJSON := `{"age":"ASCII","assigned":2,"chars":2}` + "\n"
	if out.String() != wantJSON {
		t.Fatalf("json ASCII aggregate:\n got %q\nwant %q", out.String(), wantJSON)
	}
}

func TestRunDetailsFlag(t *testing.T) {
	var out bytes.Buffer
	code := run([]string{"--details"}, strings.NewReader("Aé"), &out)
	if code != 0 {
		t.Fatalf("exit %d", code)
	}
	want := "U+0041 'A'\n   Age: ASCII\n  Name: LATIN CAPITAL LETTER A\n\nU+00E9 'é'\n   Age: 1.1\n  Name: LATIN SMALL LETTER E WITH ACUTE\n\nMaximum age: 1.1\n   Assigned: 2/2\n"
	if out.String() != want {
		t.Fatalf("tabular --details:\n got %q\nwant %q", out.String(), want)
	}

	out.Reset()
	code = run([]string{"--details", "--json"}, strings.NewReader("Aé"), &out)
	if code != 0 {
		t.Fatalf("exit %d", code)
	}
	wantJSON := `{"chars":[{"cp":"U+0041","char":"A","age":"ASCII","name":"LATIN CAPITAL LETTER A"},{"cp":"U+00E9","char":"é","age":"1.1","name":"LATIN SMALL LETTER E WITH ACUTE"}],"age":"1.1","assigned":2}` + "\n"
	if out.String() != wantJSON {
		t.Fatalf("json --details:\n got %q\nwant %q", out.String(), wantJSON)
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
	want := "U+00E9 'é'\n   Age: 1.1\n  Name: LATIN SMALL LETTER E WITH ACUTE\n\nMaximum age: 1.1\n   Assigned: 1/1\n"
	if out.String() != want {
		t.Fatalf("file detail:\n got %q\nwant %q", out.String(), want)
	}
}
