package day3

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestPart1(t *testing.T) {
	input := `987654321111111
811111111111119
234234234234278
818181911112111`
	solution, err := Part1(input)
	require.Nil(t, err)
	require.Equal(t, "357", solution)
}

func TestPart2(t *testing.T) {
	input := `987654321111111
811111111111119
234234234234278
818181911112111`
	solution, err := Part2(input)
	require.Nil(t, err)
	require.Equal(t, "3121910778619", solution)
}
