/***********************************************************************
 gen - Fetch-if-missing PropList + DerivedCoreProperties and emit tables.go.

 SPDX-License-Identifier: MIT
 SPDX-FileCopyrightText: © 2026 Warren Young <https://tangentsoft.com/ucstat>
***********************************************************************/

package main

import (
	"bufio"
	"bytes"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strconv"
	"strings"
)

const (
	propListURL     = "https://www.unicode.org/Public/UCD/latest/ucd/PropList.txt"
	derivedCoreURL  = "https://www.unicode.org/Public/UCD/latest/ucd/DerivedCoreProperties.txt"
)

var (
	dataLine   = regexp.MustCompile(`(?i)^([0-9A-F]+)(?:\.\.([0-9A-F]+))?\s*;\s*([^#]+)`)
	versionHdr = regexp.MustCompile(`(?i)^#\s*PropList-([0-9]+\.[0-9]+\.[0-9]+)\.txt`)
	wantProps  = []string{
		"White_Space",
		"Noncharacter_Code_Point",
		"Deprecated",
		"Default_Ignorable_Code_Point",
		"Alphabetic",
		"Ideographic",
		"Unified_Ideograph",
		"Math",
		"Hex_Digit",
		"ASCII_Hex_Digit",
		"Dash",
		"Quotation_Mark",
		"Terminal_Punctuation",
		"Sentence_Terminal",
		"Variation_Selector",
		"Join_Control",
		"Bidi_Control",
		"Bidi_Mirrored",
		"ID_Start",
		"ID_Continue",
		"XID_Start",
		"XID_Continue",
		"Pattern_Syntax",
		"Pattern_White_Space",
		"Cased",
		"Lowercase",
		"Uppercase",
		"Changes_When_Casefolded",
		"Grapheme_Base",
		"Grapheme_Extend",
		"Soft_Dotted",
		"Diacritic",
		"Extender",
	}
	wantSet map[string]bool
)

func init() {
	wantSet = make(map[string]bool, len(wantProps))
	for _, p := range wantProps {
		wantSet[p] = true
	}
}

type rangeEntry struct {
	lo, hi rune
}

func main() {
	_, thisFile, _, ok := runtime.Caller(0)
	if !ok {
		fatalf("cannot locate source directory")
	}
	dir := filepath.Clean(filepath.Join(filepath.Dir(thisFile), ".."))
	propListPath := filepath.Join(dir, "PropList.txt")
	derivedPath := filepath.Join(dir, "DerivedCoreProperties.txt")
	outPath := filepath.Join(dir, "tables.go")

	if err := ensureCache(propListPath, propListURL, "PropList.txt"); err != nil {
		fatalf("cache PropList: %v", err)
	}
	if err := ensureCache(derivedPath, derivedCoreURL, "DerivedCoreProperties.txt"); err != nil {
		fatalf("cache DerivedCoreProperties: %v", err)
	}
	unicodeVersion, byProp, err := parseFiles(propListPath, derivedPath)
	if err != nil {
		fatalf("parse: %v", err)
	}
	if err := writeTables(outPath, unicodeVersion, byProp); err != nil {
		fatalf("write: %v", err)
	}
	fmt.Printf("wrote %s (Unicode %s)\n", outPath, unicodeVersion)
}

func ensureCache(path, url, label string) error {
	if st, err := os.Stat(path); err == nil && st.Size() > 0 {
		return nil
	}
	fmt.Printf("fetching %s\n", url)
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return err
	}
	req.Header.Set("User-Agent", "ucstat (https://tangentsoft.com/ucstat)")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("%s: %s", url, resp.Status)
	}
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer func() { _ = f.Close() }()
	_, err = io.Copy(f, resp.Body)
	return err
}

func parseOneFile(path string, byProp map[string][]rangeEntry) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer func() { _ = f.Close() }()

	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	for sc.Scan() {
		line := sc.Text()
		if strings.HasPrefix(strings.TrimSpace(line), "#") || strings.TrimSpace(line) == "" {
			continue
		}
		m := dataLine.FindStringSubmatch(line)
		if m == nil {
			continue
		}
		prop := strings.TrimSpace(m[3])
		if !wantSet[prop] {
			continue
		}
		lo64, err := strconv.ParseUint(m[1], 16, 32)
		if err != nil {
			return err
		}
		hi64 := lo64
		if m[2] != "" {
			hi64, err = strconv.ParseUint(m[2], 16, 32)
			if err != nil {
				return err
			}
		}
		byProp[prop] = append(byProp[prop], rangeEntry{lo: rune(lo64), hi: rune(hi64)})
	}
	return sc.Err()
}

func parseFiles(propListPath, derivedPath string) (unicodeVersion string, byProp map[string][]rangeEntry, err error) {
	byProp = make(map[string][]rangeEntry)
	if unicodeVersion, err = readVersion(propListPath); err != nil {
		return "", nil, err
	}
	if err := parseOneFile(propListPath, byProp); err != nil {
		return "", nil, err
	}
	if err := parseOneFile(derivedPath, byProp); err != nil {
		return "", nil, err
	}
	for prop, ranges := range byProp {
		sort.Slice(ranges, func(i, j int) bool { return ranges[i].lo < ranges[j].lo })
		byProp[prop] = ranges
	}
	return unicodeVersion, byProp, nil
}

func readVersion(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer func() { _ = f.Close() }()
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		if m := versionHdr.FindStringSubmatch(sc.Text()); m != nil {
			return m[1], nil
		}
	}
	if err := sc.Err(); err != nil {
		return "", err
	}
	return "unknown", nil
}

func writeTables(path, unicodeVersion string, byProp map[string][]rangeEntry) error {
	var b bytes.Buffer
	fmt.Fprintf(&b, "// Code generated by go run ./gen; DO NOT EDIT.\n")
	fmt.Fprintf(&b, "// Sources: %s\n//          %s\n\n", propListURL, derivedCoreURL)
	fmt.Fprintf(&b, "package binprop\n\n")
	fmt.Fprintf(&b, "const UnicodeVersion = %q\n\n", unicodeVersion)
	fmt.Fprintf(&b, "type rangeEntry struct {\n\tlo, hi rune\n}\n\n")
	fmt.Fprintf(&b, "var allProps = []string{\n")
	for _, p := range wantProps {
		if len(byProp[p]) == 0 {
			continue
		}
		fmt.Fprintf(&b, "\t%q,\n", p)
	}
	fmt.Fprintf(&b, "}\n\n")
	fmt.Fprintf(&b, "var propTable = map[string][]rangeEntry{\n")
	for _, p := range wantProps {
		ranges := byProp[p]
		if len(ranges) == 0 {
			continue
		}
		fmt.Fprintf(&b, "\t%q: {\n", p)
		for _, r := range ranges {
			fmt.Fprintf(&b, "\t\t{0x%04X, 0x%04X},\n", r.lo, r.hi)
		}
		fmt.Fprintf(&b, "\t},\n")
	}
	fmt.Fprintf(&b, "}\n")
	return os.WriteFile(path, b.Bytes(), 0o644)
}

func fatalf(format string, args ...any) {
	fmt.Fprintf(os.Stderr, "binprop gen: "+format+"\n", args...)
	os.Exit(1)
}