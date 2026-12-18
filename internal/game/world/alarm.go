package world

import (
	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/constants"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/entity"
	"github.com/efritz/lunar-fever/internal/game/maps"
)

// Alarm is a call point of the base: a button on a wall, which a scientist on the tile of floor in
// front of it presses to raise the alarm. It is a set piece, not solid and not part of the tile map,
// as a terminal is. An alarm that is raised is announced, drawn, and heard, and the nearest npc is
// sent to answer it (npc/answer.go).
type Alarm struct {
	// Tile is the tile of floor the alarm was placed on, and Position the middle of it, which is
	// where a scientist stands to press it and what reach is measured to.
	Tile     maps.Tile
	Position math.Vector

	// Wall is the side of the tile whose wall the button is on, and Button the point on the face of
	// that wall where it is, which is where it is drawn and sounds from.
	Wall   maps.TileSide
	Button math.Vector

	// Raised is true from when a scientist raised it until it is reset (ResetAlarm, ResetAlarms).
	Raised bool
}

// AlarmRaisedEvent says that a scientist raised an alarm that was not raised already.
type AlarmRaisedEvent struct {
	By   entity.Entity
	Tile maps.Tile
}

// alarmButtonReach is how far the button of an alarm is from the middle of its tile: to the face of
// the wall, which stands in from the edge of the tile by its inset and half its thickness.
const alarmButtonReach = float32(constants.TileSize/2 - constants.WallInset - constants.WallHalfThickness)

// AddAlarm places an alarm on a tile of floor, as a button on the first wall of the tile, in the
// order of maps.TileSides. It returns a problem, and changes nothing, if the tile is not floor, has
// a set piece on it already, or has no wall to put the button on.
func (w *World) AddAlarm(tile maps.Tile) error {
	if err := w.checkSetPiece("alarm", tile); err != nil {
		return err
	}

	for _, side := range maps.TileSides {
		if !w.TileMap.HasWall(tile.Row, tile.Col, side) {
			continue
		}

		position := maps.TileCenter(tile.Row, tile.Col)
		w.alarms = append(w.alarms, Alarm{
			Tile:     tile,
			Position: position,
			Wall:     side,
			Button:   position.Add(side.Direction().Muls(alarmButtonReach)),
		})

		return nil
	}

	return FixtureProblem{Name: "alarm", Tile: tile, Reason: "no wall is beside the tile to put the button on"}
}

// Alarms returns the alarms, in the order they were added.
func (w *World) Alarms() []Alarm {
	return w.alarms
}

// RaiseAlarm has a scientist raise the alarm on a tile. It returns false, and does nothing, if
// there is no alarm on the tile or the scientist has fallen. An alarm that is raised already stays
// raised, and is not announced again.
func RaiseAlarm(ctx *World, scientist entity.Entity, tile maps.Tile) bool {
	alarm := ctx.alarmOn(tile)
	if alarm == nil || ctx.Fallen(scientist) {
		return false
	}

	if !alarm.Raised {
		alarm.Raised = true
		ctx.AlarmRaised.Publish(AlarmRaisedEvent{By: scientist, Tile: tile})
	}

	return true
}

// ResetAlarm puts the alarm on a tile back to not raised, and returns false if there is no alarm on
// the tile or it was not raised. An answerer that saw nothing does it (npc/answer.go).
func ResetAlarm(ctx *World, tile maps.Tile) bool {
	alarm := ctx.alarmOn(tile)
	if alarm == nil || !alarm.Raised {
		return false
	}

	alarm.Raised = false

	return true
}

// ResetAlarms puts every alarm back to not raised, and returns how many were raised.
func ResetAlarms(ctx *World) int {
	reset := 0
	for i := range ctx.alarms {
		if ctx.alarms[i].Raised {
			ctx.alarms[i].Raised = false
			reset++
		}
	}

	return reset
}

// AlarmOn returns the alarm on a tile, and false if there is none.
func (w *World) AlarmOn(tile maps.Tile) (Alarm, bool) {
	if alarm := w.alarmOn(tile); alarm != nil {
		return *alarm, true
	}

	return Alarm{}, false
}

// alarmOn returns the alarm on a tile, or nil if there is none.
func (w *World) alarmOn(tile maps.Tile) *Alarm {
	for i := range w.alarms {
		if w.alarms[i].Tile == tile {
			return &w.alarms[i]
		}
	}

	return nil
}

// findAlarm finds an alarm, measured to the middle of its tile.
func findAlarm(ctx *World, from math.Vector, within float32) (Interactable, float32, bool) {
	var nearest Alarm
	found := false

	for _, candidate := range ctx.alarms {
		if distance := candidate.Position.Sub(from).Len(); distance < within {
			nearest, within, found = candidate, distance, true
		}
	}

	return Interactable{Kind: InteractableAlarm, Position: nearest.Position, Tile: nearest.Tile}, within, found
}

func alarmChoices(choices []Choice, ctx *World, scientist entity.Entity, target Interactable) []Choice {
	alarm := ctx.alarmOn(target.Tile)
	return append(choices, Choice{Action: ActionRaiseAlarm, Enabled: alarm != nil && !alarm.Raised && !ctx.Fallen(scientist)})
}

func actAtAlarm(ctx *World, scientist entity.Entity, target Interactable, action Action) bool {
	if action == ActionRaiseAlarm {
		return RaiseAlarm(ctx, scientist, target.Tile)
	}

	return false
}
