package main

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// newRepo creates an empty fake repository and changes into it.
func newRepo(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	if err := os.Mkdir(filepath.Join(root, ".git"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Chdir(root)
	return root
}

func runOK(t *testing.T, args ...string) string {
	t.Helper()
	var out bytes.Buffer
	if err := runCLI(args, &out); err != nil {
		t.Fatalf("aoc %s: %v", strings.Join(args, " "), err)
	}
	return out.String()
}

func readFile(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestFlagValidation(t *testing.T) {
	tests := []struct {
		name    string
		args    []string
		wantErr string
	}{
		{
			"given no command, when aoc is run, then fails with missing command",
			nil,
			"missing command",
		},
		{
			"given unknown command, when aoc is run, then fails with unknown command",
			[]string{"bogus"},
			`unknown command "bogus"`,
		},
		{
			"given init without flags, when aoc is run, then lists missing flags",
			[]string{"init"},
			"missing required flags: --year, --lang",
		},
		{
			"given new with only year, when aoc is run, then lists missing flags",
			[]string{"new", "--year", "2026"},
			"missing required flags: --day, --lang",
		},
		{
			"given day 26, when new is run, then fails with invalid day",
			[]string{"new", "--year", "2026", "--day", "26", "--lang", "go"},
			"invalid day 26",
		},
		{
			"given year 2014, when new is run, then fails with invalid year",
			[]string{"new", "--year", "2014", "--day", "1", "--lang", "go"},
			"invalid year 2014",
		},
		{
			"given unknown language, when init is run, then fails with unsupported language",
			[]string{"init", "--year", "2026", "--lang", "cobol"},
			`unsupported language "cobol"`,
		},
		{
			"given extra argument, when init is run, then fails with unexpected arguments",
			[]string{"init", "--year", "2026", "--lang", "go", "extra"},
			"unexpected arguments: extra",
		},
		{
			"given day flag, when init is run, then fails with undefined flag",
			[]string{"init", "--day", "1"},
			"flag provided but not defined: -day",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			newRepo(t)
			err := runCLI(tt.args, &bytes.Buffer{})
			if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
				t.Fatalf("got error %v, want it to contain %q", err, tt.wantErr)
			}
		})
	}
}

func TestInitGo(t *testing.T) {
	t.Run("given empty repository, then creates workflow and readme", func(t *testing.T) {
		root := newRepo(t)
		runOK(t, "init", "--year", "2026", "--lang", "go")

		workflow := readFile(t, filepath.Join(root, ".github/workflows/2026-go-ci.yml"))
		for _, want := range []string{"name: 2026 Go CI", "'2026/go/**'", "find 2026/go", "${{ matrix.day }}"} {
			if !strings.Contains(workflow, want) {
				t.Errorf("workflow does not contain %q", want)
			}
		}
		readme := readFile(t, filepath.Join(root, "2026/go/readme.md"))
		if !strings.HasPrefix(readme, "# Advent of Code 2026 (Go)") {
			t.Errorf("unexpected readme heading: %q", strings.SplitN(readme, "\n", 2)[0])
		}
	})

	t.Run("given existing readme, then keeps the readme", func(t *testing.T) {
		root := newRepo(t)
		readme := filepath.Join(root, "2026/go/readme.md")
		if err := os.MkdirAll(filepath.Dir(readme), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(readme, []byte("mine"), 0o644); err != nil {
			t.Fatal(err)
		}

		out := runOK(t, "init", "--year", "2026", "--lang", "go")

		if !strings.Contains(out, "skipped 2026/go/readme.md") {
			t.Errorf("expected readme to be skipped, got:\n%s", out)
		}
		if got := readFile(t, readme); got != "mine" {
			t.Errorf("readme was overwritten: %q", got)
		}
	})
}

func TestNewGo(t *testing.T) {
	t.Run("given empty repository, then creates day files", func(t *testing.T) {
		root := newRepo(t)
		runOK(t, "new", "--year", "2026", "--day", "3", "--lang", "go")

		dayDir := filepath.Join(root, "2026/go/day-03")
		for _, f := range []string{
			"go.mod", "go.sum", "assets/input.txt", "assets/input_small.txt",
			"cmd/part1/main.go", "cmd/part1/process.go", "cmd/part1/process_test.go",
			"cmd/part2/main.go", "cmd/part2/process.go", "cmd/part2/process_test.go",
		} {
			if _, err := os.Stat(filepath.Join(dayDir, f)); err != nil {
				t.Errorf("missing %s: %v", f, err)
			}
		}
		if gomod := readFile(t, filepath.Join(dayDir, "go.mod")); !strings.HasPrefix(gomod, "module github.com/mabuchner/advent-of-code/2026/go/day-03\n") {
			t.Errorf("unexpected go.mod:\n%s", gomod)
		}
	})

	t.Run("given existing day, then refuses to overwrite it", func(t *testing.T) {
		newRepo(t)
		runOK(t, "new", "--year", "2026", "--day", "3", "--lang", "go")

		err := runCLI([]string{"new", "--year", "2026", "--day", "3", "--lang", "go"}, &bytes.Buffer{})

		if err == nil || !strings.Contains(err.Error(), "refusing to overwrite") {
			t.Fatalf("expected overwrite error, got %v", err)
		}
	})

	t.Run("given subdirectory of repository, then creates day relative to repository root", func(t *testing.T) {
		root := newRepo(t)
		sub := filepath.Join(root, "2026", "go")
		if err := os.MkdirAll(sub, 0o755); err != nil {
			t.Fatal(err)
		}
		t.Chdir(sub)

		runOK(t, "new", "--year", "2026", "--day", "1", "--lang", "go")

		if _, err := os.Stat(filepath.Join(root, "2026/go/day-01/go.mod")); err != nil {
			t.Fatalf("day not created relative to repository root: %v", err)
		}
	})

	t.Run("given new day, when its tests are run, then they fail as not implemented", func(t *testing.T) {
		if testing.Short() {
			t.Skip("skipping build of the generated project in short mode")
		}
		root := newRepo(t)
		runOK(t, "new", "--year", "2026", "--day", "3", "--lang", "go")
		dayDir := filepath.Join(root, "2026/go/day-03")

		if out, err := exec.Command("gofmt", "-l", dayDir).CombinedOutput(); err != nil || len(out) > 0 {
			t.Errorf("gofmt -l: err=%v, unformatted:\n%s", err, out)
		}
		vet := exec.Command("go", "vet", "./...")
		vet.Dir = dayDir
		if out, err := vet.CombinedOutput(); err != nil {
			t.Fatalf("go vet: %v\n%s", err, out)
		}
		test := exec.Command("go", "test", "./...")
		test.Dir = dayDir
		out, err := test.CombinedOutput()
		if err == nil {
			t.Fatalf("expected generated tests to fail, got:\n%s", out)
		}
		if !strings.Contains(string(out), "not implemented") {
			t.Errorf("expected 'not implemented' failure, got:\n%s", out)
		}
	})
}
