/***********************************************************************
 SPDX-License-Identifier: MIT
 SPDX-FileCopyrightText: © 2026 Warren Young <https://tangentsoft.com/ucstat>
***********************************************************************/

package scan

import (
	"strings"
	"testing"
)

func TestReaderValid(t *testing.T) {
	var got []rune
	err := Reader(strings.NewReader("A€"), "t", func(r rune) error {
		got = append(got, r)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "A€" {
		t.Fatalf("got %q", string(got))
	}
}

func TestReaderInvalidUTF8(t *testing.T) {
	err := Reader(strings.NewReader("\xff"), "bad.txt", func(rune) error { return nil })
	if err == nil {
		t.Fatal("expected error")
	}
	if !strings.Contains(err.Error(), "invalid UTF-8") {
		t.Fatalf("unexpected error: %v", err)
	}
}
