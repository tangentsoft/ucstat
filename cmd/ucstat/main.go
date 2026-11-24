/***********************************************************************
 cmd/ucstat - Unicode text statistics CLI (starting with max Age).

 SPDX-License-Identifier: MIT
 SPDX-FileCopyrightText: © 2026 Warren Young <https://tangentsoft.com/ucstat>
***********************************************************************/

package main

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"os"
	"time"

	"github.com/Marlliton/slogpretty"
	"github.com/jessevdk/go-flags"

	"ucstat/internal/age"
	"ucstat/internal/scan"
	"ucstat/internal/version"
)

type options struct {
	ShowVersion bool `long:"version" description:"Show version and exit"`
	Details     bool `long:"details" description:"Report properties for each character"`
	JSON        bool `long:"json" description:"Emit one JSON document on stdout"`
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdin, os.Stdout))
}

func run(args []string, stdin io.Reader, stdout io.Writer) int {
	setupSlog()

	var opts options
	parser := flags.NewParser(&opts, flags.Default)
	parser.Usage = "[options] [file ...]"
	parser.ShortDescription = "Unicode text statistics"
	parser.LongDescription = "Report statistics about Unicode text from stdin or named files.\n" +
		"One decoded character (or --details) prints per-character properties\n" +
		"followed by the aggregate summary; two or more characters print the\n" +
		"aggregate alone (maximum Unicode Age, category/script histograms, …).\n" +
		"ASCII-only input (no code point above 0x7F) is reported as ASCII.\n" +
		"Use --json for a single machine-readable document on stdout."

	rest, err := parser.ParseArgs(args)
	if err != nil {
		if flags.WroteHelp(err) {
			return 0
		}
		return 1
	}
	if opts.ShowVersion {
		if _, err := fmt.Fprintln(stdout, version.BinaryBuildVersion(true)); err != nil {
			slog.Error(err.Error())
			return 1
		}
		return 0
	}

	runes, m, err := collect(stdin, rest)
	if err != nil {
		slog.Error(err.Error())
		return 1
	}

	if m.Unassigned() > 0 {
		slog.Warn("input contains unassigned code points", "count", m.Unassigned())
	}

	detail := opts.Details || len(runes) == 1
	if detail {
		d := buildDetail(runes, &m)
		if opts.JSON {
			if err := writeJSON(stdout, d); err != nil {
				slog.Error(err.Error())
				return 1
			}
			return 0
		}
		if err := writeDetailTabular(stdout, d); err != nil {
			slog.Error(err.Error())
			return 1
		}
		return 0
	}

	a := buildAggregate(runes, &m)
	if opts.JSON {
		if err := writeJSON(stdout, a); err != nil {
			slog.Error(err.Error())
			return 1
		}
		return 0
	}
	if a.Chars == nil || *a.Chars == 0 {
		return 0
	}
	if err := writeAggregateTabular(stdout, a); err != nil {
		slog.Error(err.Error())
		return 1
	}
	return 0
}

func collect(stdin io.Reader, paths []string) ([]rune, age.Max, error) {
	var runes []rune
	var m age.Max
	observe := func(ru rune) error {
		runes = append(runes, ru)
		m.Observe(ru)
		return nil
	}

	if len(paths) == 0 {
		if err := scan.Reader(stdin, "-", observe); err != nil {
			return nil, m, err
		}
		return runes, m, nil
	}

	for _, path := range paths {
		if path == "-" {
			if err := scan.Reader(stdin, "-", observe); err != nil {
				return nil, m, err
			}
			continue
		}
		f, err := os.Open(path)
		if err != nil {
			return nil, m, fmt.Errorf("open failed: path %s: %w", path, err)
		}
		err = scan.Reader(f, path, observe)
		_ = f.Close()
		if err != nil {
			return nil, m, err
		}
	}
	return runes, m, nil
}

func setupSlog() {
	level := slog.LevelInfo
	var base slog.Handler
	if colorfulStderr() {
		prettyOpts := &slogpretty.Options{Level: level, Colorful: true}
		base = slogpretty.New(os.Stderr, prettyOpts)
		base = &timeStripHandler{inner: base}
	} else {
		base = slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{
			Level: level,
			ReplaceAttr: func(_ []string, a slog.Attr) slog.Attr {
				if a.Key == slog.TimeKey {
					return slog.Attr{}
				}
				return a
			},
		})
	}
	slog.SetDefault(slog.New(base))
}

type timeStripHandler struct {
	inner slog.Handler
}

func (h *timeStripHandler) Enabled(ctx context.Context, level slog.Level) bool {
	return h.inner.Enabled(ctx, level)
}

func (h *timeStripHandler) Handle(ctx context.Context, r slog.Record) error {
	r.Time = time.Time{}
	return h.inner.Handle(ctx, r)
}

func (h *timeStripHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	return &timeStripHandler{inner: h.inner.WithAttrs(attrs)}
}

func (h *timeStripHandler) WithGroup(name string) slog.Handler {
	return &timeStripHandler{inner: h.inner.WithGroup(name)}
}
