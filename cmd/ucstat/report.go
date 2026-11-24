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
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"ucstat/internal/age"
	"ucstat/internal/category"
	"ucstat/internal/name"
	"ucstat/internal/script"
)

// outputColumns is the usable terminal width for tabular charts.
// Tests may override it; production uses stdoutColumns.
var outputColumns = stdoutColumns

// charRecord is one decoded character in detail mode.
type charRecord struct {
	CP       string `json:"cp"`
	Char     string `json:"char,omitempty"`
	Age      string `json:"age,omitempty"`
	Name     string `json:"name,omitempty"`
	Category string `json:"category,omitempty"`
	Script   string `json:"script,omitempty"`
}

// detailResult is the JSON/tabular payload for per-character output,
// including the same aggregate fields shown in aggregate mode.
// Total character count is len(Chars); assigned == len(Chars) means
// no unassigned code points.
type detailResult struct {
	Chars      []charRecord   `json:"chars"`
	Age        string         `json:"age,omitempty"`
	Assigned   *int           `json:"assigned,omitempty"`
	Categories map[string]int `json:"categories,omitempty"`
	Scripts    map[string]int `json:"scripts,omitempty"`
}

// aggregateResult is the JSON/tabular payload for summary output.
// Chars is the total decoded character count; assigned == chars means
// no unassigned code points. Empty input is {"chars":0}.
type aggregateResult struct {
	Age        string         `json:"age,omitempty"`
	Assigned   *int           `json:"assigned,omitempty"`
	Chars      *int           `json:"chars,omitempty"`
	Categories map[string]int `json:"categories,omitempty"`
	Scripts    map[string]int `json:"scripts,omitempty"`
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

func observeCategories(runes []rune) map[string]int {
	var h category.Hist
	for _, r := range runes {
		h.Observe(r)
	}
	return h.Map()
}

func observeScripts(runes []rune) map[string]int {
	var h script.Hist
	for _, r := range runes {
		h.Observe(r)
	}
	return h.Map()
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
		if n, ok := name.Name(r); ok {
			rec.Name = n
		}
		if cat, ok := category.Category(r); ok {
			rec.Category = cat
		}
		if sc, ok := script.Script(r); ok {
			rec.Script = sc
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
	out.Categories = observeCategories(runes)
	out.Scripts = observeScripts(runes)
	return out
}

func buildAggregate(runes []rune, m *age.Max) aggregateResult {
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
	out.Categories = observeCategories(runes)
	out.Scripts = observeScripts(runes)
	return out
}

func labelWidth(labels ...string) int {
	w := 0
	for _, l := range labels {
		if n := len(l); n > w {
			w = n
		}
	}
	return w
}

// writeLabeled writes "label: value" with label right-padded/left-spaced
// to width so colons align across consecutive lines.
func writeLabeled(w io.Writer, prefix string, width int, label, value string) error {
	_, err := fmt.Fprintf(w, "%s%*s: %s\n", prefix, width, label, value)
	return err
}

func writeDetailTabular(w io.Writer, d detailResult) error {
	propWidth := labelWidth("Age", "Name", "Category", "Script")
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
		ageVal := c.Age
		if ageVal == "" {
			ageVal = "<unassigned>"
		}
		if err := writeLabeled(w, "  ", propWidth, "Age", ageVal); err != nil {
			return err
		}
		// Omit when still unnamed (private-use, surrogates, reserved, …).
		if c.Name != "" {
			if err := writeLabeled(w, "  ", propWidth, "Name", c.Name); err != nil {
				return err
			}
		}
		if c.Category != "" {
			if err := writeLabeled(w, "  ", propWidth, "Category", category.Label(c.Category)); err != nil {
				return err
			}
		}
		if c.Script != "" {
			if err := writeLabeled(w, "  ", propWidth, "Script", script.Label(c.Script)); err != nil {
				return err
			}
		}
	}
	total := len(d.Chars)
	a := aggregateResult{
		Age:        d.Age,
		Assigned:   d.Assigned,
		Categories: d.Categories,
		Scripts:    d.Scripts,
	}
	if total > 0 {
		a.Chars = &total
	}
	if a.Age == "" && a.Assigned == nil && len(a.Categories) == 0 && len(a.Scripts) == 0 {
		return nil
	}
	if total > 0 {
		if _, err := fmt.Fprintln(w); err != nil {
			return err
		}
	}
	return writeAggregateTabular(w, a)
}

type histRow struct {
	short, long string
	count       int
}

func writeNamedHistogram(w io.Writer, title string, rows []histRow) error {
	if len(rows) == 0 {
		return nil
	}
	shortW, longW, maxCount := 0, 0, 0
	for _, r := range rows {
		if n := len(r.short); n > shortW {
			shortW = n
		}
		if n := len(r.long); n > longW {
			longW = n
		}
		if r.count > maxCount {
			maxCount = r.count
		}
	}
	// Leader: "  short  long  " then bar then "  NNN"
	countW := len(strconv.Itoa(maxCount))
	leaderW := 2 + shortW + 2 + longW + 2
	if longW == 0 {
		leaderW = 2 + shortW + 2
	}
	barMax := outputColumns() - leaderW - 2 - countW
	if barMax < 1 {
		barMax = 1
	}
	if _, err := fmt.Fprintln(w, title); err != nil {
		return err
	}
	for _, r := range rows {
		bar := horizontalBar(r.count, maxCount, barMax)
		if r.long != "" {
			if _, err := fmt.Fprintf(w, "  %-*s  %-*s  %s  %d\n", shortW, r.short, longW, r.long, bar, r.count); err != nil {
				return err
			}
			continue
		}
		if _, err := fmt.Fprintf(w, "  %-*s  %s  %d\n", shortW, r.short, bar, r.count); err != nil {
			return err
		}
	}
	return nil
}

func writeCategoryHistogram(w io.Writer, cats map[string]int) error {
	if len(cats) == 0 {
		return nil
	}
	entries := category.SortedEntries(cats)
	rows := make([]histRow, 0, len(entries))
	for _, e := range entries {
		long, _ := category.Name(e.Category)
		rows = append(rows, histRow{short: e.Category, long: long, count: e.Count})
	}
	return writeNamedHistogram(w, "Categories:", rows)
}

func writeScriptHistogram(w io.Writer, scripts map[string]int) error {
	if len(scripts) == 0 {
		return nil
	}
	entries := script.SortedEntries(scripts)
	rows := make([]histRow, 0, len(entries))
	for _, e := range entries {
		long, _ := script.Name(e.Script)
		rows = append(rows, histRow{short: e.Script, long: long, count: e.Count})
	}
	return writeNamedHistogram(w, "Scripts:", rows)
}

// horizontalBar returns a left-aligned bar of full-block characters scaled
// so maxCount maps to width columns. Non-zero counts get at least one block.
func horizontalBar(count, maxCount, width int) string {
	if width <= 0 || maxCount <= 0 || count <= 0 {
		return ""
	}
	n := (count*width + maxCount/2) / maxCount
	if n < 1 {
		n = 1
	}
	if n > width {
		n = width
	}
	return strings.Repeat("█", n)
}

func writeAggregateTabular(w io.Writer, a aggregateResult) error {
	var labels []string
	if a.Age != "" {
		labels = append(labels, "Maximum age")
	}
	if a.Assigned != nil && a.Chars != nil {
		labels = append(labels, "Assigned")
	}
	width := labelWidth(labels...)
	if a.Age != "" {
		if err := writeLabeled(w, "", width, "Maximum age", a.Age); err != nil {
			return err
		}
	}
	if a.Assigned != nil && a.Chars != nil {
		if err := writeLabeled(w, "", width, "Assigned", fmt.Sprintf("%d/%d", *a.Assigned, *a.Chars)); err != nil {
			return err
		}
	}
	wroteBody := a.Age != "" || (a.Assigned != nil && a.Chars != nil)
	if len(a.Categories) > 0 {
		if wroteBody {
			if _, err := fmt.Fprintln(w); err != nil {
				return err
			}
		}
		if err := writeCategoryHistogram(w, a.Categories); err != nil {
			return err
		}
		wroteBody = true
	}
	if len(a.Scripts) > 0 {
		if wroteBody {
			if _, err := fmt.Fprintln(w); err != nil {
				return err
			}
		}
		if err := writeScriptHistogram(w, a.Scripts); err != nil {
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
