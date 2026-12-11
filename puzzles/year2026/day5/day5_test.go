package day5

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestCalc(t *testing.T) {
	testcases := map[string]string{
		"0D[3]":                   "3",
		"0D[3] [3]":               "33",
		"0D[*11]":                 "0",
		"123D[*11]":               "1353",
		"118D[/7]":                "16",
		"118D[/7] [/7]":           "2",
		"101D[1->8]":              "808",
		"0D[0->8]":                "8",
		"123D[oct]":               "173",
		"123D[oct] [oct]":         "255",
		"26D[bksp]":               "2",
		"26D[bksp] [bksp]":        "0",
		"26D[bksp] [bksp] [bksp]": "0",
		"0D[9] [oct] [/2]":        "5",
	}
	for input, expected := range testcases {
		parts := strings.Split(input, "D")
		require.Equal(t, expected, calc(parts[0], strings.Fields(parts[1])), input)
	}
}

func TestPart1(t *testing.T) {
	input := "[9] [*9] [/2] [1->9] [oct] [bksp]"
	solution, err := Part1(input)
	require.Nil(t, err)
	require.Equal(t, "4268", solution)
}

func TestPart2(t *testing.T) {
	input := "[9] [*9] [/2] [1->9] [oct] [bksp]"
	solution, err := Part2(input)
	require.Nil(t, err)
	require.Equal(t, "35332647", solution)
}
