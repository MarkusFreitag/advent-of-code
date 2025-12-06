package day5

import (
	"sort"
	"strconv"
	"strings"

	"github.com/MarkusFreitag/advent-of-code/util"
)

func mergeRanges(rngs [][2]int) [][2]int {
	merged := [][2]int{rngs[0]}
	for _, rng := range rngs {
		if rng[0] > merged[len(merged)-1][1]+1 {
			merged = append(merged, rng)
		} else {
			merged[len(merged)-1][1] = max(merged[len(merged)-1][1], rng[1])
		}
	}
	return merged
}

func Part1(input string) (string, error) {
	blocks := strings.Split(input, "\n\n")
	ranges := make([][2]int, 0)
	for _, line := range strings.Fields(blocks[0]) {
		parts := strings.Split(line, "-")
		ranges = append(ranges, [2]int{util.ParseInt(parts[0]), util.ParseInt(parts[1])})
	}
	sort.Slice(ranges, func(i, j int) bool { return ranges[i][0] < ranges[j][0] })
	ranges = mergeRanges(ranges)
	var total int
	for _, line := range strings.Fields(blocks[1]) {
		num := util.ParseInt(line)
		for _, rng := range ranges {
			if rng[0] <= num && rng[1] >= num {
				total++
				break
			}
		}
	}
	return strconv.Itoa(total), nil
}

func Part2(input string) (string, error) {
	blocks := strings.Split(input, "\n\n")
	ranges := make([][2]int, 0)
	for _, line := range strings.Fields(blocks[0]) {
		parts := strings.Split(line, "-")
		ranges = append(ranges, [2]int{util.ParseInt(parts[0]), util.ParseInt(parts[1])})
	}
	sort.Slice(ranges, func(i, j int) bool { return ranges[i][0] < ranges[j][0] })
	var total int
	for _, rng := range mergeRanges(ranges) {
		total += rng[1] - rng[0] + 1
	}
	return strconv.Itoa(total), nil
}
