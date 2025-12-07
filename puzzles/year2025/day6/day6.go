package day6

import (
	"strconv"
	"strings"

	"github.com/MarkusFreitag/advent-of-code/util"
	"github.com/MarkusFreitag/advent-of-code/util/numbers"
)

func Part1(input string) (string, error) {
	tasks := make([][]string, 0)
	for _, line := range strings.Split(input, "\n") {
		tasks = append(tasks, strings.Fields(line))
	}
	var total int
	for c := 0; c < len(tasks[0]); c++ {
		nums := make([]int, 0)
		for _, row := range tasks {
			n, err := strconv.Atoi(row[c])
			if err == nil {
				nums = append(nums, n)
			}
		}
		if tasks[len(tasks)-1][c] == "+" {
			total += numbers.Sum(nums...)
		} else if tasks[len(tasks)-1][c] == "*" {
			total += numbers.Multiply(nums...)
		}
	}
	return strconv.Itoa(total), nil
}

func transform(input string) [][]string {
	lines := strings.Split(input, "\n")

	transformed := make([][]string, 0)
	block := make([]string, 0)
	for i := len(lines[0]) - 1; i >= 0; i-- {
		var str string
		for _, line := range lines {
			str += string(line[i])
		}
		str = strings.TrimSpace(str)
		if len(str) == 0 {
			transformed = append(transformed, block)
			block = make([]string, 0)
			continue
		}
		block = append(block, str)
	}
	transformed = append(transformed, block)

	return transformed

}

func Part2(input string) (string, error) {
	var total int
	for _, block := range transform(input) {
		nums := make([]int, 0)
		var op rune
		for _, field := range block {
			if n, err := strconv.Atoi(field); err == nil {
				nums = append(nums, n)
			} else {
				nums = append(nums, util.ParseInt(strings.TrimSpace(field[:len(field)-1])))
				op = rune(field[len(field)-1])
			}
		}
		switch op {
		case '+':
			total += numbers.Sum(nums...)
		case '*':
			total += numbers.Multiply(nums...)
		}
	}

	return strconv.Itoa(total), nil
}
