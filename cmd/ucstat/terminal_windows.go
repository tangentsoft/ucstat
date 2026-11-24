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
