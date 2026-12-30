package main

import (
	"bufio"
	"fmt"
	"os"
)

type input struct {
	m             [][]rune
	treePositions [][2]int
}

const treeRune = '#'

func load(inputPath string) (input, error) {
	file, err := os.Open(inputPath)
	if err != nil {
		return input{}, fmt.Errorf("open input file: %w", err)
	}
	defer func() { _ = file.Close() }()

	scanner := bufio.NewScanner(file)
	in := input{}
	y := 0
	for scanner.Scan() {
		l := scanner.Text()
		row := make([]rune, 0, len(l))
		for x, c := range l {
			row = append(row, c)

			if c == treeRune {
				in.treePositions = append(in.treePositions, [2]int{x, y})
			}
		}
		in.m = append(in.m, row)

		y += 1
	}
	if err := scanner.Err(); err != nil {
		return input{}, fmt.Errorf("scan input file: %w", err)
	}

	return in, nil
}

func process(in input) (int64, error) {
	squareCount := int64(0)
	for i, treePos := range in.treePositions {
		//     p0
		//    .#...
		//    ....# p1
		//    .....
		// p3 #....
		//    ...#.
		//       p2
		//
		// v0 := vector from p0 to p1
		// v1 := vector from p0 to p3 (vector v0 rotated by 90 degrees)

		p0 := treePos

		for j := i + 1; j < len(in.treePositions); j += 1 {
			p1 := in.treePositions[j]

			// Only look at other trees to the bottom right to avoid counting
			// the same square more than once.
			if p1[0] < p0[0] || p1[1] <= p0[1] {
				continue
			}

			// Vector from p0 to p1
			v0 := [2]int{
				p1[0] - p0[0],
				p1[1] - p0[1],
			}

			// Vector from p0 to p3 (v0 rotated by 90 degrees)
			v1 := [2]int{
				-v0[1],
				v0[0],
			}

			// p3 = p0 + v1
			p3 := [2]int{
				p0[0] + v1[0],
				p0[1] + v1[1],
			}
			if !isTree(p3, in.m) {
				continue
			}

			// p2 = p1 + v1
			p2 := [2]int{
				p1[0] + v1[0],
				p1[1] + v1[1],
			}
			if !isTree(p2, in.m) {
				continue
			}

			squareCount += 1
		}
	}

	return squareCount, nil
}

func isTree(p [2]int, m [][]rune) bool {
	h := len(m)
	if h <= 0 {
		return false
	}

	w := len(m[0])
	if w <= 0 {
		return false
	}

	if p[0] < 0 || p[0] >= w ||
		p[1] < 0 || p[1] >= h {
		return false
	}

	return m[p[1]][p[0]] == treeRune
}
