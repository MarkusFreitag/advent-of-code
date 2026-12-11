package day6

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestPart1(t *testing.T) {
	input := `7-8
6-9,8
1-4,6
5-7,6,2
9-2,4
3-1
8-3`
	solution, err := Part1(input)
	require.Nil(t, err)
	require.Equal(t, "6", solution)
}

func TestPart2(t *testing.T) {
	input := `7-8
6-9,8
1-4,6
5-7,6,2
9-2,4
3-1
8-3`
	solution, err := Part2(input)
	require.Nil(t, err)
	require.Equal(t, "", solution)
}
