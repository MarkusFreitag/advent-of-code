package day8

import (
	"strings"

	"github.com/MarkusFreitag/advent-of-code/util"
)

func Part1(input string) (string, error) {
	lines := strings.Split(input, "\n")
	seed := strings.Fields(lines[0])[1]
	start := util.ParseInt(strings.Fields(lines[1])[2])
	length := util.ParseInt(strings.Fields(lines[2])[2])

	password := seed
	for step := 1; len(password) < start+length; step++ {
		sub := password[step-1 : step+step-1]
		password += util.StringReverse(sub)
	}
	return password[start-1 : start-1+length], nil
}

func Part2(input string) (string, error) {
	lines := strings.Split(input, "\n")
	seed := strings.Fields(lines[0])[1]
	start := util.ParseInt(strings.Fields(lines[1])[2]) + 100000000000000
	length := util.ParseInt(strings.Fields(lines[2])[2])

	var backtrack func(int) int
	backtrack = func(idx int) int {
		if idx <= len(seed) {
			return idx
		}

		growth := 1
		lenSeed := len(seed)
		for lenSeed+growth < idx {
			lenSeed += growth
			growth++
		}

		offset := idx - lenSeed - 1
		return backtrack(growth + growth - 1 - offset)
	}

	var password string
	for idx := start; idx < start+length; idx++ {
		seedIdx := backtrack(idx)
		password += string(seed[seedIdx-1])
	}
	return password, nil
}
