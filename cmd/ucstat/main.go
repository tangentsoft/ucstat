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
	ShowVersion bool   `long:"version" description:"Show version and exit"`
	Details     bool   `long:"details" description:"Report properties for each character"`
	JSON        bool   `long:"json" description:"Emit one JSON document on stdout"`
	Encoding    string `long:"encoding" value-name:"NAME" description:"Input encoding when no BOM (UTF-8, UTF-16LE, UTF-16BE, UTF-32LE, UTF-32BE); BOM always wins if present"`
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
		"aggregate alone (maximum Unicode Age, age/category/block/script/width/bidi\n" +
		"histograms, emoji and binary props, normalization Quick_Check, …).\n" +
		"ASCII-only input (no code point above 0x7F) is reported as ASCII.\n" +
		"Input encoding is autodetected from a BOM (UTF-8/16/32); otherwise UTF-8.\n" +
		"Use --encoding to force a named encoding (e.g. BOM-less UTF-32LE from iconv).\n" +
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

	encoding, err := scan.NormalizeEncoding(opts.Encoding)
	if err != nil {
		slog.Error(err.Error())
		return 1
	}

	sources, m, err := collect(stdin, rest, encoding)
	if err != nil {
		slog.Error(err.Error())
		return 1
	}

	if m.Unassigned() > 0 {
		slog.Warn("input contains unassigned code points", "count", m.Unassigned())
	}

	nRunes := 0
	for _, s := range sources {
		nRunes += len(s.Runes)
	}
	detail := opts.Details || nRunes == 1
	if detail {
		d := buildDetail(sources, &m)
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

	a := buildAggregate(sources, &m)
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

func collect(stdin io.Reader, paths []string, encoding string) ([]inputSource, age.Max, error) {
	var sources []inputSource
	var m age.Max

	scanOne := func(r io.Reader, name string) error {
		var runes []rune
		enc, mismatch, err := scan.Reader(r, name, encoding, func(ru rune) error {
			runes = append(runes, ru)
			m.Observe(ru)
			return nil
		})
		if err != nil {
			return err
		}
		if mismatch != "" {
			slog.Warn("BOM overrides --encoding", "source", name, "bom", enc, "encoding", mismatch)
		}
		sources = append(sources, inputSource{Name: name, Encoding: enc, Runes: runes})
		return nil
	}

	if len(paths) == 0 {
		if err := scanOne(stdin, "-"); err != nil {
			return nil, m, err
		}
		return sources, m, nil
	}

	for _, path := range paths {
		if path == "-" {
			if err := scanOne(stdin, "-"); err != nil {
				return nil, m, err
			}
			continue
		}
		f, err := os.Open(path)
		if err != nil {
			return nil, m, fmt.Errorf("open failed: path %s: %w", path, err)
		}
		err = scanOne(f, path)
		_ = f.Close()
		if err != nil {
			return nil, m, err
		}
	}
	return sources, m, nil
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
