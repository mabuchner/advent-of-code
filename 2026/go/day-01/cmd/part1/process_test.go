package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestRun(t *testing.T) {
	t.Run("given small input, then returns expected answer", func(t *testing.T) {
		res, err := run("../../assets/input_small.txt")
		assert.NoError(t, err)
		assert.Equal(t, int64(186276), res)
	})

	t.Run("given normal input, then returns expected answer", func(t *testing.T) {
		res, err := run("../../assets/input.txt")
		assert.NoError(t, err)
		assert.Equal(t, int64(399060480), res)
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
