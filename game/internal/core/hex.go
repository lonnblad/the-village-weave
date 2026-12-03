package core

// Hex is a position on the hex grid in axial coordinates.
// See https://www.redblobgames.com/grids/hexagons/ for the coordinate system.
type Hex struct {
	Q, R int
}

// The six neighbor directions, starting east and going counter-clockwise.
// Neighbors and Board.SameNeighbors use this order.
const (
	East = iota
	NorthEast
	NorthWest
	West
	SouthWest
	SouthEast
)

// axialDirections lists the neighbor offsets in direction order.
var axialDirections = [6]Hex{
	{1, 0}, {1, -1}, {0, -1}, {-1, 0}, {-1, 1}, {0, 1},
}

// S returns the implied third cube coordinate (q + r + s = 0).
func (h Hex) S() int { return -h.Q - h.R }

// Add returns h shifted by o.
func (h Hex) Add(o Hex) Hex { return Hex{h.Q + o.Q, h.R + o.R} }

// Neighbors returns the six hexes that share an edge with h.
func (h Hex) Neighbors() [6]Hex {
	var out [6]Hex
	for i, d := range axialDirections {
		out[i] = h.Add(d)
	}
	return out
}

// Distance returns the number of steps between h and o.
func (h Hex) Distance(o Hex) int {
	dq, dr, ds := h.Q-o.Q, h.R-o.R, h.S()-o.S()
	return max(abs(dq), abs(dr), abs(ds))
}

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}
