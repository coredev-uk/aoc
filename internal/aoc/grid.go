package aoc

// Point is a grid position; Y grows downwards, matching line order.
type Point struct{ X, Y int }

func (p Point) Add(q Point) Point { return Point{p.X + q.X, p.Y + q.Y} }

var (
	// Dirs4 are the orthogonal neighbours: up, right, down, left.
	Dirs4 = []Point{{0, -1}, {1, 0}, {0, 1}, {-1, 0}}
	// Dirs8 adds the diagonals to Dirs4.
	Dirs8 = []Point{{0, -1}, {1, -1}, {1, 0}, {1, 1}, {0, 1}, {-1, 1}, {-1, 0}, {-1, -1}}
)

// Grid is a rectangular character grid indexed as Grid[y][x].
type Grid [][]byte

// ParseGrid reads a block of equal-length lines.
func ParseGrid(input string) Grid {
	lines := Lines(input)
	g := make(Grid, len(lines))
	for y, line := range lines {
		g[y] = []byte(line)
	}
	return g
}

// In reports whether p lies inside the grid.
func (g Grid) In(p Point) bool {
	return p.Y >= 0 && p.Y < len(g) && p.X >= 0 && p.X < len(g[p.Y])
}

// At returns the byte at p, or 0 outside the grid.
func (g Grid) At(p Point) byte {
	if !g.In(p) {
		return 0
	}
	return g[p.Y][p.X]
}

// Find returns the first position holding c.
func (g Grid) Find(c byte) (Point, bool) {
	for y, row := range g {
		for x, v := range row {
			if v == c {
				return Point{x, y}, true
			}
		}
	}
	return Point{}, false
}
