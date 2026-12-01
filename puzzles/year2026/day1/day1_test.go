package day1

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestPart1(t *testing.T) {
	input := `57
57
55
57
76
78
57
45
43
78
43
76
43
78
57
45
57
76
43
43
76`
	solution, err := Part1(input)
	require.Nil(t, err)
	require.Equal(t, "186276", solution)
}

func TestPart2(t *testing.T) {
	input := `57
57
55
57
76
78
57
45
43
78
43
76
43
78
57
45
57
76
43
43
76`
	solution, err := Part2(input)
	require.Nil(t, err)
	require.Equal(t, "193050", solution)
}
