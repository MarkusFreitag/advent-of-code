package day4

import (
	"errors"
	"iter"
	"slices"
	"strconv"
	"strings"

	"github.com/MarkusFreitag/advent-of-code/util"
	"github.com/MarkusFreitag/advent-of-code/util/sliceutil"
)

var colors = strings.Split("roygbv", "")

func Part1(input string) (string, error) {
	var total int
	for _, line := range strings.Fields(input) {
		filteredColors := sliceutil.Map(colors, func(c string) (string, bool) {
			return c, strings.Contains(line, c)
		})
		if len(filteredColors) < 2 {
			total += 1
			continue
		}

		n := func(code string) iter.Seq[string] {
			values := make([]string, len(filteredColors))
			for idx, color := range filteredColors {
				values[idx] = code + string(color)
			}
			return slices.Values(values)
		}
		g := func(code string) bool {
			if code == "" {
				return false
			}
			var printed string
			for len(printed) < len(line) {
				printed += code
			}
			for idx, char := range line {
				if char == '?' {
					continue
				}
				if char != rune(printed[idx]) {
					return false
				}
			}
			return true
		}

		var start string
		if firstWildcard := strings.Index(line, "?"); firstWildcard > 0 {
			start = line[:firstWildcard]
		}
		path := util.BFS(start, n, g)
		total += path.Dist() + len(start)
	}
	return strconv.Itoa(total), nil
}

func Part2(input string) (string, error) {
	target := strings.Join(strings.Fields(input), "")

	checkSubTarget := func(subTarget string) bool {
		for idx, char := range target {
			if r := rune(char); r != '?' && r != rune(subTarget[idx%len(subTarget)]) {
				return false
			}
		}
		return true
	}

	for subTargetLength := 1; subTargetLength <= len(target); subTargetLength++ {
		subTarget := strings.Repeat("?", subTargetLength)
		for idx := range subTarget {
			targetIdx := idx
			for targetIdx < len(target) {
				if char := rune(target[targetIdx]); char != '?' {
					subTarget = util.StringReplaceIndex(subTarget, idx, string(char))
					break
				}
				targetIdx += len(subTarget)
			}
		}

		if checkSubTarget(subTarget) {
			return strconv.Itoa(len(subTarget)), nil
		}
	}
	return "", errors.New("couldn't solve")
}
