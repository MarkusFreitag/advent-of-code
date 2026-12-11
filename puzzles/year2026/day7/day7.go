package day7

import (
	"fmt"
	"slices"
	"strings"

	"github.com/MarkusFreitag/advent-of-code/util"
)

func Part1(input string) (string, error) {
	instructions := make(map[string]func() [2]int)
	for _, line := range strings.Split(input, "\n") {
		fields := strings.Fields(line)
		if strings.Contains(line, "is at") {
			instructions[fields[0]] = func() [2]int {
				parts := strings.Split(fields[len(fields)-1], ",")
				return [2]int{util.ParseInt(parts[0]), util.ParseInt(parts[1])}
			}
		} else if strings.Contains(line, "is between") {
			instructions[fields[0]] = func() [2]int {
				a, b := instructions[fields[3]](), instructions[fields[5]]()
				var c [2]int
				if a[0] < b[0] {
					c[0] = a[0] + ((b[0] - a[0]) / 2)
				} else {
					c[0] = b[0] + ((a[0] - b[0]) / 2)
				}
				if a[1] < b[1] {
					c[1] = a[1] + ((b[1] - a[1]) / 2)
				} else {
					c[1] = b[1] + ((a[1] - b[1]) / 2)
				}
				return c
			}
		} else if strings.Contains(line, "from") {
			instructions[fields[0]] = func() [2]int {
				a := instructions[fields[4]]()
				parts := strings.Split(fields[2], ",")
				return [2]int{a[0] + util.ParseInt(parts[0]), a[1] + util.ParseInt(parts[1])}
			}
		}
	}
	coords := instructions["SHOVEL"]()
	return fmt.Sprintf("%d,%d", coords[0], coords[1]), nil
}

func Part2(input string) (string, error) {
	instructions := make(map[string][]string)
	for _, line := range strings.Split(input, "\n") {
		fields := strings.Fields(line)
		if v, ok := instructions[fields[0]]; ok {
			instructions[fields[0]] = append(v, strings.Join(fields, " "))
		} else {
			instructions[fields[0]] = []string{strings.Join(fields, " ")}
		}
	}

	// reduce
	for id, instrs := range instructions {
		if len(instrs) > 1 {
			if idx := slices.IndexFunc(instrs, func(s string) bool { return strings.Contains(s, "is at ") }); idx != -1 {
				instructions[id] = []string{instrs[idx]}
			}
		}
	}

	var total int
	for _, instrs := range instructions {
		if len(instrs) > 1 {
			total++
			/*
				fmt.Printf("%s\n", id)
				for _, instr := range instrs {
					fmt.Printf("\t%s\n", instr)
				}
			*/
		}
	}
	fmt.Println(total)
	return "not solved yet", nil
}
