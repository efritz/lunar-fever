package world

import (
	"fmt"

	"github.com/efritz/lunar-fever/internal/game/maps"
	"github.com/efritz/lunar-fever/internal/game/maps/rooms"
	"github.com/efritz/lunar-fever/internal/game/world/air"
)

// Vent is two grates on the floor, the ends, that air passes between whatever stands between
// their rooms. It carries air and not bodies: nobody can use it.
type Vent struct {
	// Ends are the floor tiles of the two grates, in the order they were placed.
	Ends [2]maps.Tile
}

// VentProblem says why two tiles that were to be the ends of a vent are not.
type VentProblem struct {
	Ends   [2]maps.Tile
	Reason string
}

func (p VentProblem) Error() string {
	return fmt.Sprintf("the vent from row %d and column %d to row %d and column %d is not one: %s",
		p.Ends[0].Row, p.Ends[0].Col, p.Ends[1].Row, p.Ends[1].Col, p.Reason)
}

// AddVent joins two floor tiles by a vent. It returns a problem, and changes nothing, if an
// end is not floor or the ends are one tile. Both ends in one room is no problem: the vent
// does nothing until a wall comes between them, as a breach or a seal may make it.
func (w *World) AddVent(first, second maps.Tile) error {
	ends := [2]maps.Tile{first, second}

	switch {
	case first == second:
		return VentProblem{Ends: ends, Reason: "its ends are one tile"}
	case w.Rooms.At(first.Row, first.Col) == rooms.Outside, w.Rooms.At(second.Row, second.Col) == rooms.Outside:
		return VentProblem{Ends: ends, Reason: "an end is not on floor"}
	}

	w.vents = append(w.vents, Vent{Ends: ends})
	w.Air.AddDuct(air.Duct{Ends: ends})

	return nil
}

// Vents returns the vents, in the order they were added.
func (w *World) Vents() []Vent {
	return w.vents
}
