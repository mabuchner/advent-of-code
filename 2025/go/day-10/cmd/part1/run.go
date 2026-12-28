package main

import (
	"bufio"
	"errors"
	"fmt"
	"math/bits"
	"os"
	"strconv"
	"strings"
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
	lights  uint64
	buttons []uint64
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

		// Parse lights (store lights as binary digits in reverse order)
		lightsStr := strs[0]
		if len(lightsStr) < 3 {
			return nil, errors.New("unexpected lights length")
		}
		lightsStr = lightsStr[1 : len(lightsStr)-1]
		lights := uint64(0)
		for i := len(lightsStr) - 1; i >= 0; i -= 1 {
			lights <<= 1
			if lightsStr[i] == '#' {
				lights |= 1
			}
		}

		// Parse buttons (store buttons as binary digits)
		buttonStrs := strs[1 : len(strs)-1]
		buttons := make([]uint64, 0, len(buttonStrs))
		for _, buttonStr := range buttonStrs {
			if len(buttonStr) < 3 {
				return nil, errors.New("unexpected button length")
			}

			effectsStr := buttonStr[1 : len(buttonStr)-1]

			button := uint64(0)
			for s := range strings.SplitSeq(effectsStr, ",") {
				index, err := strconv.ParseInt(s, 10, 64)
				if err != nil {
					return nil, fmt.Errorf("parse buttoneffects: %w", err)
				}
				button |= 1 << index
			}

			buttons = append(buttons, button)
		}

		configs = append(configs, config{
			lights:  lights,
			buttons: buttons,
		})
	}
	if scanner.Err() != nil {
		return nil, fmt.Errorf("scan error: %w", scanner.Err())
	}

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
	if c.lights == 0 {
		return 0, nil
	}

	// Try buttons in breadth-first order until
	// we found the expected light configuration

	type queueElement struct {
		lastButton    uint64
		lights        uint64
		buttonPresses int64
	}

	queue := []queueElement{
		{
			lastButton:    uint64(0),
			lights:        uint64(0),
			buttonPresses: 0,
		},
	}

	// Calculate how many different light values there are
	lightsLeadingZeros := bits.LeadingZeros64(c.lights)
	buttonsMinLeadingZeros := 64
	for _, button := range c.buttons {
		buttonsMinLeadingZeros = min(
			buttonsMinLeadingZeros,
			bits.LeadingZeros64(button),
		)
	}
	minLeadingZeros := min(lightsLeadingZeros, buttonsMinLeadingZeros)
	highestBitIndex := 64 - minLeadingZeros
	maxLightNum := 1 << highestBitIndex

	visited := make([][]bool, len(c.buttons))
	for buttonIndex := range c.buttons {
		visited[buttonIndex] = make([]bool, maxLightNum)
	}

	for len(queue) > 0 {
		e := queue[0]
		queue = queue[1:]

		if e.lights == c.lights {
			return e.buttonPresses, nil
		}

		for buttonIndex, button := range c.buttons {
			// Don't press the same button twice, because it will just go back
			// to the previous state
			if button == e.lastButton {
				continue
			}

			// Avoid repeatedly pressing the same button for the same
			// light configuration
			if visited[buttonIndex][e.lights] {
				continue
			}
			visited[buttonIndex][e.lights] = true

			queue = append(queue, queueElement{
				lastButton:    button,
				lights:        e.lights ^ button, // XOR to toggle the lights
				buttonPresses: e.buttonPresses + 1,
			})
		}
	}

	return 0, errors.New("no solution")
}
