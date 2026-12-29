# Advent of Code 2026 (Go)

My solutions for [Advent of Code 2026](https://adventofcode.com/2026) written in Go.

Run inside a day's directory:

```sh
go test ./...
go test -bench=. ./...
go run ./cmd/part1 | pbcopy
go run ./cmd/part2 | pbcopy
```

## Code Structure

Each day's solution follows a consistent file structure:

```
day-XX/
├── assets/
│   ├── input.txt          # Actual puzzle input
│   └── input_small.txt    # Sample input from puzzle description
└── cmd/
    ├── part1/
    │   ├── main.go          # main and run, rarely changes
    │   ├── process.go       # input, load and process: the puzzle solution
    │   └── process_test.go
    └── part2/
        ├── main.go
        ├── process.go
        └── process_test.go
```

### Function Separation

Each solution is organized into these functions. `main.go` holds the code that
rarely changes, `process.go` the code that is written for each puzzle:

- `main()` (main.go): Entry point that calls run and handles errors
- `run(inputPath string) (int64, error)` (main.go): Orchestrates the solution by calling load and process
- `load(inputPath string) (input, error)` (process.go): Reads and parses the input file into the `input` struct
- `process(in input) (int64, error)` (process.go): Performs the actual computation on the parsed data

The parsed data lives in the `input` struct, so only its fields change from
puzzle to puzzle while the function signatures stay the same.

Separating loading from processing enables accurate benchmarking of the
algorithm's performance. By loading the input once before the benchmark loop,
we can measure only the processing time without including file I/O overhead.

### Tests

Tests are implemented in the `process_test.go` files within each part's directory.
Each test file includes `TestProcess`, which loads the sample and actual inputs
and verifies the results of `process`, and `BenchmarkProcess`, which measures
processing performance.

A freshly bootstrapped day fails its tests on purpose: `process` returns a
"not implemented" error and the expected results are set to `-1` until they
are replaced with the real answers.
