// Command aoc bootstraps Advent of Code years and days from templates.
//
// Usage:
//
//	go run -C tools/aoc . init --year 2026 --lang go
//	go run -C tools/aoc . new --year 2026 --day 1 --lang go
package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

const usage = `Usage:
  aoc init --year YEAR --lang LANG           bootstrap a new year
  aoc new  --year YEAR --day DAY --lang LANG bootstrap a new day

All flags are required. Run from anywhere inside the repository.`

func main() {
	if err := runCLI(os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintf(os.Stderr, "aoc: %v\n", err)
		os.Exit(1)
	}
}

func runCLI(args []string, out io.Writer) error {
	if len(args) == 0 {
		return fmt.Errorf("missing command\n\n%s", usage)
	}

	switch args[0] {
	case "help", "-h", "--help":
		_, _ = fmt.Fprintln(out, usage)
		return nil
	case "init", "new":
	default:
		return fmt.Errorf("unknown command %q\n\n%s", args[0], usage)
	}

	opts, err := parseFlags(args[0], args[1:])
	if errors.Is(err, errHelp) {
		_, _ = fmt.Fprintln(out, usage)
		return nil
	}
	if err != nil {
		return err
	}

	cwd, err := os.Getwd()
	if err != nil {
		return err
	}
	root, err := findRepoRoot(cwd)
	if err != nil {
		return err
	}

	if args[0] == "init" {
		return initYear(root, opts, out)
	}
	return newDay(root, opts, out)
}

// findRepoRoot walks up from dir until it finds the directory containing .git.
func findRepoRoot(dir string) (string, error) {
	for {
		if _, err := os.Stat(filepath.Join(dir, ".git")); err == nil {
			return dir, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", errors.New("not inside a git repository")
		}
		dir = parent
	}
}
