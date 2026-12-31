package main

import (
	"bufio"
	"fmt"
	"os"
)

type input struct {
	line []rune
}

var colors = map[rune]struct{}{
	'r': struct{}{},
	'o': struct{}{},
	'y': struct{}{},
	'g': struct{}{},
	'b': struct{}{},
	'v': struct{}{},
}

const wildColor = '?'

func load(inputPath string) (input, error) {
	file, err := os.Open(inputPath)
	if err != nil {
		return input{}, fmt.Errorf("open input file: %w", err)
	}
	defer func() { _ = file.Close() }()

	scanner := bufio.NewScanner(file)
	line := []rune{}
	for scanner.Scan() {
		l := scanner.Text()
		for _, c := range l {
			line = append(line, c)
			if _, ok := colors[c]; c != wildColor && !ok {
				return input{}, fmt.Errorf("unexpected color '%c'", c)
			}
		}
	}
	if err := scanner.Err(); err != nil {
		return input{}, fmt.Errorf("scan input file: %w", err)
	}

	in := input{
		line: line,
	}

	return in, nil
}

func process(in input) (int64, error) {
	l := in.line
	N := len(l)

	// Try different lengths (colCount) to "split" the input over multiple
	// rows (rowCount) until we found a solution in which each row matches
	// the colors and placeholders from the previous rows.
	for colCount := 1; colCount <= N; colCount += 1 {
		rowCount := ((N + (colCount - 1)) / colCount) // (adding colCount-1 to round up)

		matched := true
		for col := 0; col < colCount; col += 1 {
			expectedColor := l[col]

			rowsMatched := true
			for row := 1; row < rowCount; row += 1 {
				idx := (row * colCount) + col

				// Out of bounds indices are expected at the end of the input,
				// since the number of colors might not be evenly divisible
				// by the number of columns. We can just ignore it.
				if idx >= N {
					continue
				}

				color := l[idx]

				if color == wildColor {
					continue
				}

				if color == expectedColor {
					continue
				}

				if expectedColor == wildColor {
					expectedColor = color
					continue
				}

				// Mismatching colors
				rowsMatched = false
				break
			}

			if !rowsMatched {
				matched = false
				break
			}
		}

		// The first matching solution is the final answer, since it's the
		// shortest solution
		if matched {
			return int64(colCount), nil
		}
	}

	return 0, nil
}
