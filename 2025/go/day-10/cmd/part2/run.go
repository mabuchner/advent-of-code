package main

import (
	"bufio"
	"errors"
	"fmt"
	"math"
	"os"
	"strconv"
	"strings"
	"unsafe"
)

func run(inputPath string) (int64, error) {
	input, err := load(inputPath)
	if err != nil {
		return 0, err
	}

	res, err := process(input)
	if err != nil {
		return 0, err
	}
	return res, nil
}

type config struct {
	buttons       [][]int64
	joltageLevels []int64
}

func load(inputPath string) ([]config, error) {
	file, err := os.Open(inputPath)
	if err != nil {
		return nil, fmt.Errorf("open input file: %w", err)
	}
	defer func() { _ = file.Close() }()

	configs := []config{}
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()

		// Split input into lights, buttons and joltage requirements
		strs := strings.Split(line, " ")
		if len(strs) < 3 {
			return nil, errors.New("unexpected input length")
		}

		// Parse buttons
		buttonStrs := strs[1 : len(strs)-1]
		buttons := make([][]int64, 0, len(buttonStrs))
		for _, buttonStr := range buttonStrs {
			if len(buttonStr) < 3 {
				return nil, errors.New("unexpected button length")
			}

			effectsStr := buttonStr[1 : len(buttonStr)-1]

			button := []int64{}
			for s := range strings.SplitSeq(effectsStr, ",") {
				index, err := strconv.ParseInt(s, 10, 64)
				if err != nil {
					return nil, fmt.Errorf("parse buttoneffects: %w", err)
				}
				button = append(button, index)
			}

			buttons = append(buttons, button)
		}

		// Parse joltage levels
		joltageLevelsStr := strs[len(strs)-1]
		if len(joltageLevelsStr) < 3 {
			return nil, errors.New("unexpected joltage length")
		}
		joltageLevelsStr = joltageLevelsStr[1 : len(joltageLevelsStr)-1]
		joltageLevels := []int64{}
		for s := range strings.SplitSeq(joltageLevelsStr, ",") {
			joltageLevel, err := strconv.ParseInt(s, 10, 64)
			if err != nil {
				return nil, fmt.Errorf("parse parse joltage: %w", err)
			}
			joltageLevels = append(joltageLevels, joltageLevel)
		}

		configs = append(configs, config{
			buttons:       buttons,
			joltageLevels: joltageLevels,
		})
	}
	if scanner.Err() != nil {
		return nil, fmt.Errorf("scan error: %w", scanner.Err())
	}
	fmt.Printf("c=%v\n", configs)

	return configs, nil
}

func process(configs []config) (int64, error) {
	res := int64(0)
	for _, c := range configs {
		buttonPresses, err := findMinButtonPresses(c)
		if err != nil {
			return 0, err
		}
		res += buttonPresses
	}
	return res, nil
}

func findMinButtonPresses(c config) (int64, error) {
	if len(c.joltageLevels) == 0 {
		return 0, nil
	}

	// Determine the maximum each button can be pressed
	maxButtonPresses := make([]int64, len(c.buttons))
	for buttonIndex, button := range c.buttons {
		maxPresses := int64(math.MaxInt64)
		for _, effect := range button {
			level := c.joltageLevels[effect]
			maxPresses = min(maxPresses, level)
		}
		maxButtonPresses[buttonIndex] = maxPresses
	}
	fmt.Printf("maxbuttonPresses=%v\n", maxButtonPresses)

	// Try buttons in breadth-first order until
	// we found the expected joltage level configuration

	type queueElement struct {
		maxButtonPresses []int64
		joltageLevels    []int64
		buttonPresses    int64
	}

	queue := []queueElement{
		{
			maxButtonPresses: maxButtonPresses,
			joltageLevels:    make([]int64, len(c.joltageLevels)),
			buttonPresses:    0,
		},
	}

	visited := map[string]struct{}{}

	makeKey := func(e *queueElement) string {
		buf := make([]byte, 0, 2028)

		for _, maxPress := range e.maxButtonPresses {
			buf = strconv.AppendInt(buf, maxPress, 10)
			buf = append(buf, ',')
		}
		buf = append(buf, '|')

		for _, level := range e.joltageLevels {
			buf = strconv.AppendInt(buf, level, 10)
		}
		buf = append(buf, '|')

		buf = strconv.AppendInt(buf, e.buttonPresses, 10)

		return unsafe.String(&buf[0], len(buf))
	}

	for len(queue) > 0 {
		e := queue[0]
		queue = queue[1:]

		key := makeKey(&e)
		if _, found := visited[key]; found {
			continue
		}
		visited[key] = struct{}{}

		// Correct joltage levels?
		equal := true
		for i, expectedLevel := range c.joltageLevels {
			actualLevel := e.joltageLevels[i]
			if actualLevel != expectedLevel {
				equal = false
				break
			}
		}
		if equal {
			return e.buttonPresses, nil
		}

		for buttonIndex, button := range c.buttons {
			// Determine new max button presses
			newMaxButtonPresses := make([]int64, len(e.maxButtonPresses))
			copy(newMaxButtonPresses, e.maxButtonPresses)
			newMaxButtonPresses[buttonIndex] =
				newMaxButtonPresses[buttonIndex] - 1
			// Button pressed too many times?
			if newMaxButtonPresses[buttonIndex] < 0 {
				continue
			}

			// Determine new joltage levels
			newJoltageLevels := make([]int64, len(e.joltageLevels))
			copy(newJoltageLevels, e.joltageLevels)
			for _, effect := range button {
				newJoltageLevels[effect] += 1
			}

			queue = append(queue, queueElement{
				maxButtonPresses: newMaxButtonPresses,
				joltageLevels:    newJoltageLevels,
				buttonPresses:    e.buttonPresses + 1,
			})
		}
	}

	return 0, errors.New("no solution")
}
