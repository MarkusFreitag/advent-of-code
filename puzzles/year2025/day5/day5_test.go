package day5

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestPart1(t *testing.T) {
	input := `3-5
10-14
16-20
12-18

1
5
8
11
17
32`
	solution, err := Part1(input)
	require.Nil(t, err)
	require.Equal(t, "3", solution)
}

func TestPart2(t *testing.T) {
	input := `3-5
10-14
16-20
12-18

1
5
8
11
17
32`
	solution, err := Part2(input)
	require.Nil(t, err)
	require.Equal(t, "14", solution)
}
