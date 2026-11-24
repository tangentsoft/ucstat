/***********************************************************************
 cmd/ucstat - Structured result records and tabular/JSON renderers.

 SPDX-License-Identifier: MIT
 SPDX-FileCopyrightText: © 2026 Warren Young <https://tangentsoft.com/ucstat>
***********************************************************************/

package main

import (
	"encoding/json"
	"fmt"
	"io"
	"unicode"
	"unicode/utf8"

	"ucstat/internal/age"
)

// charRecord is one decoded character in detail mode.
type charRecord struct {
	CP   string `json:"cp"`
	Char string `json:"char,omitempty"`
	Age  string `json:"age,omitempty"`
}

// detailResult is the JSON/tabular payload for per-character output,
// including the same aggregate fields shown in aggregate mode.
// Total character count is len(Chars); assigned == len(Chars) means
// no unassigned code points.
type detailResult struct {
	Chars    []charRecord `json:"chars"`
	Age      string       `json:"age,omitempty"`
	Assigned *int         `json:"assigned,omitempty"`
}

// aggregateResult is the JSON/tabular payload for summary output.
// Chars is the total decoded character count; assigned == chars means
// no unassigned code points. Empty input is {"chars":0}.
type aggregateResult struct {
	Age      string `json:"age,omitempty"`
	Assigned *int   `json:"assigned,omitempty"`
	Chars    *int   `json:"chars,omitempty"`
}

func ageLabel(r rune) (string, bool) {
	ver, ok := age.Age(r)
	if !ok {
		return "", false
	}
	if r <= 0x7F {
		return "ASCII", true
	}
	return ver, true
}

func formatCP(r rune) string {
	return fmt.Sprintf("U+%04X", r)
}

func printableChar(r rune) string {
	if !unicode.IsPrint(r) || r == utf8.RuneError {
		return ""
	}
	return string(r)
}

func totalChars(m *age.Max) int {
	return m.Assigned() + m.Unassigned()
}

func buildDetail(runes []rune, m *age.Max) detailResult {
	chars := make([]charRecord, 0, len(runes))
	for _, r := range runes {
		rec := charRecord{
			CP:   formatCP(r),
			Char: printableChar(r),
		}
		if ver, ok := ageLabel(r); ok {
			rec.Age = ver
		}
		chars = append(chars, rec)
	}
	out := detailResult{Chars: chars}
	if totalChars(m) == 0 {
		return out
	}
	assigned := m.Assigned()
	out.Assigned = &assigned
	if ver := m.Version(); ver != "" {
		out.Age = ver
	}
	return out
}

func buildAggregate(m *age.Max) aggregateResult {
	out := aggregateResult{}
	total := totalChars(m)
	if total == 0 {
		zero := 0
		out.Chars = &zero
		return out
	}
	assigned := m.Assigned()
	out.Assigned = &assigned
	out.Chars = &total
	if ver := m.Version(); ver != "" {
		out.Age = ver
	}
	return out
}

func writeDetailTabular(w io.Writer, d detailResult) error {
	for i, c := range d.Chars {
		if i > 0 {
			if _, err := fmt.Fprintln(w); err != nil {
				return err
			}
		}
		if c.Char != "" {
			if _, err := fmt.Fprintf(w, "%s '%s'\n", c.CP, c.Char); err != nil {
				return err
			}
		} else {
			if _, err := fmt.Fprintf(w, "%s\n", c.CP); err != nil {
				return err
			}
		}
		if c.Age != "" {
			if _, err := fmt.Fprintf(w, "  Age: %s\n", c.Age); err != nil {
				return err
			}
		} else {
			if _, err := fmt.Fprintln(w, "  Age: <unassigned>"); err != nil {
				return err
			}
		}
	}
	total := len(d.Chars)
	a := aggregateResult{Age: d.Age, Assigned: d.Assigned}
	if total > 0 {
		a.Chars = &total
	}
	if a.Age == "" && a.Assigned == nil {
		return nil
	}
	if total > 0 {
		if _, err := fmt.Fprintln(w); err != nil {
			return err
		}
	}
	return writeAggregateTabular(w, a)
}

func writeAggregateTabular(w io.Writer, a aggregateResult) error {
	if a.Age != "" {
		if _, err := fmt.Fprintln(w, "Maximum age:", a.Age); err != nil {
			return err
		}
	}
	if a.Assigned != nil && a.Chars != nil {
		if _, err := fmt.Fprintf(w, "Assigned: %d/%d\n", *a.Assigned, *a.Chars); err != nil {
			return err
		}
	}
	return nil
}

func writeJSON(w io.Writer, v any) error {
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(v); err != nil {
		return err
	}
	return nil
}
