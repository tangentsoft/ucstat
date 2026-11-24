/***********************************************************************
 internal/version - Link-time SemVer stamps (rejig-style).

 SPDX-License-Identifier: MIT
 SPDX-FileCopyrightText: © 2026 Warren Young <https://tangentsoft.com/ucstat>
***********************************************************************/

package version

import (
	"runtime/debug"

	"ucstat/internal/age"
)

// Version is set at link time for clean SemVer --version output
// (mkrel / container release builds, and Taskfile builds on the
// Fossil release branch from the v* tag or Taskfile VERSION).
var Version string

// Branch is set at link time from the VCS branch name.
var Branch string

// Commit is set at link time when vcs.revision is unavailable.
var Commit string

// PriorVersion is the latest release number without a leading "v"
// (Taskfile VERSION). Trunk and other non-release --version prints
// it as post-vN.
var PriorVersion string

// CommitTime is an RFC3339 checkout timestamp set at link time when
// vcs.time is unavailable.
var CommitTime string

// BinaryBuildVersion returns the version string for the binary.
// When Version is set (release branch / published artifact), the result
// is "v" plus Version. Otherwise --version adds the branch, post-v plus
// the prior release, the checkin ID, and the checkout time when each is
// available. Every form appends the baked-in UCD edition
// (age.UnicodeVersion). Callers that embed the string elsewhere may
// pass includeCommit false.
func BinaryBuildVersion(includeCommit bool) string {
	if Version != "" {
		return withUnicode("v" + Version)
	}
	v := "UNKNOWN"
	if Branch != "" {
		v = Branch + " branch"
	}
	if !includeCommit {
		return withUnicode(v)
	}
	if PriorVersion != "" {
		v += " post-v" + PriorVersion
	}
	rev, when := commitStamp()
	if rev != "" {
		v += " [" + rev + "]"
		if when != "" {
			v += " " + when
		}
	}
	return withUnicode(v)
}

func withUnicode(v string) string {
	return v + " (Unicode " + age.UnicodeVersion + ")"
}

func commitStamp() (rev, when string) {
	if Commit != "" {
		return Commit, CommitTime
	}
	info, ok := debug.ReadBuildInfo()
	if !ok {
		return "", ""
	}
	for _, setting := range info.Settings {
		switch setting.Key {
		case "vcs.revision":
			if len(setting.Value) >= 10 {
				rev = setting.Value[:10]
			}
		case "vcs.time":
			when = setting.Value
		}
	}
	return rev, when
}
