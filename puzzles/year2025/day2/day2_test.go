package day2

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestPart1(t *testing.T) {
	input := `11-22,95-115,998-1012,1188511880-1188511890,222220-222224,1698522-1698528,446443-446449,38593856-38593862,565653-565659,824824821-824824827,2121212118-2121212124`
	solution, err := Part1(input)
	require.Nil(t, err)
	require.Equal(t, "1227775554", solution)
}

func TestPart2(t *testing.T) {
	input := `11-22,95-115,998-1012,1188511880-1188511890,222220-222224,1698522-1698528,446443-446449,38593856-38593862,565653-565659,824824821-824824827,2121212118-2121212124`
	solution, err := Part2(input)
	require.Nil(t, err)
	require.Equal(t, "4174379265", solution)
}
