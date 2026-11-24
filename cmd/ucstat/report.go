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
	"sort"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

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

// outputColumns is the usable terminal width for tabular charts.
// Tests may override it; production uses stdoutColumns.
var outputColumns = stdoutColumns

// inputSource is one scanned stdin/file stream with its detected encoding.
type inputSource struct {
	Name     string
	Encoding string
	Runes    []rune
}

// charRecord is one decoded character in detail mode.
type charRecord struct {
	CP       string `json:"cp"`
	Char     string `json:"char,omitempty"`
	Age      string `json:"age,omitempty"`
	Name     string `json:"name,omitempty"`
	Category string `json:"category,omitempty"`
	Block    string `json:"block,omitempty"`
	Script   string   `json:"script,omitempty"`
	EAW      string   `json:"eaw,omitempty"`
	Bidi     string   `json:"bidi,omitempty"`
	Numeric  string   `json:"numeric,omitempty"`
	Emoji    []string `json:"emoji,omitempty"`
	Props    []string `json:"props,omitempty"`
	NFCQC    string   `json:"nfc_qc,omitempty"`
	NFDQC    string `json:"nfd_qc,omitempty"`
	NFKCQC   string `json:"nfkc_qc,omitempty"`
	NFKDQC   string `json:"nfkd_qc,omitempty"`
}

// detailGroup partitions detail chars by input source for tabular headers.
type detailGroup struct {
	name     string
	encoding string
	chars    []charRecord
}

// detailResult is the JSON/tabular payload for per-character output,
// including the same aggregate fields shown in aggregate mode.
// Total character count is len(Chars); assigned == len(Chars) means
// no unassigned code points.
type detailResult struct {
	Chars       []charRecord      `json:"chars"`
	Encoding    string            `json:"encoding,omitempty"`
	Encodings   map[string]string `json:"encodings,omitempty"`
	Age         string            `json:"age,omitempty"`
	Assigned    *int              `json:"assigned,omitempty"`
	Unassigned  *int              `json:"unassigned,omitempty"`
	Ages        map[string]int    `json:"ages,omitempty"`
	Categories  map[string]int    `json:"categories,omitempty"`
	Blocks      map[string]int    `json:"blocks,omitempty"`
	Scripts     map[string]int    `json:"scripts,omitempty"`
	EAW         map[string]int    `json:"eaw,omitempty"`
	Bidi        map[string]int    `json:"bidi,omitempty"`
	Numeric     map[string]int    `json:"numeric,omitempty"`
	Emoji       map[string]int    `json:"emoji,omitempty"`
	Props       map[string]int    `json:"props,omitempty"`
	Normalized  string            `json:"normalized,omitempty"`
	Norm        map[string]string `json:"norm,omitempty"`
	groups      []detailGroup
}

// aggregateResult is the JSON/tabular payload for summary output.
// Chars is the total decoded character count; assigned == chars means
// no unassigned code points. Empty input is {"chars":0}.
type aggregateResult struct {
	Encoding    string            `json:"encoding,omitempty"`
	Encodings   map[string]string `json:"encodings,omitempty"`
	Age         string            `json:"age,omitempty"`
	Assigned    *int              `json:"assigned,omitempty"`
	Unassigned  *int              `json:"unassigned,omitempty"`
	Chars       *int              `json:"chars,omitempty"`
	Ages        map[string]int    `json:"ages,omitempty"`
	Categories  map[string]int    `json:"categories,omitempty"`
	Blocks      map[string]int    `json:"blocks,omitempty"`
	Scripts     map[string]int    `json:"scripts,omitempty"`
	EAW         map[string]int    `json:"eaw,omitempty"`
	Bidi        map[string]int    `json:"bidi,omitempty"`
	Numeric     map[string]int    `json:"numeric,omitempty"`
	Emoji       map[string]int    `json:"emoji,omitempty"`
	Props       map[string]int    `json:"props,omitempty"`
	Normalized  string            `json:"normalized,omitempty"`
	Norm        map[string]string `json:"norm,omitempty"`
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

func allRunes(sources []inputSource) []rune {
	n := 0
	for _, s := range sources {
		n += len(s.Runes)
	}
	out := make([]rune, 0, n)
	for _, s := range sources {
		out = append(out, s.Runes...)
	}
	return out
}

func encodingSummary(sources []inputSource) (single string, bySource map[string]string) {
	if len(sources) == 0 {
		return "", nil
	}
	first := sources[0].Encoding
	same := true
	for _, s := range sources[1:] {
		if s.Encoding != first {
			same = false
			break
		}
	}
	if same {
		return first, nil
	}
	m := make(map[string]string, len(sources))
	for _, s := range sources {
		m[s.Name] = s.Encoding
	}
	return "", m
}

func observeCategories(runes []rune) map[string]int {
	var h category.Hist
	for _, r := range runes {
		h.Observe(r)
	}
	return h.Map()
}

func observeBlocks(runes []rune) map[string]int {
	var h block.Hist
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

func observeAges(runes []rune) map[string]int {
	var h age.Hist
	for _, r := range runes {
		h.Observe(r)
	}
	return h.Map()
}

func observeEAW(runes []rune) map[string]int {
	var h eaw.Hist
	for _, r := range runes {
		h.Observe(r)
	}
	return h.Map()
}

func observeBidi(runes []rune) map[string]int {
	var h bidi.Hist
	for _, r := range runes {
		h.Observe(r)
	}
	return h.Map()
}

func observeNumeric(runes []rune) map[string]int {
	var h numeric.Hist
	for _, r := range runes {
		h.Observe(r)
	}
	return h.Map()
}

func observeEmoji(runes []rune) map[string]int {
	var h emoji.Hist
	for _, r := range runes {
		h.Observe(r)
	}
	return h.Map()
}

func observeBinProps(runes []rune) map[string]int {
	var h binprop.Hist
	for _, r := range runes {
		h.Observe(r)
	}
	return h.Map()
}

func observeNorm(runes []rune) (label string, forms map[string]string) {
	var s norm.Summary
	for _, r := range runes {
		s.Observe(r)
	}
	return s.Label(), s.Map()
}

func charFromRune(r rune) charRecord {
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
	if blk, ok := block.Block(r); ok {
		rec.Block = blk
	}
	if sc, ok := script.Script(r); ok {
		rec.Script = sc
	}
	if w, ok := eaw.Width(r); ok {
		rec.EAW = w
	}
	if bc, ok := bidi.Class(r); ok {
		rec.Bidi = bc
	}
	if nt, ok := numeric.Type(r); ok {
		rec.Numeric = nt
	}
	if ep := emoji.ReportProps(r); len(ep) > 0 {
		rec.Emoji = ep
	}
	if pp := binprop.Props(r); len(pp) > 0 {
		rec.Props = pp
	}
	if c, ok := norm.All(r); ok {
		rec.NFCQC = string(c.NFC)
		rec.NFDQC = string(c.NFD)
		rec.NFKCQC = string(c.NFKC)
		rec.NFKDQC = string(c.NFKD)
	}
	return rec
}

func buildDetail(sources []inputSource, m *age.Max) detailResult {
	groups := make([]detailGroup, 0, len(sources))
	chars := make([]charRecord, 0)
	for _, src := range sources {
		g := detailGroup{name: src.Name, encoding: src.Encoding}
		for _, r := range src.Runes {
			rec := charFromRune(r)
			g.chars = append(g.chars, rec)
			chars = append(chars, rec)
		}
		groups = append(groups, g)
	}
	out := detailResult{Chars: chars, groups: groups}
	if totalChars(m) == 0 {
		return out
	}
	enc, encs := encodingSummary(sources)
	out.Encoding = enc
	out.Encodings = encs
	assigned := m.Assigned()
	unassigned := m.Unassigned()
	out.Assigned = &assigned
	out.Unassigned = &unassigned
	if ver := m.Version(); ver != "" {
		out.Age = ver
	}
	runes := allRunes(sources)
	out.Ages = observeAges(runes)
	out.Categories = observeCategories(runes)
	out.Blocks = observeBlocks(runes)
	out.Scripts = observeScripts(runes)
	out.EAW = observeEAW(runes)
	out.Bidi = observeBidi(runes)
	out.Numeric = observeNumeric(runes)
	out.Emoji = observeEmoji(runes)
	out.Props = observeBinProps(runes)
	out.Normalized, out.Norm = observeNorm(runes)
	return out
}

func buildAggregate(sources []inputSource, m *age.Max) aggregateResult {
	out := aggregateResult{}
	total := totalChars(m)
	if total == 0 {
		zero := 0
		out.Chars = &zero
		return out
	}
	enc, encs := encodingSummary(sources)
	out.Encoding = enc
	out.Encodings = encs
	assigned := m.Assigned()
	unassigned := m.Unassigned()
	out.Assigned = &assigned
	out.Unassigned = &unassigned
	out.Chars = &total
	if ver := m.Version(); ver != "" {
		out.Age = ver
	}
	runes := allRunes(sources)
	out.Ages = observeAges(runes)
	out.Categories = observeCategories(runes)
	out.Blocks = observeBlocks(runes)
	out.Scripts = observeScripts(runes)
	out.EAW = observeEAW(runes)
	out.Bidi = observeBidi(runes)
	out.Numeric = observeNumeric(runes)
	out.Emoji = observeEmoji(runes)
	out.Props = observeBinProps(runes)
	out.Normalized, out.Norm = observeNorm(runes)
	return out
}

func propListLabels(props []string, label func(string) string) string {
	if len(props) == 0 {
		return ""
	}
	parts := make([]string, len(props))
	for i, p := range props {
		parts[i] = label(p)
	}
	return strings.Join(parts, ", ")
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

func writeEncodingLines(w io.Writer, prefix string, width int, encoding string, encodings map[string]string) (bool, error) {
	if encoding != "" {
		if err := writeLabeled(w, prefix, width, "Encoding", encoding); err != nil {
			return false, err
		}
		return true, nil
	}
	if len(encodings) == 0 {
		return false, nil
	}
	keys := make([]string, 0, len(encodings))
	for k := range encodings {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	if _, err := fmt.Fprintf(w, "%s%*s:\n", prefix, width, "Encoding"); err != nil {
		return false, err
	}
	for _, k := range keys {
		if _, err := fmt.Fprintf(w, "%s  %s: %s\n", prefix, k, encodings[k]); err != nil {
			return false, err
		}
	}
	return true, nil
}

func writeCharBlock(w io.Writer, c charRecord, propWidth int) error {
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
	if c.Block != "" {
		if err := writeLabeled(w, "  ", propWidth, "Block", block.Label(c.Block)); err != nil {
			return err
		}
	}
	if c.Script != "" {
		if err := writeLabeled(w, "  ", propWidth, "Script", script.Label(c.Script)); err != nil {
			return err
		}
	}
	if c.EAW != "" {
		if err := writeLabeled(w, "  ", propWidth, "Width", eaw.Label(c.EAW)); err != nil {
			return err
		}
	}
	if c.Bidi != "" {
		if err := writeLabeled(w, "  ", propWidth, "Bidi", bidi.Label(c.Bidi)); err != nil {
			return err
		}
	}
	if c.Numeric != "" {
		if err := writeLabeled(w, "  ", propWidth, "Numeric", numeric.Label(c.Numeric)); err != nil {
			return err
		}
	}
	if len(c.Emoji) > 0 {
		if err := writeLabeled(w, "  ", propWidth, "Emoji", propListLabels(c.Emoji, emoji.Label)); err != nil {
			return err
		}
	}
	if len(c.Props) > 0 {
		if err := writeLabeled(w, "  ", propWidth, "Props", propListLabels(c.Props, binprop.Label)); err != nil {
			return err
		}
	}
	if c.NFCQC != "" {
		if err := writeLabeled(w, "  ", propWidth, "NFC_QC", c.NFCQC); err != nil {
			return err
		}
	}
	if c.NFDQC != "" {
		if err := writeLabeled(w, "  ", propWidth, "NFD_QC", c.NFDQC); err != nil {
			return err
		}
	}
	if c.NFKCQC != "" {
		if err := writeLabeled(w, "  ", propWidth, "NFKC_QC", c.NFKCQC); err != nil {
			return err
		}
	}
	if c.NFKDQC != "" {
		if err := writeLabeled(w, "  ", propWidth, "NFKD_QC", c.NFKDQC); err != nil {
			return err
		}
	}
	return nil
}

func writeDetailTabular(w io.Writer, d detailResult) error {
	propWidth := labelWidth("Age", "Name", "Category", "Block", "Script", "Width", "Bidi", "Numeric", "Emoji", "Props", "NFC_QC", "NFD_QC", "NFKC_QC", "NFKD_QC")
	multi := len(d.groups) > 1
	wrote := false
	for _, g := range d.groups {
		if len(g.chars) == 0 {
			continue
		}
		if wrote {
			if _, err := fmt.Fprintln(w); err != nil {
				return err
			}
		}
		if multi {
			if _, err := fmt.Fprintln(w, g.name); err != nil {
				return err
			}
		}
		if err := writeLabeled(w, "", len("Encoding"), "Encoding", g.encoding); err != nil {
			return err
		}
		for i, c := range g.chars {
			if i > 0 {
				if _, err := fmt.Fprintln(w); err != nil {
					return err
				}
			}
			if err := writeCharBlock(w, c, propWidth); err != nil {
				return err
			}
		}
		wrote = true
	}
	total := len(d.Chars)
	a := aggregateResult{
		Encoding:   d.Encoding,
		Encodings:  d.Encodings,
		Age:        d.Age,
		Assigned:   d.Assigned,
		Unassigned: d.Unassigned,
		Ages:       d.Ages,
		Categories: d.Categories,
		Blocks:     d.Blocks,
		Scripts:    d.Scripts,
		EAW:        d.EAW,
		Bidi:       d.Bidi,
		Numeric:    d.Numeric,
		Emoji:      d.Emoji,
		Props:      d.Props,
		Normalized: d.Normalized,
		Norm:       d.Norm,
	}
	if total > 0 {
		a.Chars = &total
	}
	if a.Encoding == "" && len(a.Encodings) == 0 && a.Age == "" && a.Assigned == nil &&
		a.Unassigned == nil && len(a.Ages) == 0 && len(a.Categories) == 0 &&
		len(a.Blocks) == 0 && len(a.Scripts) == 0 && len(a.EAW) == 0 &&
		len(a.Bidi) == 0 && len(a.Numeric) == 0 && len(a.Emoji) == 0 &&
		len(a.Props) == 0 && a.Normalized == "" && len(a.Norm) == 0 {
		return nil
	}
	if wrote {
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

func writeBlockHistogram(w io.Writer, blocks map[string]int) error {
	if len(blocks) == 0 {
		return nil
	}
	entries := block.SortedEntries(blocks)
	rows := make([]histRow, 0, len(entries))
	for _, e := range entries {
		// Abbreviated Block aliases are already descriptive enough for
		// a terminal chart; skip the long-name column.
		rows = append(rows, histRow{short: e.Block, count: e.Count})
	}
	return writeNamedHistogram(w, "Blocks:", rows)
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

func writeAgeHistogram(w io.Writer, ages map[string]int) error {
	if len(ages) == 0 {
		return nil
	}
	entries := age.SortedEntries(ages)
	rows := make([]histRow, 0, len(entries))
	for _, e := range entries {
		rows = append(rows, histRow{short: e.Age, count: e.Count})
	}
	return writeNamedHistogram(w, "Ages:", rows)
}

func writeEAWHistogram(w io.Writer, widths map[string]int) error {
	if len(widths) == 0 {
		return nil
	}
	entries := eaw.SortedEntries(widths)
	rows := make([]histRow, 0, len(entries))
	for _, e := range entries {
		long, _ := eaw.Name(e.Width)
		rows = append(rows, histRow{short: e.Width, long: long, count: e.Count})
	}
	return writeNamedHistogram(w, "Widths:", rows)
}

func writeBidiHistogram(w io.Writer, classes map[string]int) error {
	if len(classes) == 0 {
		return nil
	}
	entries := bidi.SortedEntries(classes)
	rows := make([]histRow, 0, len(entries))
	for _, e := range entries {
		long, _ := bidi.Name(e.Class)
		rows = append(rows, histRow{short: e.Class, long: long, count: e.Count})
	}
	return writeNamedHistogram(w, "Bidi classes:", rows)
}

func writeNumericHistogram(w io.Writer, types map[string]int) error {
	if len(types) == 0 {
		return nil
	}
	entries := numeric.SortedEntries(types)
	rows := make([]histRow, 0, len(entries))
	for _, e := range entries {
		rows = append(rows, histRow{short: e.Type, long: e.Type, count: e.Count})
	}
	return writeNamedHistogram(w, "Numeric types:", rows)
}

func writeEmojiHistogram(w io.Writer, counts map[string]int) error {
	if len(counts) == 0 {
		return nil
	}
	entries := emoji.SortedEntries(counts)
	rows := make([]histRow, 0, len(entries))
	for _, e := range entries {
		rows = append(rows, histRow{short: e.Prop, count: e.Count})
	}
	return writeNamedHistogram(w, "Emoji:", rows)
}

func writeBinPropHistogram(w io.Writer, counts map[string]int) error {
	if len(counts) == 0 {
		return nil
	}
	entries := binprop.SortedEntries(counts)
	rows := make([]histRow, 0, len(entries))
	for _, e := range entries {
		rows = append(rows, histRow{short: e.Prop, count: e.Count})
	}
	return writeNamedHistogram(w, "Properties:", rows)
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
	if a.Encoding != "" || len(a.Encodings) > 0 {
		labels = append(labels, "Encoding")
	}
	if a.Age != "" {
		labels = append(labels, "Maximum age")
	}
	if a.Assigned != nil && a.Chars != nil {
		labels = append(labels, "Assigned")
	}
	if a.Unassigned != nil && *a.Unassigned > 0 {
		labels = append(labels, "Unassigned")
	}
	if a.Normalized != "" {
		labels = append(labels, "Normalized")
	}
	width := labelWidth(labels...)
	wroteBody, err := writeEncodingLines(w, "", width, a.Encoding, a.Encodings)
	if err != nil {
		return err
	}
	if a.Age != "" {
		if err := writeLabeled(w, "", width, "Maximum age", a.Age); err != nil {
			return err
		}
		wroteBody = true
	}
	if a.Assigned != nil && a.Chars != nil {
		assignedVal := fmt.Sprintf("%d/%d", *a.Assigned, *a.Chars)
		if *a.Assigned == *a.Chars {
			assignedVal = fmt.Sprintf("%d (all)", *a.Assigned)
		}
		if err := writeLabeled(w, "", width, "Assigned", assignedVal); err != nil {
			return err
		}
		wroteBody = true
	}
	if a.Unassigned != nil && *a.Unassigned > 0 {
		if err := writeLabeled(w, "", width, "Unassigned", strconv.Itoa(*a.Unassigned)); err != nil {
			return err
		}
		wroteBody = true
	}
	if a.Normalized != "" {
		if err := writeLabeled(w, "", width, "Normalized", a.Normalized); err != nil {
			return err
		}
		wroteBody = true
	}
	if len(a.Ages) > 0 {
		if wroteBody {
			if _, err := fmt.Fprintln(w); err != nil {
				return err
			}
		}
		if err := writeAgeHistogram(w, a.Ages); err != nil {
			return err
		}
		wroteBody = true
	}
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
	if len(a.Blocks) > 0 {
		if wroteBody {
			if _, err := fmt.Fprintln(w); err != nil {
				return err
			}
		}
		if err := writeBlockHistogram(w, a.Blocks); err != nil {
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
		wroteBody = true
	}
	if len(a.EAW) > 0 {
		if wroteBody {
			if _, err := fmt.Fprintln(w); err != nil {
				return err
			}
		}
		if err := writeEAWHistogram(w, a.EAW); err != nil {
			return err
		}
		wroteBody = true
	}
	if len(a.Bidi) > 0 {
		if wroteBody {
			if _, err := fmt.Fprintln(w); err != nil {
				return err
			}
		}
		if err := writeBidiHistogram(w, a.Bidi); err != nil {
			return err
		}
		wroteBody = true
	}
	if len(a.Numeric) > 0 {
		if wroteBody {
			if _, err := fmt.Fprintln(w); err != nil {
				return err
			}
		}
		if err := writeNumericHistogram(w, a.Numeric); err != nil {
			return err
		}
		wroteBody = true
	}
	if len(a.Emoji) > 0 {
		if wroteBody {
			if _, err := fmt.Fprintln(w); err != nil {
				return err
			}
		}
		if err := writeEmojiHistogram(w, a.Emoji); err != nil {
			return err
		}
		wroteBody = true
	}
	if len(a.Props) > 0 {
		if wroteBody {
			if _, err := fmt.Fprintln(w); err != nil {
				return err
			}
		}
		if err := writeBinPropHistogram(w, a.Props); err != nil {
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
