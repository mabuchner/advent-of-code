package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestProcess(t *testing.T) {
	t.Run("given small input 5, then returns expected answer", func(t *testing.T) {
		res := loadAndProcess(t, "../../assets/input_small_5.txt")
		assert.Equal(t, int64(32), res)
	})

	t.Run("given small input 6, then returns expected answer", func(t *testing.T) {
		res := loadAndProcess(t, "../../assets/input_small_6.txt")
		assert.Equal(t, int64(33), res)
	})

	t.Run("given small input 7, then returns expected answer", func(t *testing.T) {
		res := loadAndProcess(t, "../../assets/input_small_7.txt")
		assert.Equal(t, int64(55), res)
	})

	t.Run("given small input 8, then returns expected answer", func(t *testing.T) {
		res := loadAndProcess(t, "../../assets/input_small_8.txt")
		assert.Equal(t, int64(103), res)
	})

	t.Run("given normal input, then returns expected answer", func(t *testing.T) {
		res := loadAndProcess(t, "../../assets/input.txt")
		assert.Equal(t, int64(6511), res)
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
