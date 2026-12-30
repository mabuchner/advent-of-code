package main

import (
	"bufio"
	"fmt"
	"os"
)

type input struct {
	m [][]rune
}

const treeRune = '#'

func load(inputPath string) (input, error) {
	file, err := os.Open(inputPath)
	if err != nil {
		return input{}, fmt.Errorf("open input file: %w", err)
	}
	defer func() { _ = file.Close() }()

	var in input
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		l := scanner.Text()
		row := make([]rune, 0, len(l))
		for _, c := range l {
			row = append(row, c)
		}
		in.m = append(in.m, row)
	}
	if err := scanner.Err(); err != nil {
		return input{}, fmt.Errorf("scan input file: %w", err)
	}

	return in, nil
}

func process(in input) (int64, error) {
	h := len(in.m)
	if h <= 0 {
		return 0, nil
	}

	w := len(in.m[0])
	if w <= 0 {
		return 0, nil
	}

	squareCount := int64(0)
	for minY, row := range in.m {
		for minX := range row {
			// c0--c1
			// |    |
			// c3--c2

			c0 := in.m[minY][minX]
			if c0 != treeRune {
				continue
			}

			for i := 1; (minX+i) < w && (minY+i) < h; i += 1 {
				maxX := minX + i
				maxY := minY + i

				c1 := in.m[minY][maxX]
				if c1 != treeRune {
					continue
				}

				c2 := in.m[maxY][maxX]
				if c2 != treeRune {
					continue
				}

				c3 := in.m[maxY][minX]
				if c3 != treeRune {
					continue
				}

				squareCount += 1
			}
		}
	}

	return squareCount, nil
}
