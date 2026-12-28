package main

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"strconv"
)

const digitCount = 100

func run(inputPath string) (int64, error) {
	input, err := load(inputPath)
	if err != nil {
		return 0, err
	}
	return process(input), nil
}

func load(inputPath string) ([]int64, error) {
	file, err := os.Open(inputPath)
	if err != nil {
		return nil, fmt.Errorf("open input file: %w", err)
	}
	defer func() { _ = file.Close() }()

	dists := make([]int64, 0, 5000)
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()
		if len(line) < 2 {
			return nil, errors.New("line too short")
		}

		dir := line[0]
		if dir != 'L' && dir != 'R' {
			return nil, errors.New("unexpected direction")
		}

		dist, err := strconv.ParseInt(line[1:], 10, 64)
		if err != nil {
			return nil, fmt.Errorf("parse distance: %w", err)
		}

		if dir == 'L' {
			dist = -dist
		}

		dists = append(dists, dist)
	}
	if scanner.Err() != nil {
		return nil, fmt.Errorf("scan error: %w", scanner.Err())
	}

	return dists, nil
}

func process(dists []int64) int64 {
	pos := int64(digitCount / 2)
	count := int64(0)

	for _, dist := range dists {
		if dist > 0 {
			// Moving right: count full rotations, then check for wrap
			count += dist / digitCount
			pos += dist % digitCount
			if pos >= digitCount {
				pos -= digitCount
				count += 1
			}
		} else {
			// Moving left: count full rotations, then check for wrap
			absDist := -dist
			count += absDist / digitCount
			oldPos := pos
			pos -= absDist % digitCount
			if pos <= 0 {
				if pos < 0 {
					pos += digitCount
				}
				if oldPos != 0 {
					count += 1
				}
			}
		}
	}

	return count
}
