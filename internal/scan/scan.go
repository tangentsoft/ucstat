/***********************************************************************
 internal/scan - Stream Unicode runes from an io.Reader with BOM detect.

 SPDX-License-Identifier: MIT
 SPDX-FileCopyrightText: © 2026 Warren Young <https://tangentsoft.com/ucstat>
***********************************************************************/

package scan

import (
	"bufio"
	"encoding/binary"
	"fmt"
	"io"
	"strings"
	"unicode"
	"unicode/utf16"
	"unicode/utf8"
)

// Detected / forced encoding names.
const (
	UTF8    = "UTF-8"
	UTF16LE = "UTF-16LE"
	UTF16BE = "UTF-16BE"
	UTF32LE = "UTF-32LE"
	UTF32BE = "UTF-32BE"
)

// RuneFunc is called for each decoded rune. Returning a non-nil error
// stops the scan.
type RuneFunc func(r rune) error

// NormalizeEncoding maps common aliases to a canonical encoding name.
// An empty string means “autodetect from BOM” and is returned unchanged.
func NormalizeEncoding(s string) (string, error) {
	if s == "" {
		return "", nil
	}
	key := strings.ToLower(strings.TrimSpace(s))
	key = strings.ReplaceAll(key, "-", "")
	key = strings.ReplaceAll(key, "_", "")
	switch key {
	case "utf8":
		return UTF8, nil
	case "utf16le":
		return UTF16LE, nil
	case "utf16be":
		return UTF16BE, nil
	case "utf32le":
		return UTF32LE, nil
	case "utf32be":
		return UTF32BE, nil
	case "utf16", "utf32":
		return "", fmt.Errorf("encoding %q is ambiguous; use %s, %s, %s, or %s",
			s, UTF16LE, UTF16BE, UTF32LE, UTF32BE)
	default:
		return "", fmt.Errorf("unknown encoding %q (want %s, %s, %s, %s, or %s)",
			s, UTF8, UTF16LE, UTF16BE, UTF32LE, UTF32BE)
	}
}

// Reader streams decoded Unicode runes from r.
// If encoding is empty, autodetect from a leading BOM (default UTF-8).
// If encoding is set (canonical name or alias) and there is no BOM, decode
// as that encoding. A leading BOM always wins: it is stripped and used for
// decoding. When a BOM disagrees with a forced encoding, forcedMismatch is
// the requested encoding so the caller can warn; otherwise it is empty.
// Invalid sequences return an error that includes name (file path or "-")
// and byte offset. The first return value is the encoding actually used.
func Reader(r io.Reader, name, encoding string, fn RuneFunc) (enc string, forcedMismatch string, err error) {
	forced, err := NormalizeEncoding(encoding)
	if err != nil {
		return "", "", err
	}
	br := bufio.NewReader(r)
	bomEnc, bomLen := detectBOM(br)
	enc = bomEnc
	if forced != "" {
		if bomLen > 0 {
			if bomEnc != forced {
				forcedMismatch = forced
			}
		} else {
			enc = forced
		}
	}
	if bomLen > 0 {
		if _, err := br.Discard(bomLen); err != nil {
			return enc, forcedMismatch, fmt.Errorf("%s: read at byte 0: %w", name, err)
		}
	}
	offset := int64(bomLen)
	switch enc {
	case UTF16LE:
		err = readUTF16(br, name, offset, binary.LittleEndian, fn)
	case UTF16BE:
		err = readUTF16(br, name, offset, binary.BigEndian, fn)
	case UTF32LE:
		err = readUTF32(br, name, offset, binary.LittleEndian, fn)
	case UTF32BE:
		err = readUTF32(br, name, offset, binary.BigEndian, fn)
	default:
		err = readUTF8(br, name, offset, fn)
	}
	return enc, forcedMismatch, err
}

func detectBOM(br *bufio.Reader) (enc string, bomLen int) {
	buf, err := br.Peek(4)
	if err != nil && err != io.EOF && len(buf) == 0 {
		return UTF8, 0
	}
	n := len(buf)
	if n >= 4 {
		if buf[0] == 0x00 && buf[1] == 0x00 && buf[2] == 0xFE && buf[3] == 0xFF {
			return UTF32BE, 4
		}
		if buf[0] == 0xFF && buf[1] == 0xFE && buf[2] == 0x00 && buf[3] == 0x00 {
			return UTF32LE, 4
		}
	}
	if n >= 3 && buf[0] == 0xEF && buf[1] == 0xBB && buf[2] == 0xBF {
		return UTF8, 3
	}
	if n >= 2 {
		if buf[0] == 0xFE && buf[1] == 0xFF {
			return UTF16BE, 2
		}
		if buf[0] == 0xFF && buf[1] == 0xFE {
			return UTF16LE, 2
		}
	}
	return UTF8, 0
}

func readUTF8(br *bufio.Reader, name string, offset int64, fn RuneFunc) error {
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

func readUTF16(br *bufio.Reader, name string, offset int64, order binary.ByteOrder, fn RuneFunc) error {
	for {
		unit, start, err := readUint16(br, name, offset, order)
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}
		offset = start + 2

		switch {
		case unit >= 0xD800 && unit < 0xDC00:
			unit2, _, err := readUint16(br, name, offset, order)
			if err == io.EOF {
				return fmt.Errorf("%s: truncated UTF-16 surrogate at byte %d", name, start)
			}
			if err != nil {
				return err
			}
			offset += 2
			r := utf16.DecodeRune(rune(unit), rune(unit2))
			if r == utf8.RuneError {
				return fmt.Errorf("%s: invalid UTF-16 at byte %d", name, start)
			}
			if err := fn(r); err != nil {
				return err
			}
		case unit >= 0xDC00 && unit < 0xE000:
			return fmt.Errorf("%s: invalid UTF-16 at byte %d", name, start)
		default:
			if err := fn(rune(unit)); err != nil {
				return err
			}
		}
	}
}

func readUint16(br *bufio.Reader, name string, offset int64, order binary.ByteOrder) (uint16, int64, error) {
	var b [2]byte
	_, err := io.ReadFull(br, b[:])
	if err == io.EOF {
		return 0, offset, io.EOF
	}
	if err == io.ErrUnexpectedEOF {
		return 0, offset, fmt.Errorf("%s: truncated UTF-16 at byte %d", name, offset)
	}
	if err != nil {
		return 0, offset, fmt.Errorf("%s: read at byte %d: %w", name, offset, err)
	}
	return order.Uint16(b[:]), offset, nil
}

func readUTF32(br *bufio.Reader, name string, offset int64, order binary.ByteOrder, fn RuneFunc) error {
	for {
		var b [4]byte
		_, err := io.ReadFull(br, b[:])
		if err == io.EOF {
			return nil
		}
		if err == io.ErrUnexpectedEOF {
			return fmt.Errorf("%s: truncated UTF-32 at byte %d", name, offset)
		}
		if err != nil {
			return fmt.Errorf("%s: read at byte %d: %w", name, offset, err)
		}
		v := order.Uint32(b[:])
		if v > unicode.MaxRune || utf16.IsSurrogate(rune(v)) {
			return fmt.Errorf("%s: invalid UTF-32 at byte %d", name, offset)
		}
		if err := fn(rune(v)); err != nil {
			return err
		}
		offset += 4
	}
}
