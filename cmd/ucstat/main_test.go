/***********************************************************************
 SPDX-License-Identifier: MIT
 SPDX-FileCopyrightText: © 2026 Warren Young <https://tangentsoft.com/ucstat>
***********************************************************************/

package main

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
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

func TestRunOneRuneSelectsDetail(t *testing.T) {
	var out bytes.Buffer
	code := run([]string{}, strings.NewReader("A"), &out)
	if code != 0 {
		t.Fatalf("exit %d", code)
	}
	got := out.String()
	if !strings.Contains(got, "U+0041") {
		t.Fatalf("one rune should print detail, got %q", got)
	}
	if !strings.Contains(got, "Maximum age:") {
		t.Fatalf("detail should still include aggregate summary, got %q", got)
	}
}

func TestRunMultiRuneSelectsAggregate(t *testing.T) {
	var out bytes.Buffer
	code := run([]string{}, strings.NewReader("AB"), &out)
	if code != 0 {
		t.Fatalf("exit %d", code)
	}
	got := out.String()
	if strings.Contains(got, "U+") {
		t.Fatalf("multi-rune default should omit detail blocks, got %q", got)
	}
	if !strings.Contains(got, "Maximum age:") {
		t.Fatalf("want aggregate summary, got %q", got)
	}
}

func TestRunDetailsFlagForcesDetail(t *testing.T) {
	var out bytes.Buffer
	code := run([]string{"--details"}, strings.NewReader("AB"), &out)
	if code != 0 {
		t.Fatalf("exit %d", code)
	}
	got := out.String()
	if !strings.Contains(got, "U+0041") || !strings.Contains(got, "U+0042") {
		t.Fatalf("--details should print both chars, got %q", got)
	}
}

func TestRunFileArg(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "in.txt")
	if err := os.WriteFile(path, []byte("A"), 0o644); err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	code := run([]string{path}, strings.NewReader(""), &out)
	if code != 0 {
		t.Fatalf("exit %d", code)
	}
	if !strings.Contains(out.String(), "U+0041") {
		t.Fatalf("file input should decode, got %q", out.String())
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

func utf32LENoBOM(runes ...rune) []byte {
	var buf bytes.Buffer
	for _, r := range runes {
		_ = binary.Write(&buf, binary.LittleEndian, uint32(r))
	}
	return buf.Bytes()
}

func jsonEncoding(t *testing.T, out string) string {
	t.Helper()
	var m map[string]any
	if err := json.Unmarshal([]byte(out), &m); err != nil {
		t.Fatalf("json: %v\n%s", err, out)
	}
	enc, _ := m["encoding"].(string)
	return enc
}

func TestRunUTF16LEBOMEncoding(t *testing.T) {
	var out bytes.Buffer
	code := run([]string{"--json"}, bytes.NewReader(utf16LEWithBOM('A')), &out)
	if code != 0 {
		t.Fatalf("exit %d", code)
	}
	if got := jsonEncoding(t, out.String()); got != "UTF-16LE" {
		t.Fatalf("encoding=%q want UTF-16LE", got)
	}
}

func TestRunEncodingFlagUTF32LE(t *testing.T) {
	var out bytes.Buffer
	code := run([]string{"--encoding=utf-32le", "--json"}, bytes.NewReader(utf32LENoBOM('A')), &out)
	if code != 0 {
		t.Fatalf("exit %d", code)
	}
	if got := jsonEncoding(t, out.String()); got != "UTF-32LE" {
		t.Fatalf("encoding=%q want UTF-32LE", got)
	}
}

func TestRunEncodingFlagBOMOverride(t *testing.T) {
	var out bytes.Buffer
	code := run([]string{"--encoding=utf-8", "--json"}, bytes.NewReader(utf16LEWithBOM('A')), &out)
	if code != 0 {
		t.Fatalf("exit %d", code)
	}
	if got := jsonEncoding(t, out.String()); got != "UTF-16LE" {
		t.Fatalf("BOM should win: encoding=%q want UTF-16LE", got)
	}
}

func TestRunEncodingFlagMultiInputBOMWins(t *testing.T) {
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
	var m map[string]any
	if err := json.Unmarshal(out.Bytes(), &m); err != nil {
		t.Fatal(err)
	}
	if _, ok := m["encoding"]; ok {
		t.Fatalf("mixed encodings should omit unanimous encoding key: %s", out.String())
	}
	encs, ok := m["encodings"].(map[string]any)
	if !ok {
		t.Fatalf("want encodings map, got %s", out.String())
	}
	if encs[utf8Path] != "UTF-8" || encs[utf16Path] != "UTF-16LE" {
		t.Fatalf("encodings=%v", encs)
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
	var m map[string]any
	if err := json.Unmarshal(out.Bytes(), &m); err != nil {
		t.Fatal(err)
	}
	if _, ok := m["encoding"]; ok {
		t.Fatalf("unanimous encoding key should be absent, got %s", out.String())
	}
	encs, ok := m["encodings"].(map[string]any)
	if !ok {
		t.Fatalf("want encodings map, got %s", out.String())
	}
	if encs[utf8Path] != "UTF-8" || encs[utf16Path] != "UTF-16LE" {
		t.Fatalf("encodings=%v", encs)
	}
}

func TestRunJSONAggregateShape(t *testing.T) {
	var out bytes.Buffer
	code := run([]string{"--json"}, strings.NewReader("AB"), &out)
	if code != 0 {
		t.Fatalf("exit %d", code)
	}
	var m map[string]any
	if err := json.Unmarshal(out.Bytes(), &m); err != nil {
		t.Fatal(err)
	}
	if _, ok := m["chars"]; !ok {
		t.Fatalf("aggregate json missing chars: %s", out.String())
	}
	if _, ok := m["categories"]; !ok {
		t.Fatalf("aggregate json missing categories wiring: %s", out.String())
	}
	// Detail payload key must be absent in aggregate mode.
	if _, ok := m["chars"].([]any); ok {
		// chars is a number for aggregate; array would mean detail.
		t.Fatalf("aggregate chars should be numeric, got %s", out.String())
	}
}

func TestRunJSONDetailShape(t *testing.T) {
	var out bytes.Buffer
	code := run([]string{"--json"}, strings.NewReader("A"), &out)
	if code != 0 {
		t.Fatalf("exit %d", code)
	}
	var m map[string]any
	if err := json.Unmarshal(out.Bytes(), &m); err != nil {
		t.Fatal(err)
	}
	chars, ok := m["chars"].([]any)
	if !ok || len(chars) != 1 {
		t.Fatalf("detail json want chars array len 1, got %s", out.String())
	}
	rec, ok := chars[0].(map[string]any)
	if !ok {
		t.Fatalf("char record not object: %s", out.String())
	}
	if rec["cp"] != "U+0041" {
		t.Fatalf("cp wiring: %v", rec["cp"])
	}
}
