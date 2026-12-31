package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestProcess(t *testing.T) {
	t.Run("given small input, then returns expected answer", func(t *testing.T) {
		res := loadAndProcess(t, "../../assets/input_small_1.txt")
		assert.Equal(t, int64(16), res, "16 = 3 + 2 + 5 + 4 + 1 + 1")
	})

	t.Run("given normal input, then returns expected answer", func(t *testing.T) {
		res := loadAndProcess(t, "../../assets/input.txt")
		assert.Equal(t, int64(8119), res)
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
