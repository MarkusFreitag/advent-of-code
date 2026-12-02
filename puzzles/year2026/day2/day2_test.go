package day2

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPart1(t *testing.T) {
	testcases := map[string]string{
		"obbvb":  "16",
		"roygbv": "11",
		"vbgyor": "30",
		"vvvvvv": "35",
	}
	for input, expected := range testcases {
		solution, err := Part1(input)
		require.Nil(t, err)
		require.Equal(t, expected, solution)
	}
}

func TestPart2(t *testing.T) {
	testcases := map[string]string{
		"rybryb":             "32",
		"vrvbvg":             "33",
		"groovyyoyo":         "55",
		"roygbvroygbvroygbv": "103",
	}
	for input, expected := range testcases {
		solution, err := Part2(input)
		require.Nil(t, err)
		assert.Equal(t, expected, solution)
	}
}
