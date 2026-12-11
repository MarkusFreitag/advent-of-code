package day3

import (
	"image"
	"strconv"

	"github.com/MarkusFreitag/advent-of-code/util"
	"github.com/MarkusFreitag/advent-of-code/util/matrixutil"
)

const (
	Ground rune = '.'
	Tree   rune = '#'
)

type Grid matrixutil.Matrix[rune]

func (g Grid) Dimensions() (int, int) {
	return len(g), len(g[0])
}

func (g Grid) IsTree(p image.Point) bool {
	return g[p.Y][p.X] == Tree
}

func countSquares(input string, countFn func(Grid, image.Point) int) int {
	grid := Grid(matrixutil.FromString(input))
	var total int
	for y, row := range grid {
		for x, col := range row {
			if col == Ground {
				continue
			}
			total += countFn(grid, image.Pt(x, y))
		}
	}
	return total
}

func Part1(input string) (string, error) {
	return strconv.Itoa(countSquares(input, func(grid Grid, pt image.Point) int {
		var total int
		height, width := grid.Dimensions()
		for i := 1; pt.Y+i < height && pt.X+i < width; i++ {
			all := util.AllOfFunc(grid.IsTree, pt.Add(image.Pt(i, 0)), pt.Add(image.Pt(0, i)), pt.Add(image.Pt(i, i)))
			if all {
				total++
			}
		}
		return total
	})), nil
}

func Part2(input string) (string, error) {
	return strconv.Itoa(countSquares(input, func(grid Grid, pt image.Point) int {
		var total int
		height, width := grid.Dimensions()
		for i := 1; pt.Y+i < height && pt.X+i < width; i++ {
			for j := 0; j <= pt.X && pt.Y+i+j < height; j++ {
				all := util.AllOfFunc(grid.IsTree, pt.Add(image.Pt(i, j)), pt.Add(image.Pt(-j, i)), pt.Add(image.Pt(i-j, i+j)))
				if all {
					total++
				}
			}
		}
		return total
	})), nil
}
