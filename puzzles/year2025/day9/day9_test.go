package day9

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestPart1(t *testing.T) {
	input := `7,1
11,1
11,7
9,7
9,5
2,5
2,3
7,3`
	solution, err := Part1(input)
	require.Nil(t, err)
	require.Equal(t, "50", solution)
}

func TestPart2(t *testing.T) {
	input := `7,1
11,1
11,7
9,7
9,5
2,5
2,3
7,3`
	solution, err := Part2(input)
	require.Nil(t, err)
	require.Equal(t, "24", solution)
}
