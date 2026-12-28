package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"strings"
)

var errHelp = errors.New("help requested")

type options struct {
	year int
	day  int // only set for the "new" command
	lang string
}

func parseFlags(cmd string, args []string) (options, error) {
	var opts options
	fs := flag.NewFlagSet(cmd, flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	fs.IntVar(&opts.year, "year", 0, "puzzle year, e.g. 2026")
	fs.StringVar(&opts.lang, "lang", "", "language, e.g. go")
	if cmd == "new" {
		fs.IntVar(&opts.day, "day", 0, "puzzle day, 1-25")
	}

	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return opts, errHelp
		}
		return opts, fmt.Errorf("%s: %w\n\n%s", cmd, err, usage)
	}
	if fs.NArg() > 0 {
		return opts, fmt.Errorf("%s: unexpected arguments: %s", cmd, strings.Join(fs.Args(), " "))
	}

	var missing []string
	if opts.year == 0 {
		missing = append(missing, "--year")
	}
	if cmd == "new" && opts.day == 0 {
		missing = append(missing, "--day")
	}
	if opts.lang == "" {
		missing = append(missing, "--lang")
	}
	if len(missing) > 0 {
		return opts, fmt.Errorf("%s: missing required flags: %s\n\n%s", cmd, strings.Join(missing, ", "), usage)
	}

	if opts.year < 2015 || opts.year > 9999 {
		return opts, fmt.Errorf("%s: invalid year %d: Advent of Code started in 2015", cmd, opts.year)
	}
	if cmd == "new" && (opts.day < 1 || opts.day > 25) {
		return opts, fmt.Errorf("%s: invalid day %d: must be between 1 and 25", cmd, opts.day)
	}
	return opts, nil
}
