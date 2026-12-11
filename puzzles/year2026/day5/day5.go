package day5

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/MarkusFreitag/advent-of-code/util"
	"github.com/MarkusFreitag/advent-of-code/util/numbers"
	"github.com/MarkusFreitag/advent-of-code/util/setutil"
)

func calc(display string, comb []string) string {
	for _, btn := range comb {
		var newDisplay string
		btn = util.StringTrimN(btn, 1, 1)
		if btn == "bksp" {
			if display != "0" {
				newDisplay = util.StringTrimN(display, 0, 1)
			}
			if newDisplay == "" {
				newDisplay = "0"
			}
		} else if btn == "oct" {
			newDisplay = fmt.Sprintf("%o", util.ParseInt(display))
		} else if strings.Contains(btn, "->") {
			parts := strings.Split(btn, "->")
			newDisplay = strings.ReplaceAll(display, parts[0], parts[1])
		} else if strings.Contains(btn, "/") {
			newDisplay = strconv.Itoa(util.ParseInt(display) / util.ParseInt(btn[1:]))
		} else if strings.Contains(btn, "*") {
			newDisplay = strconv.Itoa(util.ParseInt(display) * util.ParseInt(btn[1:]))
		} else {
			if display == "0" {
				newDisplay = btn
			} else {
				newDisplay = display + btn
			}
		}
		if len(newDisplay) <= 4 {
			display = newDisplay
		}
	}
	return display
}

func Part1(input string) (string, error) {
	nums := setutil.NewSet[int]()
	buttons := strings.Fields(input)
	var do func(int, []string)
	do = func(n int, comb []string) {
		if n == 0 {
			return
		}
		for _, button := range buttons {
			nums.Add(util.ParseInt(calc("0", append(comb, button))))
			do(n-1, append(comb, button))
		}
	}
	do(3, make([]string, 0))
	return strconv.Itoa(numbers.Sum(setutil.SetToSlice(nums)...)), nil
}

func Part2(input string) (string, error) {
	nums := setutil.NewSet[int]()
	buttons := strings.Fields(input)

	var do func(string)
	do = func(d string) {
		n := util.ParseInt(d)
		if _, ok := nums[n]; ok {
			return
		}
		nums.Add(n)
		for _, button := range buttons {
			nd := calc(d, []string{button})
			if len(nd) <= 4 {
				do(nd)
			}
		}
	}
	do("0")

	return strconv.Itoa(numbers.Sum(setutil.SetToSlice(nums)...)), nil
}
