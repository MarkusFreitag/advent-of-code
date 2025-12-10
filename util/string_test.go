package util_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/MarkusFreitag/advent-of-code/util"
)

func TestStringReverse(t *testing.T) {
	testcases := map[string]string{
		"abab": "baba",
		"abba": "abba",
	}
	for input, expected := range testcases {
		require.Equal(t, expected, util.StringReverse(input))
	}
}

func TestStringPadLeft(t *testing.T) {
	testcases := map[string]string{
		"1":     "0001",
		"1010":  "1010",
		"11111": "1111",
	}
	for input, expected := range testcases {
		require.Equal(t, expected, util.StringPadLeft(input, "0", 4))
	}
}

func TestStringPadRight(t *testing.T) {
	testcases := map[string]string{
		"1":     "1000",
		"1010":  "1010",
		"11111": "1111",
	}
	for input, expected := range testcases {
		require.Equal(t, expected, util.StringPadRight(input, "0", 4))
	}
}

func TestStringToStrings(t *testing.T) {
	slice := util.StringToStrings("a")
	require.Equal(t, 1, len(slice))
	require.Equal(t, "a", slice[0])

	slice = util.StringToStrings("abc")
	require.Equal(t, 3, len(slice))
	require.Equal(t, "a", slice[0])
	require.Equal(t, "b", slice[1])
	require.Equal(t, "c", slice[2])
}

func TestStringSorter(t *testing.T) {
	testcases := map[string]string{
		"a":   "a",
		"abc": "abc",
		"zoa": "aoz",
	}
	for input, expected := range testcases {
		require.Equal(t, expected, util.StringSorter(input))
	}
}

func TestStringContainsAny(t *testing.T) {
	require.True(t, util.StringContainsAny("abc", "a"))
	require.True(t, util.StringContainsAny("abc", "a", "b"))
	require.True(t, util.StringContainsAny("abc", "d", "b"))
	require.False(t, util.StringContainsAny("abc", "d"))
}

func TestStringTally(t *testing.T) {
	require.Equal(t, map[string]int{"a": 2, "b": 2, "c": 1, "d": 2, "E": 1, "A": 1}, util.StringTally("abcddEaAb"))
}

func TestStringDiff(t *testing.T) {
	require.Equal(t, -1, util.StringDiff("abc", "a"))
	require.Equal(t, -1, util.StringDiff("a", "abc"))
	require.Equal(t, 0, util.StringDiff("abc", "abc"))
	require.Equal(t, 1, util.StringDiff("abb", "abc"))
	require.Equal(t, 2, util.StringDiff("aaa", "abc"))
}

func TestStringIndeces(t *testing.T) {
	testcases := map[string][]int{
		".....": []int{},
		"#....": []int{0},
		"..#..": []int{2},
		"....#": []int{4},
		"#.#..": []int{0, 2},
		"..#.#": []int{2, 4},
		"#...#": []int{0, 4},
		"#.#.#": []int{0, 2, 4},
		"###.#": []int{0, 1, 2, 4},
		"#.###": []int{0, 2, 3, 4},
		"#####": []int{0, 1, 2, 3, 4},
	}
	for input, expected := range testcases {
		require.ElementsMatch(t, expected, util.StringIndeces(input, "#"))
	}
}

func TestStringTrimN(t *testing.T) {
	assert.Equal(t, "(1,2,3)-", util.StringTrimN("_(1,2,3)-", 1, 0))
	assert.Equal(t, "1,2,3)-", util.StringTrimN("_(1,2,3)-", 2, 0))
	assert.Equal(t, "_(1,2,3)", util.StringTrimN("_(1,2,3)-", 0, 1))
	assert.Equal(t, "_(1,2,3", util.StringTrimN("_(1,2,3)-", 0, 2))
	assert.Equal(t, "1,2,3", util.StringTrimN("_(1,2,3)-", 2, 2))

	// N is equal length
	assert.Empty(t, util.StringTrimN("abc", 3, 0))
	assert.Empty(t, util.StringTrimN("abc", 0, 3))
	assert.Empty(t, util.StringTrimN("abc", 1, 2))

	// N is greater than length
	assert.Empty(t, util.StringTrimN("abc", 4, 0))
	assert.Empty(t, util.StringTrimN("abc", 0, 4))
	assert.Empty(t, util.StringTrimN("abc", 2, 2))
}
