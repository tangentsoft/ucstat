/***********************************************************************
 SPDX-License-Identifier: MIT
 SPDX-FileCopyrightText: © 2026 Warren Young <https://tangentsoft.com/ucstat>
***********************************************************************/

package main

import (
	"strings"
	"testing"
)

func TestHorizontalBar(t *testing.T) {
	cases := []struct {
		count, max, width int
		want              string
	}{
		{0, 10, 10, ""},
		{10, 10, 10, strings.Repeat("█", 10)},
		{5, 10, 10, strings.Repeat("█", 5)},
		{1, 10, 10, "█"},
		{1, 100, 10, "█"}, // rounds down but non-zero → at least one
		{3, 3, 4, strings.Repeat("█", 4)},
	}
	for _, tc := range cases {
		got := horizontalBar(tc.count, tc.max, tc.width)
		if got != tc.want {
			t.Errorf("horizontalBar(%d,%d,%d)=%q want %q", tc.count, tc.max, tc.width, got, tc.want)
		}
	}
}
