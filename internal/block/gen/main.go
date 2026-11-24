/***********************************************************************
 gen - Fetch-if-missing Blocks.txt (+ PropertyValueAliases) and emit tables.go.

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
	"unicode"
)

const (
	blocksURL               = "https://www.unicode.org/Public/UCD/latest/ucd/Blocks.txt"
	propertyValueAliasesURL = "https://www.unicode.org/Public/UCD/latest/ucd/PropertyValueAliases.txt"
)

var (
	dataLine   = regexp.MustCompile(`(?i)^([0-9A-F]+)\.\.([0-9A-F]+)\s*;\s*(.+?)\s*$`)
	versionHdr = regexp.MustCompile(`(?i)^#\s*Blocks-([0-9]+\.[0-9]+\.[0-9]+)\.txt`)
)

type blockRange struct {
	lo, hi rune
	block  string // abbreviated PropertyValueAliases form
}

func main() {
	_, thisFile, _, ok := runtime.Caller(0)
	if !ok {
		fatalf("cannot locate source directory")
	}
	blockDir := filepath.Clean(filepath.Join(filepath.Dir(thisFile), ".."))
	blocksPath := filepath.Join(blockDir, "Blocks.txt")
	aliasesPath := filepath.Join(blockDir, "PropertyValueAliases.txt")
	outPath := filepath.Join(blockDir, "tables.go")

	if err := ensureCache(blocksPath, blocksURL); err != nil {
		fatalf("cache Blocks.txt: %v", err)
	}
	if err := ensureCache(aliasesPath, propertyValueAliasesURL); err != nil {
		fatalf("cache PropertyValueAliases.txt: %v", err)
	}
	nameToShort, shortToLong, err := parseBlockAliases(aliasesPath)
	if err != nil {
		fatalf("aliases: %v", err)
	}
	unicodeVersion, ranges, err := parseBlocks(blocksPath, nameToShort)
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

// looseKey implements UAX #44 block-name comparison: ignore case,
// whitespace, hyphens, and underbars.
func looseKey(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	for _, r := range s {
		if unicode.IsSpace(r) || r == '-' || r == '_' {
			continue
		}
		b.WriteRune(unicode.ToLower(r))
	}
	return b.String()
}

func parseBlockAliases(path string) (nameToShort, shortToLong map[string]string, err error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, nil, err
	}
	defer func() { _ = f.Close() }()

	nameToShort = make(map[string]string)
	shortToLong = make(map[string]string)
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	for sc.Scan() {
		line := sc.Text()
		if i := strings.IndexByte(line, '#'); i >= 0 {
			line = line[:i]
		}
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		fields := strings.Split(line, ";")
		if len(fields) < 3 {
			continue
		}
		for i := range fields {
			fields[i] = strings.TrimSpace(fields[i])
		}
		if !strings.EqualFold(fields[0], "blk") {
			continue
		}
		short, long := fields[1], fields[2]
		if short == "" || long == "" {
			continue
		}
		shortToLong[short] = long
		nameToShort[looseKey(long)] = short
		nameToShort[looseKey(short)] = short
		for _, alias := range fields[3:] {
			if alias == "" {
				continue
			}
			nameToShort[looseKey(alias)] = short
		}
	}
	if err := sc.Err(); err != nil {
		return nil, nil, err
	}
	if len(shortToLong) == 0 {
		return nil, nil, fmt.Errorf("no blk aliases found in %s", path)
	}
	if _, ok := shortToLong["NB"]; !ok {
		return nil, nil, fmt.Errorf("missing No_Block (NB) alias in %s", path)
	}
	return nameToShort, shortToLong, nil
}

func parseBlocks(path string, nameToShort map[string]string) (unicodeVersion string, ranges []blockRange, err error) {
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
		hi64, err := strconv.ParseUint(m[2], 16, 32)
		if err != nil {
			return "", nil, err
		}
		name := strings.TrimSpace(m[3])
		short, ok := nameToShort[looseKey(name)]
		if !ok {
			return "", nil, fmt.Errorf("no abbreviated alias for Block %q", name)
		}
		ranges = append(ranges, blockRange{
			lo:    rune(lo64),
			hi:    rune(hi64),
			block: short,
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

func writeTables(path, unicodeVersion string, ranges []blockRange, shortToLong map[string]string) error {
	var b bytes.Buffer
	fmt.Fprintf(&b, "// Code generated by go run ./gen; DO NOT EDIT.\n")
	fmt.Fprintf(&b, "// Source: %s\n", blocksURL)
	fmt.Fprintf(&b, "// Aliases: %s\n\n", propertyValueAliasesURL)
	fmt.Fprintf(&b, "package block\n\n")
	fmt.Fprintf(&b, "// UnicodeVersion is the UCD edition of the Blocks.txt\n")
	fmt.Fprintf(&b, "// used to generate these tables.\n")
	fmt.Fprintf(&b, "const UnicodeVersion = %q\n\n", unicodeVersion)
	fmt.Fprintf(&b, "type blockEntry struct {\n")
	fmt.Fprintf(&b, "\tlo, hi rune\n")
	fmt.Fprintf(&b, "\tblock string\n")
	fmt.Fprintf(&b, "}\n\n")
	fmt.Fprintf(&b, "var blocks = []blockEntry{\n")
	for _, r := range ranges {
		fmt.Fprintf(&b, "\t{0x%04X, 0x%04X, %q},\n", r.lo, r.hi, r.block)
	}
	fmt.Fprintf(&b, "}\n\n")

	keys := make([]string, 0, len(shortToLong))
	for k := range shortToLong {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	fmt.Fprintf(&b, "// longNames maps abbreviated Block codes to their long aliases.\n")
	fmt.Fprintf(&b, "var longNames = map[string]string{\n")
	for _, k := range keys {
		fmt.Fprintf(&b, "\t%q: %q,\n", k, shortToLong[k])
	}
	fmt.Fprintf(&b, "}\n")
	return os.WriteFile(path, b.Bytes(), 0o644)
}

func fatalf(format string, args ...any) {
	fmt.Fprintf(os.Stderr, "block gen: "+format+"\n", args...)
	os.Exit(1)
}
