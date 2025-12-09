package day8

import (
	"fmt"
	"math"
	"slices"
	"sort"
	"strconv"
	"strings"

	"github.com/MarkusFreitag/advent-of-code/util"
	"github.com/MarkusFreitag/advent-of-code/util/numbers"
)

var count = 1000

type Pt struct {
	X, Y, Z int
}

type Pair struct {
	A, B Pt
	Dist float64
}

func distance(a, b Pt) float64 {
	return math.Sqrt(
		math.Pow(float64(a.X-b.X), 2) + math.Pow(float64(a.Y-b.Y), 2) + math.Pow(float64(a.Z-b.Z), 2),
	)
}

type Circuit struct {
	Boxes map[Pt]bool
}

func tryToMerge(circuits []*Circuit) ([]*Circuit, bool) {
	for idx, circuit := range circuits {
		for i, cc := range circuits {
			if idx == i {
				continue
			}
			var connected bool
			for box := range circuit.Boxes {
				if _, ok := cc.Boxes[box]; ok {
					connected = true
					break
				}
			}
			if connected {
				for b := range cc.Boxes {
					circuit.Boxes[b] = true
				}
				circuits = slices.Delete(circuits, i, i+1)
				return circuits, true
			}
		}
	}
	return circuits, false
}

func merge(circuits []*Circuit) []*Circuit {
	for {
		var changed bool
		circuits, changed = tryToMerge(circuits)
		if !changed {
			return circuits
		}
	}
}

func Part1(input string) (string, error) {
	boxes := make([]Pt, 0)
	for _, field := range strings.Fields(input) {
		parts := strings.Split(field, ",")
		boxes = append(boxes, Pt{
			X: util.ParseInt(parts[0]),
			Y: util.ParseInt(parts[1]),
			Z: util.ParseInt(parts[2]),
		})
	}

	pairs := make([]Pair, 0)
	seen := make(map[string]bool)
	for idx, box := range boxes {
		for i, b := range boxes {
			if idx == i {
				continue
			}

			if _, ok := seen[fmt.Sprintf("%v|%v", box, b)]; ok {
				continue
			}
			seen[fmt.Sprintf("%v|%v", box, b)] = true
			seen[fmt.Sprintf("%v|%v", b, box)] = true
			pairs = append(pairs, Pair{
				A:    box,
				B:    b,
				Dist: distance(box, b),
			})
		}
	}
	sort.Slice(pairs, func(i, j int) bool { return pairs[i].Dist < pairs[j].Dist })

	circuits := make([]*Circuit, 0)
	for _, pair := range pairs[:count] {
		var found bool
		for _, circuit := range circuits {
			_, okA := circuit.Boxes[pair.A]
			_, okB := circuit.Boxes[pair.B]
			if okA && okB {
				found = true
				break
			}
			if okA && !okB {
				circuit.Boxes[pair.B] = true
				found = true
				break
			}
			if !okA && okB {
				circuit.Boxes[pair.A] = true
				found = true
				break
			}
		}
		if !found {
			circuits = append(circuits, &Circuit{Boxes: map[Pt]bool{pair.A: true, pair.B: true}})
		}

		circuits = merge(circuits)
	}
	sort.Slice(circuits, func(i, j int) bool { return len(circuits[i].Boxes) > len(circuits[j].Boxes) })

	nums := make([]int, 3)
	for idx, cc := range circuits[:3] {
		nums[idx] = len(cc.Boxes)
	}

	return strconv.Itoa(numbers.Multiply(nums...)), nil
}

func Part2(input string) (string, error) {
	boxes := make([]Pt, 0)
	for _, field := range strings.Fields(input) {
		parts := strings.Split(field, ",")
		boxes = append(boxes, Pt{
			X: util.ParseInt(parts[0]),
			Y: util.ParseInt(parts[1]),
			Z: util.ParseInt(parts[2]),
		})
	}

	pairs := make([]Pair, 0)
	seen := make(map[string]bool)
	for idx, box := range boxes {
		for i, b := range boxes {
			if idx == i {
				continue
			}

			if _, ok := seen[fmt.Sprintf("%v|%v", box, b)]; ok {
				continue
			}
			seen[fmt.Sprintf("%v|%v", box, b)] = true
			seen[fmt.Sprintf("%v|%v", b, box)] = true
			pairs = append(pairs, Pair{
				A:    box,
				B:    b,
				Dist: distance(box, b),
			})
		}
	}
	sort.Slice(pairs, func(i, j int) bool { return pairs[i].Dist < pairs[j].Dist })

	circuits := make([]*Circuit, 0)
	var lastPair Pair
	for _, pair := range pairs {
		var found, skipped bool
		for _, circuit := range circuits {
			_, okA := circuit.Boxes[pair.A]
			_, okB := circuit.Boxes[pair.B]
			if okA && okB {
				found = true
				skipped = true
				break
			}
			if okA && !okB {
				circuit.Boxes[pair.B] = true
				found = true
				break
			}
			if !okA && okB {
				circuit.Boxes[pair.A] = true
				found = true
				break
			}
		}
		if !found {
			circuits = append(circuits, &Circuit{Boxes: map[Pt]bool{pair.A: true, pair.B: true}})
		}

		circuits = merge(circuits)
		if !skipped {
			lastPair = pair
		}
	}

	return strconv.Itoa(numbers.Multiply(lastPair.A.X * lastPair.B.X)), nil
}
