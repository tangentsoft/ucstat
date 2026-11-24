/***********************************************************************
 SPDX-License-Identifier: MIT
 SPDX-FileCopyrightText: © 2026 Warren Young <https://tangentsoft.com/ucstat>
***********************************************************************/

package version

import (
	"testing"

	"ucstat/internal/age"
)

func TestBinaryBuildVersionRelease(t *testing.T) {
	prevV, prevB, prevP := Version, Branch, PriorVersion
	t.Cleanup(func() {
		Version, Branch, PriorVersion = prevV, prevB, prevP
	})
	Version = "0.1.0"
	Branch = "release"
	PriorVersion = "0.1.0"
	got := BinaryBuildVersion(true)
	want := "v0.1.0 (Unicode " + age.UnicodeVersion + ")"
	if got != want {
		t.Fatalf("release version: got %q want %q", got, want)
	}
}

func TestBinaryBuildVersionTrunk(t *testing.T) {
	prevV, prevB, prevP, prevC, prevT := Version, Branch, PriorVersion, Commit, CommitTime
	t.Cleanup(func() {
		Version, Branch, PriorVersion, Commit, CommitTime = prevV, prevB, prevP, prevC, prevT
	})
	Version = ""
	Branch = "trunk"
	PriorVersion = "0.0.0"
	Commit = "abcdefghij"
	CommitTime = "2026-11-24T12:00:00Z"
	got := BinaryBuildVersion(true)
	want := "trunk branch post-v0.0.0 [abcdefghij] 2026-11-24T12:00:00Z (Unicode " + age.UnicodeVersion + ")"
	if got != want {
		t.Fatalf("trunk version: got %q want %q", got, want)
	}
}
