package main

import (
	"bufio"
	"cmp"
	"fmt"
	"os"
	"strconv"
)

type input struct {
	ids []int64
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
		l := scanner.Text()
		n, err := strconv.ParseInt(l, 10, 64)
		if err != nil {
			return input{}, fmt.Errorf("parse integer: %w", err)
		}
		in.ids = append(in.ids, n)
	}
	if err := scanner.Err(); err != nil {
		return input{}, fmt.Errorf("scan input file: %w", err)
	}

	return in, nil
}

func process(in input) (int64, error) {
	countsMap := make(map[int64]int64, len(in.ids))
	for _, l := range in.ids {
		countsMap[l] += 1
	}

	type idCount struct {
		id    int64
		count int64
	}

	countsSlice := make([]idCount, 0, len(countsMap))
	for id, count := range countsMap {
		countsSlice = append(countsSlice, idCount{id, count})
	}
	// Note: Due to the unspecified iteration order of maps in Go, the result
	// is not 100% deterministic, if there are elements with an equal number
	// of occurrences.

	n := 3
	topN := topNQuickSelect(countsSlice, n, func(a, b idCount) int {
		return cmp.Compare(b.count, a.count)
	})

	res := int64(1)
	for _, v := range topN {
		res *= v.id
	}
	return res, nil
}

func topNQuickSelect[E any](x []E, n int, cmp func(a, b E) int) []E {
	if n < 0 {
		return nil
	}

	if n >= len(x) {
		return x
	}

	left := 0
	right := len(x) - 1

	for left < right {
		// For simplicity we use `right` as the pivot element. To avoid worst
		// case O(n^2) complexity, use random pivot index.
		pivotIdx := right
		pivot := x[pivotIdx]

		storeIdx := left
		for i := left; i < right; i += 1 {
			c := cmp(x[i], pivot)
			if c < 0 {
				x[storeIdx], x[i] = x[i], x[storeIdx]
				storeIdx += 1
			}
		}
		x[storeIdx], x[right] = x[right], x[storeIdx]

		if storeIdx == n {
			break
		}
		if storeIdx < n {
			left = storeIdx + 1
		} else {
			right = storeIdx - 1
		}
	}

	return x[0:n]
}
