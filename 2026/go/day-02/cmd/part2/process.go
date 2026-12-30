package main

import (
	"bufio"
	"errors"
	"fmt"
	"os"
)

type input struct {
	instructionCounts [6]int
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

	program := ""
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		if len(program) > 0 {
			return input{}, errors.New("multi-line programs not supported")
		}
		program = scanner.Text()
	}
	if err := scanner.Err(); err != nil {
		return input{}, fmt.Errorf("scan input file: %w", err)
	}

	in := input{}
	for _, c := range program {
		idx, found := wpIndices[c]
		if !found {
			return input{}, fmt.Errorf("unexpected waypoint '%c'", c)
		}
		in.instructionCounts[idx] += 1
	}
	return in, nil
}

func process(in input) (int64, error) {
	currentIdx := 0
	totalDist := int64(0)
	instructionCounts := in.instructionCounts
	for {
		dist := 0
		currentIdx, instructionCounts, dist = nextStep(currentIdx, instructionCounts)
		if dist == 0 {
			break
		}
		totalDist += int64(dist)
	}
	return totalDist, nil
}

func nextStep(currentIdx int, instructionCounts [6]int) (int, [6]int, int) {
	N := len(instructionCounts)

	for dist := N; dist > 0; dist -= 1 {
		nextIdx := (currentIdx + dist) % N
		if instructionCounts[nextIdx] > 0 {
			count := instructionCounts[nextIdx]

			// Going from one waypoint to the same waypoint is always the
			// longest path. Hence, use up all waypoints available waypoints
			// of the same kind at once
			dist += (count - 1) * N
			instructionCounts[nextIdx] = 0

			return nextIdx, instructionCounts, dist
		}
	}

	// No instruction left
	return -1, instructionCounts, 0
}
