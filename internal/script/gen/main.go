/***********************************************************************
 gen - Fetch-if-missing Scripts.txt (+ PropertyValueAliases) and emit tables.go.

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
	scriptsURL               = "https://www.unicode.org/Public/UCD/latest/ucd/Scripts.txt"
	propertyValueAliasesURL  = "https://www.unicode.org/Public/UCD/latest/ucd/PropertyValueAliases.txt"
)

var (
	dataLine   = regexp.MustCompile(`(?i)^([0-9A-F]+)(?:\.\.([0-9A-F]+))?\s*;\s*([A-Za-z_]+)`)
	versionHdr = regexp.MustCompile(`(?i)^#\s*Scripts-([0-9]+\.[0-9]+\.[0-9]+)\.txt`)
	scAlias    = regexp.MustCompile(`(?i)^sc\s*;\s*(\S+)\s*;\s*(\S+)`)
)

type scriptRange struct {
	lo, hi rune
	script string // abbreviated ISO 15924 / PropertyValueAliases form
}

func main() {
	_, thisFile, _, ok := runtime.Caller(0)
	if !ok {
		fatalf("cannot locate source directory")
	}
	scriptDir := filepath.Clean(filepath.Join(filepath.Dir(thisFile), ".."))
	scriptsPath := filepath.Join(scriptDir, "Scripts.txt")
	aliasesPath := filepath.Join(scriptDir, "PropertyValueAliases.txt")
	outPath := filepath.Join(scriptDir, "tables.go")

	if err := ensureCache(scriptsPath, scriptsURL); err != nil {
		fatalf("cache Scripts.txt: %v", err)
	}
	if err := ensureCache(aliasesPath, propertyValueAliasesURL); err != nil {
		fatalf("cache PropertyValueAliases.txt: %v", err)
	}
	longToShort, shortToLong, err := parseScriptAliases(aliasesPath)
	if err != nil {
		fatalf("aliases: %v", err)
	}
	unicodeVersion, ranges, err := parseScripts(scriptsPath, longToShort)
	if err != nil {
		fatalf("parse: %v", err)
	}
	if err := writeTables(outPath, unicodeVersion, ranges, shortToLong); err != nil {
		fatalf("write: %v", err)
	}
	fmt.Printf("wrote %s (%d ranges, %d aliases, Unicode %s)\n",
		outPath, len(ranges), len(shortToLong), unicodeVersion)
}

func ensureCache(path, url string) error {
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

func parseScriptAliases(path string) (longToShort, shortToLong map[string]string, err error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, nil, err
	}
	defer func() { _ = f.Close() }()

	longToShort = make(map[string]string)
	shortToLong = make(map[string]string)
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	for sc.Scan() {
		line := sc.Text()
		m := scAlias.FindStringSubmatch(line)
		if m == nil {
			continue
		}
		short, long := m[1], m[2]
		shortToLong[short] = long
		longToShort[long] = short
	}
	if err := sc.Err(); err != nil {
		return nil, nil, err
	}
	if len(shortToLong) == 0 {
		return nil, nil, fmt.Errorf("no sc aliases found in %s", path)
	}
	return longToShort, shortToLong, nil
}

func parseScripts(path string, longToShort map[string]string) (unicodeVersion string, ranges []scriptRange, err error) {
	f, err := os.Open(path)
	if err != nil {
		return "", nil, err
	}
	defer func() { _ = f.Close() }()

	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	for sc.Scan() {
		line := sc.Text()
		if m := versionHdr.FindStringSubmatch(line); m != nil && unicodeVersion == "" {
			unicodeVersion = m[1]
		}
		if strings.HasPrefix(strings.TrimSpace(line), "#") || strings.TrimSpace(line) == "" {
			continue
		}
		m := dataLine.FindStringSubmatch(line)
		if m == nil {
			continue
		}
		lo64, err := strconv.ParseUint(m[1], 16, 32)
		if err != nil {
			return "", nil, err
		}
		hi64 := lo64
		if m[2] != "" {
			hi64, err = strconv.ParseUint(m[2], 16, 32)
			if err != nil {
				return "", nil, err
			}
		}
		long := m[3]
		short, ok := longToShort[long]
		if !ok {
			return "", nil, fmt.Errorf("no abbreviated alias for Script %q", long)
		}
		ranges = append(ranges, scriptRange{
			lo:     rune(lo64),
			hi:     rune(hi64),
			script: short,
		})
	}
	if err := sc.Err(); err != nil {
		return "", nil, err
	}
	if unicodeVersion == "" {
		unicodeVersion = "unknown"
	}
	sort.Slice(ranges, func(i, j int) bool {
		return ranges[i].lo < ranges[j].lo
	})
	return unicodeVersion, ranges, nil
}

func writeTables(path, unicodeVersion string, ranges []scriptRange, shortToLong map[string]string) error {
	var b bytes.Buffer
	fmt.Fprintf(&b, "// Code generated by go run ./gen; DO NOT EDIT.\n")
	fmt.Fprintf(&b, "// Source: %s\n", scriptsURL)
	fmt.Fprintf(&b, "// Aliases: %s\n\n", propertyValueAliasesURL)
	fmt.Fprintf(&b, "package script\n\n")
	fmt.Fprintf(&b, "// UnicodeVersion is the UCD edition of the Scripts.txt\n")
	fmt.Fprintf(&b, "// used to generate these tables.\n")
	fmt.Fprintf(&b, "const UnicodeVersion = %q\n\n", unicodeVersion)
	fmt.Fprintf(&b, "type scriptEntry struct {\n")
	fmt.Fprintf(&b, "\tlo, hi rune\n")
	fmt.Fprintf(&b, "\tscript string\n")
	fmt.Fprintf(&b, "}\n\n")
	fmt.Fprintf(&b, "var scripts = []scriptEntry{\n")
	for _, r := range ranges {
		fmt.Fprintf(&b, "\t{0x%04X, 0x%04X, %q},\n", r.lo, r.hi, r.script)
	}
	fmt.Fprintf(&b, "}\n\n")

	keys := make([]string, 0, len(shortToLong))
	for k := range shortToLong {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	fmt.Fprintf(&b, "// longNames maps abbreviated Script codes to their long aliases.\n")
	fmt.Fprintf(&b, "var longNames = map[string]string{\n")
	for _, k := range keys {
		fmt.Fprintf(&b, "\t%q: %q,\n", k, shortToLong[k])
	}
	fmt.Fprintf(&b, "}\n")
	return os.WriteFile(path, b.Bytes(), 0o644)
}

func fatalf(format string, args ...any) {
	fmt.Fprintf(os.Stderr, "script gen: "+format+"\n", args...)
	os.Exit(1)
}
