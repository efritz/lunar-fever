package maps

import (
	"fmt"
	stdmath "math"

	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/constants"
)

// RoverClearance returns why a rover could not be parked in the middle of a tile, facing up
// the screen, and nil if there is room for it: the tiles that its body (constants.RoverHalfWidth
// across and constants.RoverHalfLength along) reaches over are all floor with no fixture on
// them, no wall or door stands between two of them, and it does not overlap a rover parked on
// any of the other tiles. The message says what is in the way.
func (m *TileMap) RoverClearance(row, col int, others []Tile) error {
	if !m.GetBit(row, col, FloorBit) {
		return fmt.Errorf("a rover cannot be parked where there is no floor")
	}

	middle := TileCenter(row, col)
	reach := math.Vector{X: constants.RoverHalfWidth, Y: constants.RoverHalfLength}
	first := TileAt(middle.Sub(reach))
	last := TileAt(middle.Add(reach))

	for r := first.Row; r <= last.Row; r++ {
		for c := first.Col; c <= last.Col; c++ {
			switch {
			case !m.GetBit(r, c, FloorBit):
				return fmt.Errorf("a rover needs the room of 3.4 tiles by 3.8 around its tile, and the edge of the floor is in it")
			case m.hasFixtureAt(r, c):
				return fmt.Errorf("a rover needs the room of 3.4 tiles by 3.8 around its tile, and a fixture is in it")
			}

			if c < last.Col && m.HasBarrier(r, c, EastSide) || r < last.Row && m.HasBarrier(r, c, SouthSide) {
				return fmt.Errorf("a rover needs the room of 3.4 tiles by 3.8 around its tile, and a wall or a door is in it")
			}
		}
	}

	for _, other := range others {
		if other == (Tile{Row: row, Col: col}) {
			continue
		}

		across := stdmath.Abs(float64(other.Col-col)) * constants.TileSize
		along := stdmath.Abs(float64(other.Row-row)) * constants.TileSize
		if across < 2*float64(constants.RoverHalfWidth) && along < 2*float64(constants.RoverHalfLength) {
			return fmt.Errorf("a rover needs the room of 3.4 tiles by 3.8 around its tile, and another rover is in it")
		}
	}

	return nil
}

func (m *TileMap) hasFixtureAt(row, col int) bool {
	_, covered := m.FixtureCovering(row, col)
	return covered
}
