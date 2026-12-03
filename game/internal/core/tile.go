package core

// TileType is the kind of terrain or building on a hex.
type TileType int

const (
	Forest TileType = iota + 1
	Grain
	Mountain
	City
)

// String returns the tile type's display name.
func (t TileType) String() string {
	switch t {
	case Forest:
		return "Forest"
	case Grain:
		return "Grain"
	case Mountain:
		return "Mountain"
	case City:
		return "City"
	default:
		return "Unknown"
	}
}
