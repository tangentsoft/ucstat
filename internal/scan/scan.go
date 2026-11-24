/***********************************************************************
 internal/scan - Stream UTF-8 runes from an io.Reader.

 SPDX-License-Identifier: MIT
 SPDX-FileCopyrightText: © 2026 Warren Young <https://tangentsoft.com/ucstat>
***********************************************************************/

package scan

import (
	"bufio"
	"fmt"
	"io"
	"unicode/utf8"
)

// RuneFunc is called for each decoded rune. Returning a non-nil error
// stops the scan.
type RuneFunc func(r rune) error

// Reader streams UTF-8 runes from r, calling fn for each. Invalid UTF-8
// returns an error that includes name (file path or "-") and byte offset.
func Reader(r io.Reader, name string, fn RuneFunc) error {
	br := bufio.NewReader(r)
	var offset int64
	for {
		ru, size, err := br.ReadRune()
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return fmt.Errorf("%s: read at byte %d: %w", name, offset, err)
		}
		if ru == utf8.RuneError && size == 1 {
			return fmt.Errorf("%s: invalid UTF-8 at byte %d", name, offset)
		}
		if err := fn(ru); err != nil {
			return err
		}
		offset += int64(size)
	}
}
