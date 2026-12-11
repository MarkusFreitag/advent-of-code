package day11

import (
	"cmp"
	"slices"
	"strconv"
	"strings"

	"github.com/MarkusFreitag/advent-of-code/util"
)

func condition(op string, acc, limit int) bool {
	if op == ">" {
		return acc > limit
	}
	return acc < limit
}

func instruction(op string, left, right int) int {
	if op == "+" {
		return left + right
	}
	return left - right
}

func Part1(input string) (string, error) {
	acc := 2026
	for _, line := range strings.Split(input, "\n") {
		fields := strings.Fields(line)

		run := true
		if len(fields) == 9 {
			run = condition(fields[7], acc, util.ParseInt(fields[8]))
		}
		if !run {
			continue
		}

		if fields[2] == "acc" {
			acc = instruction(fields[3], acc, util.ParseInt(fields[4]))
		} else {
			acc = instruction(fields[3], util.ParseInt(fields[2]), acc)
		}
	}
	return strconv.Itoa(acc), nil
}

type NumRange [2]int

func Part2(input string) (string, error) {
	lines := strings.Split(input, "\n")
	slices.Reverse(lines)

	ranges := []NumRange{{2026, 2026}}
	for _, line := range lines {
		fields := strings.Fields(line)

		left := fields[2]
		op := fields[3]
		right := fields[4]

		var conditionOp string
		var conditionValue int
		if len(fields) == 9 {
			conditionOp = fields[7]
			conditionValue = util.ParseInt(fields[8])
		}

		nextRanges := make([]NumRange, 0)

		for _, rng := range ranges {
			var nextRange NumRange
			if op == "+" {
				nextRange[0] = rng[0] - util.ParseInt(right)
				nextRange[1] = rng[1] - util.ParseInt(right)
			} else {
				nextRange[0] = util.ParseInt(left) - rng[1]
				nextRange[1] = util.ParseInt(left) - rng[0]
			}

			switch conditionOp {
			case "<":
				nextRange[1] = min(nextRange[1], conditionValue-1)
			case ">":
				nextRange[0] = max(nextRange[0], conditionValue+1)
			}

			if nextRange[0] <= nextRange[1] {
				nextRanges = append(nextRanges, nextRange)
			}
			if conditionOp == "<" && rng[1] >= max(rng[0], conditionValue) {
				nextRanges = append(nextRanges, NumRange{max(rng[0], conditionValue), rng[1]})
			}
			if conditionOp == ">" && rng[0] <= min(rng[1], conditionValue) {
				nextRanges = append(nextRanges, NumRange{rng[0], min(rng[1], conditionValue)})
			}

			ranges = mergeRanges(nextRanges)
		}
	}

	var total int
	for _, rng := range ranges {
		total += rng[1] - rng[0] + 1
	}
	return strconv.Itoa(total), nil
}

func mergeRanges(ranges []NumRange) []NumRange {
	slices.SortFunc(ranges, func(a, b NumRange) int {
		return cmp.Compare(a[0], b[0])
	})
	merged := make([]NumRange, 0)
	for _, item := range ranges {
		if len(merged) == 0 {
			merged = append(merged, item)
		} else {
			lastItem := merged[len(merged)-1]
			if item[0] <= lastItem[1]+1 {
				merged[len(merged)-1][1] = max(lastItem[1], item[1])
			} else {
				merged = append(merged, item)
			}
		}
	}
	return merged
}
