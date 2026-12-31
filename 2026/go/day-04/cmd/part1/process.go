package main

import (
	"bufio"
	"fmt"
	"math"
	"os"
)

type input struct {
	lines []string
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

	var in input
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		l := scanner.Text()
		for _, c := range l {
			if c == wildColor {
				continue
			}
			if _, ok := colors[c]; !ok {
				return input{}, fmt.Errorf("unexpected color '%c'", c)
			}
		}
		in.lines = append(in.lines, l)
	}
	if err := scanner.Err(); err != nil {
		return input{}, fmt.Errorf("scan input file: %w", err)
	}

	return in, nil
}

func process(in input) (int64, error) {
	res := int64(0)
	for _, l := range in.lines {
		// Use brute force, which is manageable for the given input lengths.
		// There are at most 6 different colors and the input has a maximum
		// length of 8. We only treat colors, which appear in the input as
		// candidates for the placeholders. The maximum number of candidates
		// is therefore 4^4 (256) for an input with 4 different colors and 4
		// placeholders. Other combinations result in fewer candidates
		// (3 colors + 5 placeholders = 3^5 = 243,
		// 5 colors + 3 placeholders = 5^3 = 125)

		options := getColorOptions(l)

		// All wild?
		if len(options) == 0 {
			options = append(options, 'r')
		}

		all := genAll([]rune(l), options, []string{})

		minLen := math.MaxInt64
		for _, a := range all {
			printLen := getMinPrintLen(a)
			minLen = min(minLen, printLen)
		}
		res += int64(minLen)
	}

	return res, nil
}

func getColorOptions(l string) []rune {
	m := make(map[rune]struct{}, len(l))
	for _, c := range l {
		m[c] = struct{}{}
	}

	res := make([]rune, 0, len(m))
	for k := range m {
		if k != wildColor {
			res = append(res, k)
		}
	}
	return res
}

func genAll(l []rune, options []rune, res []string) []string {
	hasWild := false
	for i, c := range l {
		if c == wildColor {
			hasWild = true
			for _, o := range options {
				l[i] = o
				res = genAll(l, options, res)
			}
			l[i] = wildColor
			break
		}
	}

	if !hasWild {
		res = append(res, string(l))
	}

	return res
}

func getMinPrintLen(l string) int {
	N := len(l)
	for minLen := 1; minLen < N; minLen += 1 {
		match := true
		for j := minLen; j < N; j += 1 {
			if l[j] != l[j%minLen] {
				match = false
				break
			}
		}
		if match {
			return minLen
		}
	}
	return N
}
