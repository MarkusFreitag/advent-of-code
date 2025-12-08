package day7

import (
	"image"
	"strconv"
	"strings"
)

func simulate(m [][]rune) [][]rune {
	for y, row := range m {
		if y == len(m)-1 {
			break
		}
		for x, cell := range row {
			switch cell {
			case 'S':
				switch m[y+1][x] {
				case '.':
					m[y+1][x] = '|'
				case '^':
					m[y+1][x-1] = '|'
					m[y+1][x+1] = '|'
				}
			case '|':
				switch m[y+1][x] {
				case '.':
					m[y+1][x] = '|'
				case '^':
					m[y+1][x-1] = '|'
					m[y+1][x+1] = '|'
				}
			}
		}
	}
	return m
}

func searchStart(m [][]rune) image.Point {
	for y, row := range m {
		for x, cell := range row {
			if cell == 'S' {
				return image.Pt(x, y)
			}
		}
	}
	return image.Pt(-1, -1)
}

func Part1(input string) (string, error) {
	m := make([][]rune, 0)
	for _, line := range strings.Split(input, "\n") {
		m = append(m, []rune(line))
	}

	m = simulate(m)

	var splits int
	for y, row := range m {
		if y == 0 {
			continue
		}
		for x, cell := range row {
			if cell == '^' && m[y-1][x] == '|' {
				splits++
			}
		}
	}

	return strconv.Itoa(splits), nil
}

func Part2(input string) (string, error) {
	m := make([][]rune, 0)
	for _, line := range strings.Split(input, "\n") {
		m = append(m, []rune(line))
	}

	m = simulate(m)

	start := searchStart(m)
	timelines := make([]int, len(m[0]))
	for idx := range timelines {
		timelines[idx] = 1
	}
	for y := len(m) - 1; y >= 0; y-- {
		for x, cell := range m[y] {
			if cell == '^' && m[y-1][x] == '|' {
				timelines[x] = timelines[x-1] + timelines[x+1]
			}
		}
	}

	return strconv.Itoa(timelines[start.X]), nil
}
