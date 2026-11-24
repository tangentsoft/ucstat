/***********************************************************************
 SPDX-License-Identifier: MIT
 SPDX-FileCopyrightText: © 2026 Warren Young <https://tangentsoft.com/ucstat>
***********************************************************************/

package binprop

import "testing"

func TestPropsLatinLetter(t *testing.T) {
	props := Props('A')
	if !Has('A', "Alphabetic") {
		t.Fatal("A should be Alphabetic")
	}
	if len(props) == 0 {
		t.Fatal("expected props for A")
	}
}