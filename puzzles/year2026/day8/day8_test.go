package day8

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestPart1(t *testing.T) {
	input := `Seed: abcde
Password start: 60
Password length: 8`
	solution, err := Part1(input)
	require.Nil(t, err)
	require.Equal(t, "dceacbed", solution)
}

func TestPart2(t *testing.T) {
	input := `Seed: abcde
Password start: 60
Password length: 8`
	solution, err := Part2(input)
	require.Nil(t, err)
	require.Equal(t, "edebcaac", solution)
}
