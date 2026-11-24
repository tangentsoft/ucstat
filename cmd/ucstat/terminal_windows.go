//go:build windows

/***********************************************************************
 SPDX-License-Identifier: MIT
 SPDX-FileCopyrightText: © 2026 Warren Young <https://tangentsoft.com/ucstat>
***********************************************************************/

package main

import (
	"os"

	"golang.org/x/term"
)

// colorfulStderr is false on legacy Windows consoles that mangle ANSI.
func colorfulStderr() bool {
	return term.IsTerminal(int(os.Stderr.Fd()))
}

// stdoutColumns returns the terminal width for stdout, or 80 when stdout
// is not a TTY / size is unavailable.
func stdoutColumns() int {
	if !term.IsTerminal(int(os.Stdout.Fd())) {
		return 80
	}
	w, _, err := term.GetSize(int(os.Stdout.Fd()))
	if err != nil || w <= 0 {
		return 80
	}
	return w
}
