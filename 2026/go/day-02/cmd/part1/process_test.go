package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestProcess(t *testing.T) {
	t.Run("given small input 1, then returns expected answer", func(t *testing.T) {
		res := loadAndProcess(t, "../../assets/input_small_1.txt")
		assert.Equal(t, int64(16), res)
	})

	t.Run("given small input 2, then returns expected answer", func(t *testing.T) {
		res := loadAndProcess(t, "../../assets/input_small_2.txt")
		assert.Equal(t, int64(11), res)
	})

	t.Run("given small input 3, then returns expected answer", func(t *testing.T) {
		res := loadAndProcess(t, "../../assets/input_small_3.txt")
		assert.Equal(t, int64(30), res)
	})

	t.Run("given small input 4, then returns expected answer", func(t *testing.T) {
		res := loadAndProcess(t, "../../assets/input_small_4.txt")
		assert.Equal(t, int64(35), res)
	})

	t.Run("given normal input, then returns expected answer", func(t *testing.T) {
		res := loadAndProcess(t, "../../assets/input.txt")
		assert.Equal(t, int64(3958), res)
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
