package world

import (
	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/entity"
	"github.com/efritz/lunar-fever/internal/game/maps"
)

// Alarm is a call point of the base: a scientist at it raises the alarm. It is a set piece on a
// tile of floor, not solid and not part of the tile map, as a terminal is. What the base does about
// an alarm that is raised is a later feature: here it is raised, announced, and drawn.
type Alarm struct {
	// Tile is the tile the alarm was placed on, and Position the middle of it.
	Tile     maps.Tile
	Position math.Vector

	// Raised is true from when a scientist raised it until it is reset (ResetAlarms).
	Raised bool
}

// AlarmRaisedEvent says that a scientist raised an alarm that was not raised already.
type AlarmRaisedEvent struct {
	By   entity.Entity
	Tile maps.Tile
}

// AddAlarm places an alarm on a tile of floor. It returns a problem, and changes nothing, if the
// tile is not floor or has a set piece on it already.
func (w *World) AddAlarm(tile maps.Tile) error {
	if err := w.checkSetPiece("alarm", tile); err != nil {
		return err
	}

	w.alarms = append(w.alarms, Alarm{Tile: tile, Position: maps.TileCenter(tile.Row, tile.Col)})

	return nil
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
