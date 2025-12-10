package day10

import (
	"iter"
	"strconv"
	"strings"

	"github.com/MarkusFreitag/advent-of-code/util"
)

type Machine struct {
	IndicatorLights     []bool
	ButtonWirings       [][]int
	JoltageRequirements []int
}

func parseMachine(line string) Machine {
	fields := strings.Fields(line)
	machine := Machine{
		IndicatorLights:     strToLights(util.StringTrimN(fields[0], 1, 1)),
		ButtonWirings:       make([][]int, len(fields[1:len(fields)-1])),
		JoltageRequirements: strToJoltage(util.StringTrimN(fields[len(fields)-1], 1, 1)),
	}
	for idx, field := range fields[1 : len(fields)-1] {
		machine.ButtonWirings[idx] = util.StringsToInts(strings.Split(util.StringTrimN(field, 1, 1), ","))
	}
	return machine
}

func lightsToStr(lights []bool) string {
	var str string
	for _, light := range lights {
		if light {
			str += "#"
		} else {
			str += "."
		}
	}
	return str
}

func strToLights(str string) []bool {
	lights := make([]bool, len(str))
	for idx, char := range str {
		lights[idx] = char == '#'
	}
	return lights
}

func joltageToStr(joltage []int) string {
	return strings.Join(util.IntsToStrings(joltage), ",")
}

func strToJoltage(str string) []int {
	return util.StringsToInts(strings.Split(str, ","))
}

func Part1(input string) (string, error) {
	machines := make([]Machine, 0)
	for _, line := range strings.Split(input, "\n") {
		machines = append(machines, parseMachine(line))
	}
	var total int
	for _, machine := range machines {
		target := lightsToStr(machine.IndicatorLights)
		total += util.BFS(
			lightsToStr(make([]bool, len(machine.IndicatorLights))),
			func(s string) iter.Seq[string] {
				return func(yield func(string) bool) {
					for _, button := range machine.ButtonWirings {
						lights := strToLights(s)
						for _, id := range button {
							lights[id] = !lights[id]
						}
						if !yield(lightsToStr(lights)) {
							return
						}
					}
				}
			},
			func(s string) bool { return target == s },
		).Dist()
	}
	return strconv.Itoa(total), nil
}

func Part2(input string) (string, error) {
	machines := make([]Machine, 0)
	for _, line := range strings.Split(input, "\n") {
		machines = append(machines, parseMachine(line))
	}
	var total int
	for _, machine := range machines {
		target := joltageToStr(machine.JoltageRequirements)
		total += util.BFS(
			joltageToStr(make([]int, len(machine.JoltageRequirements))),
			func(s string) iter.Seq[string] {
				return func(yield func(string) bool) {
					for _, button := range machine.ButtonWirings {
						joltage := strToJoltage(s)
						for _, id := range button {
							joltage[id] = joltage[id] + 1
						}
						if !yield(joltageToStr(joltage)) {
							return
						}
					}
				}
			},
			func(s string) bool { return target == s },
		).Dist()
	}
	return strconv.Itoa(total), nil
}
