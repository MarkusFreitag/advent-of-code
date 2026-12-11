package day3

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestPart1(t *testing.T) {
	testcases := map[string]string{
		`#...#
.....
.....
.....
#...#`: "1",
		`.#..#
.....
.....
.#..#
.....`: "1",
		`.....
.....
.##..
.##..
.....`: "1",
		`#.###
.##.#
##.##
.#.#.
.##.#`: "1",
		`#..#
.##.
.##.
#..#`: "2",
		`#...#
.....
..#.#
.....
#.#.#`: "2",
		`#...#..
.......
..#...#
.......
#...#..
.......
..#...#`: "2",
		`.##..
.##.#
.....
#.##.
..##.`: "2",
		`#.#.#
.....
#.#.#
.....
#.#.#`: "5",
		`#####
#####
#####
#####
#####`: "30",
	}
	for input, expected := range testcases {
		solution, err := Part1(input)
		require.Nil(t, err)
		require.Equal(t, expected, solution)
	}
}

func TestPart2(t *testing.T) {
	testcases := map[string]string{
		`#...#
.....
.....
.....
#...#`: "1",
		`.#...
....#
.....
#....
...#.`: "1",
		`..#..
.....
#...#
.....
..#..`: "1",
		`....#..
.......
#......
.......
......#
.......
..#....`: "1",
		`#..#..#
.......
.......
#..#..#
.......
.......
#..#..#`: "6",
		`..#....
....#..
.#....#
...#...
#....#.
..#....
....#..`: "6",
		`#.###
.##.#
##.##
.#.#.
.##.#`: "5",
		`#######
#######
#######
#######
#######
#######
#######`: "196",
	}
	for input, expected := range testcases {
		solution, err := Part2(input)
		require.Nil(t, err)
		require.Equal(t, expected, solution)
	}
}
