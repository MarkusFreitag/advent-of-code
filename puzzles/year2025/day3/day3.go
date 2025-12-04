package day3

import (
	"strconv"
	"strings"

	"github.com/MarkusFreitag/advent-of-code/util"
)

func maxBattery(batteries []int, left, right int) int {
	var largest, index int
	for i := left; i <= len(batteries)-right; i++ {
		if n := batteries[i]; n > largest {
			largest = n
			index = i
		}
	}
	return index
}

func bestBank(batteries []int, size int) int {
	var on string
	var index int
	for i := size; i > 0; i-- {
		index = maxBattery(batteries, index, i)
		on += strconv.Itoa(batteries[index])
		index++
	}
	return util.ParseInt(on)
}

func maxJoltage(input string, size int) int {
	var sum int
	for _, line := range strings.Fields(input) {
		sum += bestBank(util.StringsToInts(util.StringToStrings(line)), size)
	}
	return sum
}

func Part1(input string) (string, error) {
	return strconv.Itoa(maxJoltage(input, 2)), nil
}

func Part2(input string) (string, error) {
	return strconv.Itoa(maxJoltage(input, 12)), nil
}
