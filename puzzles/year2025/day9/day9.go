package day9

import (
	"image"
	"iter"
	"slices"
	"sort"
	"strconv"
	"strings"

	"github.com/MarkusFreitag/advent-of-code/util"
	"github.com/MarkusFreitag/advent-of-code/util/directions"
)

func Part1(input string) (string, error) {
	pts := make([]image.Point, 0)
	for _, field := range strings.Fields(input) {
		parts := strings.Split(field, ",")
		pts = append(pts, image.Pt(util.ParseInt(parts[0]), util.ParseInt(parts[1])))
	}

	var largest int
	for _, pt := range pts {
		for _, p := range pts {
			size := image.Rect(pt.X, pt.Y, p.X, p.Y).Size().Add(image.Pt(1, 1))
			largest = max(largest, size.X*size.Y)
		}
	}

	return strconv.Itoa(largest), nil
}

func Part2(input string) (string, error) {
	pts := make([]image.Point, 0)
	for _, field := range strings.Fields(input) {
		parts := strings.Split(field, ",")
		pts = append(pts, image.Pt(util.ParseInt(parts[0]), util.ParseInt(parts[1])))
	}
	rects := make([]image.Rectangle, 0)
	for _, pt := range pts {
		for _, p := range pts {
			rects = append(rects, image.Rect(pt.X, pt.Y, p.X, p.Y))
		}
	}

	compactedPts := compactCoordinateSpace(pts)
	compactedRects := make([]image.Rectangle, 0)
	for _, pt := range compactedPts {
		for _, p := range compactedPts {
			compactedRects = append(compactedRects, image.Rect(pt.X, pt.Y, p.X, p.Y))
		}
	}

	red := make(map[image.Point]bool)
	green := make(map[image.Point]bool)
	for idx, pt := range compactedPts {
		var next image.Point
		if idx == len(compactedPts)-1 {
			next = compactedPts[0]
		} else {
			next = compactedPts[idx+1]
		}
		red[pt] = true

		for point := range areaPoints(pt, next) {
			green[point] = true
		}
	}

	neighboursFn := func(p image.Point) iter.Seq[image.Point] {
		return func(yield func(image.Point) bool) {
			for neighbour := range directions.Moves() {
				np := p.Add(neighbour.Point())
				if !red[np] && !green[np] {
					if !yield(np) {
						return
					}
				}
			}
		}
	}

	inner := make(map[image.Point]bool)
	for _, pt := range util.Floodfill(centerPoint(compactedPts...), neighboursFn) {
		inner[pt] = true
	}

	var largest int
	for idx, rect := range compactedRects {
		in := true
		for point := range areaPoints(rect.Min, rect.Max) {
			if !red[point] && !green[point] && !inner[point] {
				in = false
				break
			}
		}
		if !in {
			continue
		}
		size := rects[idx].Size().Add(image.Pt(1, 1))
		largest = max(largest, size.X*size.Y)
	}

	return strconv.Itoa(largest), nil
}

func compactCoordinateSpace(pts []image.Point) []image.Point {
	xs := make([]int, len(pts))
	ys := make([]int, len(pts))
	for idx, pt := range pts {
		xs[idx] = pt.X
		ys[idx] = pt.Y
	}
	sort.Ints(xs)
	sort.Ints(ys)

	compacted := make([]image.Point, len(pts))
	for idx, pt := range pts {
		compacted[idx] = image.Pt(slices.Index(xs, pt.X), slices.Index(ys, pt.Y))
	}
	return compacted
}

func centerPoint(pts ...image.Point) image.Point {
	var sum image.Point
	for _, pt := range pts {
		sum = sum.Add(pt)
	}
	return image.Pt(int(sum.X/len(pts)), int(sum.Y/len(pts)))
}

func areaPoints(a, b image.Point) iter.Seq[image.Point] {
	return func(yield func(image.Point) bool) {
		for x := min(a.X, b.X); x <= max(a.X, b.X); x++ {
			for y := min(a.Y, b.Y); y <= max(a.Y, b.Y); y++ {
				if !yield(image.Pt(x, y)) {
					return
				}
			}
		}
	}
}
