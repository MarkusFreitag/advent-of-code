package day10

import (
	"fmt"
	"image"
	"iter"
	"slices"
	"strconv"
	"strings"

	"github.com/MarkusFreitag/advent-of-code/util"
	"github.com/MarkusFreitag/advent-of-code/util/directions"
	"github.com/MarkusFreitag/advent-of-code/util/matrixutil"
	"github.com/MarkusFreitag/advent-of-code/util/numbers"
)

func goal(grid matrixutil.Matrix[rune]) util.GoalFunc[[2]image.Point] {
	return func(pts [2]image.Point) bool {
		return pts[0].Eq(pts[1])
	}
}

func manhattan(a, b image.Point) int {
	return numbers.Abs(a.X-b.X) + numbers.Abs(a.Y-b.Y)
}
func neighboursCost(grid matrixutil.Matrix[rune]) util.NeighboursCostFunc[[2]image.Point] {
	return func(pts [2]image.Point) iter.Seq2[[2]image.Point, int] {
		return func(yield func([2]image.Point, int) bool) {
			for neighbour := range directions.Moves() {
				npt := pts[0].Add(neighbour.Point())
				if npt.Eq(pts[1]) || grid[npt.Y][npt.X] == '.' {
					if !yield([2]image.Point{npt, pts[1]}, manhattan(npt, pts[1])) {
						return
					}
				}
			}
		}
	}
}

func Part1(input string) (string, error) {
	regions := strings.Split(input, "\n\n")
	nums := make([]int, 0, len(regions))
	for _, region := range regions {
		grid := matrixutil.FromString(region)
		robots := make([]image.Point, 0, strings.Count(region, "@"))
		shelters := make([]image.Point, 0, strings.Count(region, "S"))
		for y, row := range grid {
			for x, cell := range row {
				if cell == '@' {
					robots = append(robots, image.Pt(x, y))
				}
				if cell == 'S' {
					shelters = append(shelters, image.Pt(x, y))
				}
			}
		}

		counts := make([]int, 0, len(robots))
		for idx, robot := range robots {
			shortestPath := util.Dijkstra(
				[2]image.Point{robot, shelters[idx]}, neighboursCost(grid), goal(grid),
			)
			if shortestPath == nil {
				return "", fmt.Errorf("no path for robot %d|%d\n", robot.Y, robot.X)
			}
			counts = append(counts, shortestPath.Dist())
		}
		nums = append(nums, numbers.Sum(counts...))
	}
	return strconv.Itoa(numbers.Multiply(nums...)), nil
}

func storeRobots(robots [][2]image.Point) string {
	strs := make([]string, len(robots))
	for idx, robot := range robots {
		strs[idx] = fmt.Sprintf("%d|%d;%d|%d", robot[0].Y, robot[0].X, robot[1].Y, robot[1].X)
	}
	return strings.Join(strs, " ")
}

func loadRobots(str string) [][2]image.Point {
	strs := strings.Fields(str)
	robots := make([][2]image.Point, len(strs))
	for idx, s := range strs {
		parts := strings.Split(s, ";")
		partsC := strings.Split(parts[0], "|")
		partsS := strings.Split(parts[1], "|")
		robots[idx] = [2]image.Point{
			image.Pt(util.ParseInt(partsC[1]), util.ParseInt(partsC[0])),
			image.Pt(util.ParseInt(partsS[1]), util.ParseInt(partsS[0])),
		}
	}
	return robots
}

func Part2(input string) (string, error) {
	regions := strings.Split(input, "\n\n")
	nums := make([]int, 0, len(regions))
	for _, region := range regions {
		grid := matrixutil.FromString(region)
		robots := make([]image.Point, 0, strings.Count(region, "@"))
		shelters := make([]image.Point, 0, strings.Count(region, "S"))
		for y, row := range grid {
			for x, cell := range row {
				if cell == '@' {
					robots = append(robots, image.Pt(x, y))
				}
				if cell == 'S' {
					shelters = append(shelters, image.Pt(x, y))
				}
			}
		}

		next := make([][2]image.Point, len(robots))
		for idx, robot := range robots {
			next[idx] = [2]image.Point{robot, shelters[idx]}
		}

		shortestPath := util.Dijkstra(storeRobots(next), neighboursCost2(grid), goal2(grid))
		if shortestPath == nil {
			return "", fmt.Errorf("no path for robot %s\n", storeRobots(next))
		}
		nums = append(nums, shortestPath.Cost)
	}
	return strconv.Itoa(numbers.Multiply(nums...)), nil
}

func goal2(grid matrixutil.Matrix[rune]) util.GoalFunc[string] {
	return func(str string) bool {
		for _, robot := range loadRobots(str) {
			if !robot[0].Eq(robot[1]) {
				return false
			}
		}
		return true
	}
}

func neighboursCost2(grid matrixutil.Matrix[rune]) util.NeighboursCostFunc[string] {
	return func(str string) iter.Seq2[string, int] {
		return func(yield func(string, int) bool) {
			robots := loadRobots(str)
			for neighbour := range directions.Moves() {
				nextRobots := make([][2]image.Point, len(robots))
				for idx, robot := range robots {
					if nr := robot[0].Add(neighbour.Point()); util.AnyOf(grid[nr.Y][nr.X], '.', 'S') {
						nextRobots[idx] = [2]image.Point{nr, robot[1]}
					} else {
						nextRobots[idx] = robot
					}
				}
				if slices.Equal(robots, nextRobots) {
					continue
				}
				var dist int
				for _, robot := range nextRobots {
					dist = max(dist, manhattan(robot[0], robot[1]))
				}
				strs := make([]string, len(nextRobots))
				for idx, robot := range nextRobots {
					strs[idx] = fmt.Sprintf("%d|%d", robot[0].Y, robot[0].X)
				}
				fmt.Printf("%s %d %s\n", neighbour, dist, strings.Join(strs, " "))
				if !yield(storeRobots(nextRobots), dist) {
					return
				}
			}
		}
	}
}
