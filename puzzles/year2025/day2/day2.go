package day2

import (
	"slices"
	"strconv"
	"strings"

	"github.com/MarkusFreitag/advent-of-code/util"
	"github.com/MarkusFreitag/advent-of-code/util/sliceutil"
)

func validate(input string, checkFn func(int) bool) int {
	var total int
	for _, rng := range strings.Split(input, ",") {
		parts := strings.Split(rng, "-")
		left, right := util.ParseInt(parts[0]), util.ParseInt(parts[1])
		for id := left; id <= right; id++ {
			if !checkFn(id) {
				total += id
			}
		}
	}
	return total
}

func Part1(input string) (string, error) {
	return strconv.Itoa(validate(input, func(id int) bool {
		str := strconv.Itoa(id)
		if len(str)%2 == 0 {
			l, r := str[:len(str)/2], str[len(str)/2:]
			if l == r {
				return false
			}
		}
		return true
	})), nil
}

func Part2(input string) (string, error) {
	return strconv.Itoa(validate(input, func(id int) bool {
		str := strconv.Itoa(id)
		half := len(str) / 2
		strs := util.StringToStrings(str)
		for i := half; i >= 1; i-- {
			chunks := make([]string, 0)
			for chunk := range sliceutil.ChunksSeq(strs, i) {
				chunks = append(chunks, strings.Join(chunk, ""))
			}
			if len(slices.Compact(chunks)) == 1 {
				return false
			}
		}
		return true
	})), nil
}
