package day6

import (
	"fmt"
	"maps"
	"math"
	"slices"
	"strings"

	"github.com/MarkusFreitag/advent-of-code/util/matrixutil"
	"github.com/MarkusFreitag/advent-of-code/util/setutil"
)

func Part1(input string) (string, error) {
	lights := make(map[string]setutil.Set[string])
	for _, line := range strings.Fields(input) {
		parts := strings.Split(line, "-")
		for _, next := range strings.Split(parts[1], ",") {
			if _, ok := lights[parts[0]]; ok {
				lights[parts[0]].Add(next)
			} else {
				lights[parts[0]] = setutil.NewSet(next)
			}
			if _, ok := lights[next]; ok {
				lights[next].Add(parts[0])
			} else {
				lights[next] = setutil.NewSet(parts[0])
			}
		}
	}

	for len(lights) != 1 {
		removed := make([]string, 0)
		for light, connections := range lights {
			if len(connections) < 4 {
				removed = append(removed, light)
				delete(lights, light)
			}
		}
		for _, connections := range lights {
			connections.Remove(removed...)
		}
	}
	return slices.Collect(maps.Keys(lights))[0], nil
}

func Part2(input string) (string, error) {
	lights := make(map[string]setutil.Set[string])
	for _, line := range strings.Fields(input) {
		parts := strings.Split(line, "-")
		for _, next := range strings.Split(parts[1], ",") {
			if _, ok := lights[parts[0]]; ok {
				lights[parts[0]].Add(next)
			} else {
				lights[parts[0]] = setutil.NewSet(next)
			}
			if _, ok := lights[next]; ok {
				lights[next].Add(parts[0])
			} else {
				lights[next] = setutil.NewSet(parts[0])
			}
		}
	}

	corners := make([]string, 0, 4)
	for light, connections := range lights {
		if len(connections) == 2 {
			corners = append(corners, light)
		}
	}
	fmt.Printf("corners %v\n", corners)

	//grid := assemble(lights, corners)

	/*
		grid[47][30] = "1"
		grid[29][59] = "2"
		grid[56][35] = "3"
	*/

	return "", nil
}

func assemble(lights map[string]setutil.Set[string], corners []string) matrixutil.Matrix[string] {
	size := int(math.Sqrt(float64(len(lights))))
	grid := matrixutil.New[string](size, size)
	grid[0][0] = corners[0]

	placed := make(setutil.Set[string])
	placed.Add(corners[0])

	last := corners[0]
	for y, row := range grid {
		for x := range row {
			if y == 0 && x == 0 {
				continue
			}

			for connection := range lights[last] {
				if _, ok := placed[connection]; ok {
					continue
				}
				var notPlacedConnections int
				for c := range lights[connection] {
					if _, ok := placed[c]; !ok {
						notPlacedConnections++
					}
				}
				if notPlacedConnections <= 2 {
					grid[y][x] = connection
					placed.Add(connection)
					last = connection
					break
				}
			}
		}
	}

	for _, corner := range corners {
		if _, ok := placed[corner]; !ok {
			grid[len(grid)][len(grid[0])] = corner
			break
		}
	}

	return grid
}
