package air

import (
	"github.com/efritz/lunar-fever/internal/game/maps"
	"github.com/efritz/lunar-fever/internal/game/maps/rooms"
)

// Duct is a vent as the air knows it: two floor tiles, the ends, whose rooms trade air
// whether or not a door or a hole joins them. The ends are tiles and not room ids, so that
// a breach or a seal that merges or splits rooms changes which rooms a duct joins with
// nothing to update. A duct whose ends come to be in one room does nothing.
type Duct struct {
	Ends [2]maps.Tile
}

// ductMsPerTile is how long each tile of the smaller of two rooms adds to the time that the
// difference in pressure between them takes to fall to about a third through a duct. A duct
// is far narrower than a door, so it is four times slower.
const ductMsPerTile = 4 * doorMsPerTile

// AddDuct joins the rooms of two tiles by a duct, after those already added.
func (a *Air) AddDuct(duct Duct) {
	a.ducts = append(a.ducts, duct)
}

// Ducts returns the ducts, in the order they were added.
func (a *Air) Ducts() []Duct { return a.ducts }

// Ventilate lets the air of each pair of rooms that a duct joins even out, a little for each
// update, conserved and weighted by sizes as through an open door but slower. No burst is
// made: the air that goes through a duct moves no body. A room with a hole in its hull that
// a duct gives air to loses it out of the hole.
func (a *Air) Ventilate(partition *rooms.Partition, tileMap *maps.TileMap, elapsedMs int64) {
	exchanged := false

	for _, duct := range a.ducts {
		first, second := partition.At(duct.Ends[0].Row, duct.Ends[0].Col), partition.At(duct.Ends[1].Row, duct.Ends[1].Col)
		if first == second || first == rooms.Outside || second == rooms.Outside {
			continue
		}

		// Both are asked for before either is used: asking may move the states.
		a.roomState(max(first, second))
		if abs(a.roomState(first).Pressure-a.roomState(second).Pressure) < doorEven {
			continue
		}

		exchanged = true
		a.mix(partition, first, second, ductMsPerTile, elapsedMs)
	}

	if exchanged {
		a.ventOpenings(partition, tileMap, false)
	}
}
