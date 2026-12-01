package day1

import (
	"cmp"
	"maps"
	"slices"
	"strconv"
	"strings"

	"github.com/MarkusFreitag/advent-of-code/util"
	"github.com/MarkusFreitag/advent-of-code/util/numbers"
	"github.com/MarkusFreitag/advent-of-code/util/sliceutil"
)

func sortIDs(input string) []int {
	tally := sliceutil.Tally(strings.Fields(input))
	strs := slices.Collect(maps.Keys(tally))
	slices.SortFunc(strs, func(a, b string) int { return cmp.Compare(tally[a], tally[b]) })
	return sliceutil.Map(strs, func(str string) (int, bool) { return util.ParseInt(str), true })
}

func Part1(input string) (string, error) {
	return strconv.Itoa(numbers.Multiply(sliceutil.Tail(sortIDs(input), 3)...)), nil
}

func Part2(input string) (string, error) {
	return strconv.Itoa(numbers.Multiply(sliceutil.Head(sortIDs(input), 3)...)), nil
}
