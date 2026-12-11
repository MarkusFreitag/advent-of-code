package util

import (
	"sort"
	"strings"
)

func StringReverse(str string) string {
	var s string
	for _, r := range str {
		s = string(r) + s
	}
	return s
}

func StringPadLeft(str, padStr string, length int) string {
	padCount := 1 + ((length - len(padStr)) / len(padStr))
	s := strings.Repeat(padStr, padCount) + str
	return s[(len(s) - length):]
}

func StringPadRight(str, padStr string, length int) string {
	padCount := 1 + ((length - len(padStr)) / len(padStr))
	s := str + strings.Repeat(padStr, padCount)
	return s[:length]
}

func StringToStrings(str string) []string {
	slice := make([]string, len(str))
	for idx, char := range str {
		slice[idx] = string(char)
	}
	return slice
}

func StringSorter(str string) string {
	slice := StringToStrings(str)
	sort.Strings(slice)
	return strings.Join(slice, "")
}

func StringContainsAny(s string, strs ...string) bool {
	for _, str := range strs {
		if strings.Contains(s, str) {
			return true
		}
	}
	return false
}

func StringTally(str string) map[string]int {
	tally := make(map[string]int)
	for _, s := range str {
		tally[string(s)]++
	}
	return tally
}

func StringDiff(strA, strB string) int {
	if len(strA) != len(strB) {
		return -1
	}
	var diff int
	for idx, char := range strA {
		if char != rune(strB[idx]) {
			diff++
		}
	}
	return diff
}

func StringIndeces(str, sub string) []int {
	indeces := make([]int, 0)
	var pos int
	for {
		idx := strings.Index(str[pos:], sub)
		if idx == -1 {
			break
		}
		indeces = append(indeces, pos+idx)
		pos += idx + 1
	}
	return indeces
}

func StringTrimN(str string, first, last int) string {
	if first+last >= len(str) {
		return ""
	}
	return str[first : len(str)-last]
}

func StringReplaceIndex(str string, idx int, s string) string {
	return str[:idx] + s + str[idx+1:]
}
