package day6

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestPart1(t *testing.T) {
	input := `123 328  51 64 
 45 64  387 23 
  6 98  215 314
*   +   *   +  `
	solution, err := Part1(input)
	require.Nil(t, err)
	require.Equal(t, "4277556", solution)
}

func TestPart2(t *testing.T) {
	input := `123 328  51 64 
 45 64  387 23 
  6 98  215 314
*   +   *   +  `
	solution, err := Part2(input)
	require.Nil(t, err)
	require.Equal(t, "3263827", solution)
}
