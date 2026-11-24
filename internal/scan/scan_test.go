/***********************************************************************
 SPDX-License-Identifier: MIT
 SPDX-FileCopyrightText: © 2026 Warren Young <https://tangentsoft.com/ucstat>
***********************************************************************/

package scan

import (
	"bytes"
	"encoding/binary"
	"strings"
	"testing"
)

func collectRunes(t *testing.T, data []byte) (enc string, got []rune) {
	t.Helper()
	return collectRunesEnc(t, data, "")
}

func collectRunesEnc(t *testing.T, data []byte, encoding string) (enc string, got []rune) {
	t.Helper()
	enc, _, got = collectRunesEncMismatch(t, data, encoding)
	return enc, got
}

func collectRunesEncMismatch(t *testing.T, data []byte, encoding string) (enc, mismatch string, got []rune) {
	t.Helper()
	enc, mismatch, err := Reader(bytes.NewReader(data), "t", encoding, func(r rune) error {
		got = append(got, r)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return enc, mismatch, got
}

func TestNormalizeEncoding(t *testing.T) {
	cases := []struct {
		in, want string
	}{
		{"", ""},
		{"utf-8", UTF8},
		{"UTF8", UTF8},
		{"utf-32le", UTF32LE},
		{"UTF32LE", UTF32LE},
		{"utf_16_be", UTF16BE},
	}
	for _, tc := range cases {
		got, err := NormalizeEncoding(tc.in)
		if err != nil {
			t.Fatalf("%q: %v", tc.in, err)
		}
		if got != tc.want {
			t.Fatalf("%q: got %q want %q", tc.in, got, tc.want)
		}
	}
	for _, bad := range []string{"utf-16", "utf-32", "latin1"} {
		if _, err := NormalizeEncoding(bad); err == nil {
			t.Fatalf("%q: expected error", bad)
		}
	}
}

func TestReaderValidUTF8(t *testing.T) {
	enc, got := collectRunes(t, []byte("A€"))
	if enc != UTF8 {
		t.Fatalf("encoding %q", enc)
	}
	if string(got) != "A€" {
		t.Fatalf("got %q", string(got))
	}
}

func TestReaderUTF8BOM(t *testing.T) {
	data := append([]byte{0xEF, 0xBB, 0xBF}, []byte("é")...)
	enc, got := collectRunes(t, data)
	if enc != UTF8 {
		t.Fatalf("encoding %q", enc)
	}
	if string(got) != "é" {
		t.Fatalf("got %q (BOM must be stripped)", string(got))
	}
}

func TestReaderUTF16LE(t *testing.T) {
	// BOM + 'A' + '€' (U+20AC as BMP)
	var buf bytes.Buffer
	_ = binary.Write(&buf, binary.LittleEndian, uint16(0xFEFF))
	_ = binary.Write(&buf, binary.LittleEndian, uint16('A'))
	_ = binary.Write(&buf, binary.LittleEndian, uint16(0x20AC))
	enc, got := collectRunes(t, buf.Bytes())
	if enc != UTF16LE {
		t.Fatalf("encoding %q", enc)
	}
	if string(got) != "A€" {
		t.Fatalf("got %q", string(got))
	}
}

func TestReaderUTF16BE(t *testing.T) {
	var buf bytes.Buffer
	_ = binary.Write(&buf, binary.BigEndian, uint16(0xFEFF))
	_ = binary.Write(&buf, binary.BigEndian, uint16('B'))
	enc, got := collectRunes(t, buf.Bytes())
	if enc != UTF16BE {
		t.Fatalf("encoding %q", enc)
	}
	if string(got) != "B" {
		t.Fatalf("got %q", string(got))
	}
}

func TestReaderUTF16LESurrogatePair(t *testing.T) {
	// U+1F600 😀 → D83D DE00
	var buf bytes.Buffer
	_ = binary.Write(&buf, binary.LittleEndian, uint16(0xFEFF))
	_ = binary.Write(&buf, binary.LittleEndian, uint16(0xD83D))
	_ = binary.Write(&buf, binary.LittleEndian, uint16(0xDE00))
	enc, got := collectRunes(t, buf.Bytes())
	if enc != UTF16LE {
		t.Fatalf("encoding %q", enc)
	}
	if len(got) != 1 || got[0] != 0x1F600 {
		t.Fatalf("got %U", got)
	}
}

func TestReaderUTF32LE(t *testing.T) {
	var buf bytes.Buffer
	_ = binary.Write(&buf, binary.LittleEndian, uint32(0x0000FEFF))
	_ = binary.Write(&buf, binary.LittleEndian, uint32('é'))
	enc, got := collectRunes(t, buf.Bytes())
	if enc != UTF32LE {
		t.Fatalf("encoding %q", enc)
	}
	if string(got) != "é" {
		t.Fatalf("got %q", string(got))
	}
}

func TestReaderUTF32BE(t *testing.T) {
	var buf bytes.Buffer
	_ = binary.Write(&buf, binary.BigEndian, uint32(0x0000FEFF))
	_ = binary.Write(&buf, binary.BigEndian, uint32(0x1F600))
	enc, got := collectRunes(t, buf.Bytes())
	if enc != UTF32BE {
		t.Fatalf("encoding %q", enc)
	}
	if len(got) != 1 || got[0] != 0x1F600 {
		t.Fatalf("got %U", got)
	}
}

func TestReaderForcedUTF32LENoBOM(t *testing.T) {
	var buf bytes.Buffer
	_ = binary.Write(&buf, binary.LittleEndian, uint32('A'))
	_ = binary.Write(&buf, binary.LittleEndian, uint32('€'))
	enc, got := collectRunesEnc(t, buf.Bytes(), "utf-32le")
	if enc != UTF32LE {
		t.Fatalf("encoding %q", enc)
	}
	if string(got) != "A€" {
		t.Fatalf("got %q", string(got))
	}
}

func TestReaderForcedUTF16LEStripsMatchingBOM(t *testing.T) {
	var buf bytes.Buffer
	_ = binary.Write(&buf, binary.LittleEndian, uint16(0xFEFF))
	_ = binary.Write(&buf, binary.LittleEndian, uint16('Z'))
	enc, mismatch, got := collectRunesEncMismatch(t, buf.Bytes(), UTF16LE)
	if enc != UTF16LE {
		t.Fatalf("encoding %q", enc)
	}
	if mismatch != "" {
		t.Fatalf("unexpected mismatch %q", mismatch)
	}
	if string(got) != "Z" {
		t.Fatalf("got %q", string(got))
	}
}

func TestReaderBOMOverridesForcedEncoding(t *testing.T) {
	var buf bytes.Buffer
	_ = binary.Write(&buf, binary.LittleEndian, uint16(0xFEFF))
	_ = binary.Write(&buf, binary.LittleEndian, uint16('Z'))
	enc, mismatch, got := collectRunesEncMismatch(t, buf.Bytes(), UTF8)
	if enc != UTF16LE {
		t.Fatalf("encoding %q want %s", enc, UTF16LE)
	}
	if mismatch != UTF8 {
		t.Fatalf("mismatch %q want %s", mismatch, UTF8)
	}
	if string(got) != "Z" {
		t.Fatalf("got %q", string(got))
	}
}

func TestReaderInvalidUTF8(t *testing.T) {
	_, _, err := Reader(strings.NewReader("\xff"), "bad.txt", "", func(rune) error { return nil })
	if err == nil {
		t.Fatal("expected error")
	}
	if !strings.Contains(err.Error(), "invalid UTF-8") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestReaderTruncatedUTF16(t *testing.T) {
	data := []byte{0xFF, 0xFE, 0x41} // BOM + one byte
	_, _, err := Reader(bytes.NewReader(data), "t", "", func(rune) error { return nil })
	if err == nil {
		t.Fatal("expected error")
	}
	if !strings.Contains(err.Error(), "truncated UTF-16") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestReaderBOMOnly(t *testing.T) {
	enc, got := collectRunes(t, []byte{0xEF, 0xBB, 0xBF})
	if enc != UTF8 {
		t.Fatalf("encoding %q", enc)
	}
	if len(got) != 0 {
		t.Fatalf("BOM-only should yield no runes, got %q", string(got))
	}
}

func TestReaderUnknownEncoding(t *testing.T) {
	_, _, err := Reader(strings.NewReader("a"), "t", "latin1", func(rune) error { return nil })
	if err == nil {
		t.Fatal("expected error")
	}
	if !strings.Contains(err.Error(), "unknown encoding") {
		t.Fatalf("unexpected error: %v", err)
	}
}
