package main

import (
	"bufio"
	"errors"
	"fmt"
	"os"
)

type input struct {
	program string
}

var wpIndices = map[rune]int{
	'r': 0,
	'o': 1,
	'y': 2,
	'g': 3,
	'b': 4,
	'v': 5,
}

func load(inputPath string) (input, error) {
	file, err := os.Open(inputPath)
	if err != nil {
		return input{}, fmt.Errorf("open input file: %w", err)
	}
	defer func() { _ = file.Close() }()

	var in input
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		if len(in.program) > 0 {
			return input{}, errors.New("multi-line programs not supported")
		}

		program := scanner.Text()
		for _, c := range program {
			if _, found := wpIndices[c]; !found {
				return input{}, fmt.Errorf("unexpected waypoint '%c'", c)
			}
		}
		in.program = program
	}
	if err := scanner.Err(); err != nil {
		return input{}, fmt.Errorf("scan input file: %w", err)
	}

	return in, nil
}

var fromToWPDists = initFromToWPDists()

func process(in input) (int64, error) {
	currentWP := 'r'
	totalDist := int64(0)
	for _, toWP := range in.program {
		dist := fromToWPDists[currentWP][toWP]
		totalDist += int64(dist)
		currentWP = toWP
	}
	return totalDist, nil
}

func initFromToWPDists() map[rune]map[rune]int {
	wpPattern := [...]rune{'r', 'o', 'y', 'g', 'b', 'v'}

	lut := map[rune]map[rune]int{}
	for i, fromWP := range wpPattern {
		toDists := make(map[rune]int, len(wpPattern))

		for dist := 1; dist <= len(wpPattern); dist += 1 {
			toIdx := (i + dist) % len(wpPattern)
			toWP := wpPattern[toIdx]
			toDists[toWP] = dist
		}

		lut[fromWP] = toDists
	}

	return lut
}
