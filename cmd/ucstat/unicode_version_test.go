/***********************************************************************
 SPDX-License-Identifier: MIT
 SPDX-FileCopyrightText: © 2026 Warren Young <https://tangentsoft.com/ucstat>
***********************************************************************/

package main

import (
	"fmt"
	"strings"
	"testing"

	"ucstat/internal/age"
	"ucstat/internal/binprop"
	"ucstat/internal/bidi"
	"ucstat/internal/block"
	"ucstat/internal/category"
	"ucstat/internal/eaw"
	"ucstat/internal/emoji"
	"ucstat/internal/name"
	"ucstat/internal/norm"
	"ucstat/internal/numeric"
	"ucstat/internal/script"
)

// TestUnicodeVersionsAgree fails when generated UCD packages disagree on
// UnicodeVersion (e.g. after a partial fossil clean / refresh). --version
// reports age.UnicodeVersion, so every package must match that edition.
func TestUnicodeVersionsAgree(t *testing.T) {
	pkgs := []struct {
		name string
		ver  string
	}{
		{"age", age.UnicodeVersion},
		{"name", name.UnicodeVersion},
		{"category", category.UnicodeVersion},
		{"block", block.UnicodeVersion},
		{"script", script.UnicodeVersion},
		{"norm", norm.UnicodeVersion},
		{"eaw", eaw.UnicodeVersion},
		{"bidi", bidi.UnicodeVersion},
		{"numeric", numeric.UnicodeVersion},
		{"emoji", emoji.UnicodeVersion},
		{"binprop", binprop.UnicodeVersion},
	}
	canon := pkgs[0].ver
	var bad []string
	for _, p := range pkgs[1:] {
		if p.ver != canon {
			bad = append(bad, fmt.Sprintf("%s=%q", p.name, p.ver))
		}
	}
	if len(bad) > 0 {
		t.Fatalf("UnicodeVersion mismatch (want age=%q): %s", canon, strings.Join(bad, ", "))
	}
}
