package world

import (
	"fmt"

	"github.com/efritz/lunar-fever/internal/game/maps"
	"github.com/efritz/lunar-fever/internal/game/maps/rooms"
)

// OutdoorsProblem says why a tile that was to be outdoors is not.
type OutdoorsProblem struct {
	Tile   maps.Tile
	Reason string
}

func (p OutdoorsProblem) Error() string {
	return fmt.Sprintf("the tile at row %d and column %d is not outdoors: %s", p.Tile.Row, p.Tile.Col, p.Reason)
}

// Evacuate makes the room of a tile start with no air: the surface of the moon, which is floor
// that a body can stand on and that nothing keeps air in. The room has to have a hole in its
// hull as well, or it fills again like any sealed room, so it is a problem, and nothing is
// changed, where the room has none or the tile is not floor. It is for a world that has not
// been updated: a room that is emptied later empties through its hole, as a breach makes it.
func (w *World) Evacuate(tile maps.Tile) error {
	id := w.Rooms.At(tile.Row, tile.Col)
	if id == rooms.Outside {
		return OutdoorsProblem{Tile: tile, Reason: "it is not on floor"}
	}

	for _, opening := range w.Rooms.Openings() {
		if opening.Room == id {
			w.Air.Empty(w.Rooms, tile.Row, tile.Col)
			return nil
		}
	}

	return OutdoorsProblem{Tile: tile, Reason: "its room has no hole in its hull, so it would fill with air again"}
}
