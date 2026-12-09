package world

import (
	"fmt"
	"strings"

	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/entity"
	"github.com/efritz/lunar-fever/internal/game/maps"
)

// Terminal is a console that a scientist works at to look up the roles of the base and where
// each goes. It is a set piece on a tile of floor, not solid and not part of the tile map.
type Terminal struct {
	// Tile is the tile the terminal was placed on, and Position the middle of it.
	Tile     maps.Tile
	Position math.Vector
}

// terminalReading is what a terminal is showing the player: the tile of the terminal looked
// at, which stays up until the player is out of its reach.
type terminalReading struct {
	tile maps.Tile
}

// AddTerminal places a terminal on a tile of floor. It returns a problem, and changes nothing,
// if the tile is not floor or has a locker or a terminal on it already.
func (w *World) AddTerminal(tile maps.Tile) error {
	if err := w.checkSetPiece("terminal", tile); err != nil {
		return err
	}

	w.terminals = append(w.terminals, Terminal{Tile: tile, Position: maps.TileCenter(tile.Row, tile.Col)})

	return nil
}

// Terminals returns the terminals, in the order they were added.
func (w *World) Terminals() []Terminal {
	return w.terminals
}

// Roles returns every role there is, in order.
func Roles() []Role {
	return []Role{RoleScientist, RoleFreightHandler}
}

// Where says where a role goes, in the words of a terminal: the names of the stops of its
// routine, or anywhere for a role with none, which is kept from no place.
func (w *World) Where(r Role) string {
	routine, ok := w.RoutineOf(r)
	if !ok {
		return "anywhere"
	}

	return strings.Join(routine.StopNames(), ", ")
}

// RoleListing returns the lines that a terminal shows: each role of the base, how many of
// those alive in it carry a badge that names it, and where it goes. A scientist with no badge
// is of no role, and is not counted.
func RoleListing(ctx *World) []string {
	counts := map[Role]int{}
	for _, scientist := range ctx.ScientistCollection.Entities() {
		if ctx.Fallen(scientist) {
			continue
		}

		if role, ok := RoleOf(ctx, scientist); ok {
			counts[role]++
		}
	}

	var lines []string
	for _, role := range Roles() {
		line := fmt.Sprintf("%s: %d in the base, goes %s", role.Name(), counts[role], ctx.Where(role))
		if held, ok := ctx.heldAt(role); ok {
			line += fmt.Sprintf("; you are at %s, and then %s", held.Stop.Name, held.Next.Name)
		}

		lines = append(lines, line)
	}

	return lines
}

// LookUp has a scientist look at a terminal. If the scientist is the body the player holds,
// the terminal shows the roles of the base (TerminalReading) until they are out of its reach.
// An npc that looks up what it knows already learns nothing the world records.
func LookUp(ctx *World, scientist entity.Entity, tile maps.Tile) bool {
	if !ctx.terminalOn(tile) || ctx.Fallen(scientist) {
		return false
	}

	if controlled, ok := ctx.Controlled(); ok && controlled == scientist {
		ctx.reading = &terminalReading{tile: tile}
	}

	return true
}

// terminalOn returns true if there is a terminal on a tile.
func (w *World) terminalOn(tile maps.Tile) bool {
	for _, terminal := range w.terminals {
		if terminal.Tile == tile {
			return true
		}
	}

	return false
}

// TerminalReading returns the lines a terminal is showing the player, and false if none is:
// the player has not looked anything up, or has gone out of reach of the terminal since.
func (w *World) TerminalReading() ([]string, bool) {
	if w.reading == nil {
		return nil, false
	}

	return RoleListing(w), true
}

// endReadingOutOfReach puts the reading away once the player's body is no longer within reach
// of the terminal it was looking at.
func (w *World) endReadingOutOfReach() {
	if w.reading == nil {
		return
	}

	controlled, ok := w.Controlled()
	if ok {
		if physicsComponent, found := w.PhysicsComponentManager.GetComponent(controlled); found {
			center := maps.TileCenter(w.reading.tile.Row, w.reading.tile.Col)
			if center.Sub(physicsComponent.Body.Position).Len() < w.Tuning.Body.InteractionReach && !w.Fallen(controlled) {
				return
			}
		}
	}

	w.reading = nil
}

// findTerminal finds a terminal, measured to the middle of its tile.
func findTerminal(ctx *World, from math.Vector, within float32) (Interactable, float32, bool) {
	var nearest Terminal
	found := false

	for _, candidate := range ctx.terminals {
		if distance := candidate.Position.Sub(from).Len(); distance < within {
			nearest, within, found = candidate, distance, true
		}
	}

	return Interactable{Kind: InteractableTerminal, Position: nearest.Position, Tile: nearest.Tile}, within, found
}

func terminalChoices(choices []Choice, ctx *World, scientist entity.Entity, target Interactable) []Choice {
	return append(choices, Choice{Action: ActionLookUp, Enabled: ctx.terminalOn(target.Tile) && !ctx.Fallen(scientist)})
}

func actAtTerminal(ctx *World, scientist entity.Entity, target Interactable, action Action) bool {
	if action == ActionLookUp {
		return LookUp(ctx, scientist, target.Tile)
	}

	return false
}
