package day2

import (
	"slices"
	"strconv"

	"github.com/MarkusFreitag/advent-of-code/util"
	"github.com/MarkusFreitag/advent-of-code/util/numbers"
)

var pattern = []rune("roygbv")

func dist(a, b rune) int {
	if a == b {
		return 6
	}
	aIdx, bIdx := slices.Index(pattern, a), slices.Index(pattern, b)
	if aIdx < bIdx {
		return bIdx - aIdx
	}
	return 6 - numbers.Abs(aIdx-bIdx)
}

func Part1(input string) (string, error) {
	var total int
	last := pattern[0]
	for _, next := range input {
		total += dist(last, next)
		last = next
	}
	return strconv.Itoa(total), nil
}

func Part2(input string) (string, error) {
	dist := util.Memoize2(dist)
	var total int
	last := pattern[0]
	colors := []rune(input)
	for len(colors) > 0 {
		if idx := slices.Index(colors, last); idx != -1 {
			total += 6
			colors = slices.Delete(colors, idx, idx+1)
		} else {
			var color rune
			var steps int
			var idx int
			for _, p := range pattern {
				if i := slices.Index(colors, p); i != -1 {
					if d := dist(last, p); d > steps {
						steps = d
						color = p
						idx = i
					}
				}
			}
			total += steps
			last = color
			colors = slices.Delete(colors, idx, idx+1)
		}
	}
	return strconv.Itoa(total), nil
}
