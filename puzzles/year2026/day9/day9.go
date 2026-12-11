package day9

import (
	"errors"
	"fmt"
	"image"
	"iter"
	"strconv"
	"strings"

	"github.com/MarkusFreitag/advent-of-code/util"
	"github.com/MarkusFreitag/advent-of-code/util/directions"
	"github.com/MarkusFreitag/advent-of-code/util/matrixutil"
)

var baseTimings = map[rune]int{
	'|': 2,
	'-': 3,
	'F': 5,
	'7': 7,
	'L': 11,
	'J': 13,
}

func printTime(b [][]rune) int {
	var total int
	for y, row := range b {
		for x, tile := range row {
			total += baseTimings[tile] * (1 + y + x*1000)
		}
	}
	return total
}

type Board [][]rune

func (b Board) ValidPt(p image.Point) bool {
	if p.Y < 0 || p.Y >= len(b) {
		return false
	}
	if p.X < 0 || p.X >= len(b[0]) {
		return false
	}
	return true
}

func (b Board) String() string {
	lines := make([]string, len(b))
	for idx, row := range b {
		lines[idx] = string(row)
	}
	return strings.Join(lines, "\n")
}

func (b Board) PossibleTilesAt(pt image.Point) []rune {
	if b[pt.Y][pt.X] != '.' {
		return nil
	}
	pts := []image.Point{
		pt.Add(directions.Down.Point()),
		pt.Add(directions.Right.Point()),
		pt.Add(directions.Up.Point()),
		pt.Add(directions.Left.Point()),
	}
	tiles := make([]rune, 4)
	for idx, p := range pts {
		if b.ValidPt(p) {
			tiles[idx] = b[p.Y][p.X]
		}
	}

	possibleTiles := make([]rune, 0)
	// |
	if util.AnyOf(tiles[0], '.', '|', '7', 'F') &&
		util.NoneOf(tiles[1], '-', '7', 'J') &&
		util.AnyOf(tiles[2], '.', '|', 'L', 'J') &&
		util.NoneOf(tiles[3], '-', 'F', 'L') {
		possibleTiles = append(possibleTiles, '|')
	}

	// -
	if util.NoneOf(tiles[0], '|', '7', 'F') &&
		util.AnyOf(tiles[1], '.', '-', '7', 'J') &&
		util.NoneOf(tiles[2], '|', 'L', 'J') &&
		util.AnyOf(tiles[3], '.', '-', 'F', 'L') {
		possibleTiles = append(possibleTiles, '-')
	}

	// F
	if util.NoneOf(tiles[0], '|', '7', 'F') &&
		util.AnyOf(tiles[1], '.', '-', '7', 'J') &&
		util.AnyOf(tiles[2], '.', '|', 'L', 'J') &&
		util.NoneOf(tiles[3], '-', 'F', 'L') {
		possibleTiles = append(possibleTiles, 'F')
	}

	// 7
	if util.NoneOf(tiles[0], '|', '7', 'F') &&
		util.NoneOf(tiles[1], '-', '7', 'J') &&
		util.AnyOf(tiles[2], '.', '|', 'L', 'J') &&
		util.AnyOf(tiles[3], '.', '-', 'F', 'L') {
		possibleTiles = append(possibleTiles, '7')
	}

	// L
	if util.AnyOf(tiles[0], '.', '|', '7', 'F') &&
		util.AnyOf(tiles[1], '.', '-', '7', 'J') &&
		util.NoneOf(tiles[2], '|', 'L', 'J') &&
		util.NoneOf(tiles[3], '-', 'F', 'L') {
		possibleTiles = append(possibleTiles, 'L')
	}

	// J
	if util.AnyOf(tiles[0], '.', '|', '7', 'F') &&
		util.NoneOf(tiles[1], '-', '7', 'J') &&
		util.NoneOf(tiles[2], '|', 'L', 'J') &&
		util.AnyOf(tiles[3], '.', '-', 'F', 'L') {
		possibleTiles = append(possibleTiles, 'J')
	}

	return possibleTiles
}

func Part1(input string) (string, error) {
	board := Board(matrixutil.FromString(input))

	for {
		var changed bool
		for y := 0; y < len(board); y++ {
			for x := 0; x < len(board[y]); x++ {
				pt := image.Pt(x, y)
				possibleTiles := board.PossibleTilesAt(pt)
				if len(possibleTiles) == 1 {
					board[pt.Y][pt.X] = possibleTiles[0]
					changed = true
				}
			}
		}

		if !changed {
			break
		}
	}

	return strconv.Itoa(printTime(board)), nil
}

func Part2(input string) (string, error) {
	board := Board(matrixutil.FromString(input))

	for {
		var changed bool
		for y := 0; y < len(board); y++ {
			for x := 0; x < len(board[y]); x++ {
				pt := image.Pt(x, y)
				possibleTiles := board.PossibleTilesAt(pt)
				if len(possibleTiles) == 1 {
					board[pt.Y][pt.X] = possibleTiles[0]
					changed = true
				}
			}
		}

		if !changed {
			break
		}
	}

	// fully repair
	for _, row := range board {
		fmt.Println(string(row))
	}

	type Node struct {
		Board string
		Pt    image.Point
	}

	boardFullyRepaired := func(n Node) bool {
		for _, row := range Board(matrixutil.FromString(n.Board)) {
			for _, tile := range row {
				if tile == '.' {
					return false
				}
			}
		}
		return true
	}
	possibleTiles := func(n Node) iter.Seq[Node] {
		return func(yield func(n Node) bool) {
			b := Board(matrixutil.FromString(n.Board))

			np := n.Pt.Add(directions.Right.Point())
			if !b.ValidPt(np) {
				np = image.Pt(0, n.Pt.Y+1)
			}
			if !b.ValidPt(np) {
				return
			}

			tiles := b.PossibleTilesAt(n.Pt)
			if n.Pt.Y == 1 && n.Pt.X == 1 {
				fmt.Printf("tiles: %s\n", string(tiles))
			}
			if len(tiles) == 0 {
				yield(Node{Board: n.Board, Pt: np})
			} else {
				for _, tile := range tiles {
					nb := Board(matrixutil.Copy(matrixutil.Matrix[rune](b)))
					nb[np.Y][np.X] = tile
					if !yield(Node{Board: nb.String(), Pt: np}) {
						return
					}
				}
			}
		}
	}

	node := util.DFS(Node{Board: board.String(), Pt: image.Pt(0, 0)}, possibleTiles, boardFullyRepaired)
	if node == nil {
		return "", errors.New("can't repair board")
	}

	return strconv.Itoa(printTime(Board(matrixutil.FromString(node.Value.Board)))), nil
}
