package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestProcess(t *testing.T) {
	t.Run("given small input 11, then returns expected answer", func(t *testing.T) {
		res := loadAndProcess(t, "../../assets/input_small_11.txt")
		assert.Equal(t, int64(1), res)
	})

	t.Run("given small input 12, then returns expected answer", func(t *testing.T) {
		res := loadAndProcess(t, "../../assets/input_small_12.txt")
		assert.Equal(t, int64(1), res)
	})

	t.Run("given small input 13, then returns expected answer", func(t *testing.T) {
		res := loadAndProcess(t, "../../assets/input_small_13.txt")
		assert.Equal(t, int64(1), res)
	})

	t.Run("given small input 14, then returns expected answer", func(t *testing.T) {
		res := loadAndProcess(t, "../../assets/input_small_14.txt")
		assert.Equal(t, int64(1), res)
	})

	t.Run("given small input 15, then returns expected answer", func(t *testing.T) {
		res := loadAndProcess(t, "../../assets/input_small_15.txt")
		assert.Equal(t, int64(6), res)
	})

	t.Run("given small input 16, then returns expected answer", func(t *testing.T) {
		res := loadAndProcess(t, "../../assets/input_small_16.txt")
		assert.Equal(t, int64(6), res)
	})

	t.Run("given small input 17, then returns expected answer", func(t *testing.T) {
		res := loadAndProcess(t, "../../assets/input_small_17.txt")
		assert.Equal(t, int64(5), res)
	})

	t.Run("given small input 18, then returns expected answer", func(t *testing.T) {
		res := loadAndProcess(t, "../../assets/input_small_18.txt")
		assert.Equal(t, int64(196), res)
	})

	t.Run("given normal input, then returns expected answer", func(t *testing.T) {
		res := loadAndProcess(t, "../../assets/input.txt")
		assert.Equal(t, int64(1103), res)
	})
}

func BenchmarkProcess(b *testing.B) {
	in, err := load("../../assets/input.txt")
	if err != nil {
		b.Fatal(err)
	}

	for b.Loop() {
		if _, err := process(in); err != nil {
			b.Fatal(err)
		}
	}
}

func loadAndProcess(t *testing.T, inputPath string) int64 {
	t.Helper()
	in, err := load(inputPath)
	require.NoError(t, err)
	res, err := process(in)
	require.NoError(t, err)
	return res
}
