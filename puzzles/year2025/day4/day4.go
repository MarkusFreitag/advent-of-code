package day4

import (
	"strconv"
	"strings"
)

func countNeighbours(grid [][]rune, y, x int) int {
	var count int
	for i := -1; i <= 1; i++ {
		if y+i < 0 || y+i >= len(grid) {
			continue
		}
		for j := -1; j <= 1; j++ {
			if x+j < 0 || x+j >= len(grid[y+i]) {
				continue
			}
			if i == 0 && j == 0 {
				continue
			}
			if grid[y+i][x+j] == '@' {
				count++
			}
		}
	}
	return count
}

func Part1(input string) (string, error) {
	grid := make([][]rune, 0)
	for _, line := range strings.Fields(input) {
		grid = append(grid, []rune(line))
	}
	var total int
	for y, row := range grid {
		for x, cell := range row {
			if cell == '@' && countNeighbours(grid, y, x) < 4 {
				total++
			}
		}
	}
	return strconv.Itoa(total), nil
}

func Part2(input string) (string, error) {
	grid := make([][]rune, 0)
	for _, line := range strings.Fields(input) {
		grid = append(grid, []rune(line))
	}
	var total int
	for {
		var changed bool

		for y, row := range grid {
			for x, cell := range row {
				if cell == '@' && countNeighbours(grid, y, x) < 4 {
					grid[y][x] = '.'
					total++
					changed = true
				}
			}
		}

		if !changed {
			break
		}
	}
	return strconv.Itoa(total), nil
}
