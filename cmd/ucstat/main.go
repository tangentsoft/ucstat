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
}

func main() {
	os.Exit(run(os.Args[1:]))
}

func run(args []string) int {
	setupSlog()

	var opts options
	parser := flags.NewParser(&opts, flags.Default)
	parser.Usage = "[options] [file ...]"
	parser.ShortDescription = "Unicode text statistics"
	parser.LongDescription = "Report statistics about Unicode text from stdin or named files.\n" +
		"By default, prints the maximum Unicode Age among assigned code points\n" +
		"(the oldest Unicode edition that can represent the input).\n" +
		"ASCII-only input (no code point above 0x7F) is reported as ASCII."

	rest, err := parser.ParseArgs(args)
	if err != nil {
		if flags.WroteHelp(err) {
			return 0
		}
		return 1
	}
	if opts.ShowVersion {
		fmt.Println(version.BinaryBuildVersion(true))
		return 0
	}

	var m age.Max
	if len(rest) == 0 {
		if err := consume(os.Stdin, "-", &m); err != nil {
			slog.Error(err.Error())
			return 1
		}
	} else {
		for _, path := range rest {
			if path == "-" {
				if err := consume(os.Stdin, "-", &m); err != nil {
					slog.Error(err.Error())
					return 1
				}
				continue
			}
			f, err := os.Open(path)
			if err != nil {
				slog.Error("open failed", "path", path, "err", err)
				return 1
			}
			err = consume(f, path, &m)
			_ = f.Close()
			if err != nil {
				slog.Error(err.Error())
				return 1
			}
		}
	}

	if m.Unassigned() > 0 {
		slog.Warn("input contains unassigned code points", "count", m.Unassigned())
	}
	if m.Assigned() == 0 {
		return 0
	}
	fmt.Println("Maximum age:", m.Version())
	return 0
}

func consume(r io.Reader, name string, m *age.Max) error {
	return scan.Reader(r, name, func(ru rune) error {
		m.Observe(ru)
		return nil
	})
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
