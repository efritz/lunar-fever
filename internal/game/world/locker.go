package world

import (
	"fmt"

	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/entity"
	"github.com/efritz/lunar-fever/internal/game/maps"
)

// FixtureTuning is the numbers of the fixtures that are worked at.
type FixtureTuning struct {
	// LockerCapacity is how many objects a receiving locker holds at once.
	LockerCapacity int
}

// DefaultFixtureTuning returns the numbers of the fixtures that the game was tuned to by hand.
func DefaultFixtureTuning() FixtureTuning {
	return FixtureTuning{LockerCapacity: 8}
}

// Locker is a receiving locker: a set piece on a tile of floor that holds objects. A scientist
// at it puts what they carry in, and takes out what is there, so that an object can be handed
// to the base and found by whoever comes for it. It is not solid and not part of the tile map.
type Locker struct {
	// Tile is the tile the locker was placed on, and Position the middle of it.
	Tile     maps.Tile
	Position math.Vector

	// held is what is in it, in the order it was put in. An object in a locker is carried
	// (ObjectComponent.Carried) and has no body, as one in an inventory has none, so that it
	// is in exactly one of the floor, an inventory, and a locker.
	held []entity.Entity
}

// FixtureProblem says why a tile that was to be a locker or a terminal is not.
type FixtureProblem struct {
	Name   string
	Tile   maps.Tile
	Reason string
}

func (p FixtureProblem) Error() string {
	return fmt.Sprintf("the %s at row %d and column %d is not one: %s", p.Name, p.Tile.Row, p.Tile.Col, p.Reason)
}

// AddLocker places a receiving locker on a tile of floor. It returns a problem, and changes
// nothing, if the tile is not floor or has a locker or a terminal on it already.
func (w *World) AddLocker(tile maps.Tile) error {
	if err := w.checkSetPiece("receiving locker", tile); err != nil {
		return err
	}

	w.lockers = append(w.lockers, &Locker{Tile: tile, Position: maps.TileCenter(tile.Row, tile.Col)})

	return nil
}

// checkSetPiece returns a problem if a locker or terminal cannot go on a tile.
func (w *World) checkSetPiece(name string, tile maps.Tile) error {
	if !w.TileMap.CanHoldItem(tile.Row, tile.Col) {
		return FixtureProblem{Name: name, Tile: tile, Reason: "the tile is not free floor"}
	}

	if w.setPieceOn(tile) {
		return FixtureProblem{Name: name, Tile: tile, Reason: "another locker or terminal is on the tile"}
	}

	return nil
}

// setPieceOn returns true if a locker or terminal is on a tile.
func (w *World) setPieceOn(tile maps.Tile) bool {
	for _, locker := range w.lockers {
		if locker.Tile == tile {
			return true
		}
	}

	for _, terminal := range w.terminals {
		if terminal.Tile == tile {
			return true
		}
	}

	return false
}

// Lockers returns the receiving lockers, in the order they were added. What each holds is
// asked of the world (LockerHolds).
func (w *World) Lockers() []Locker {
	lockers := make([]Locker, len(w.lockers))
	for i, locker := range w.lockers {
		lockers[i] = *locker
	}

	return lockers
}

// lockerOn returns the locker on a tile, and false if there is none.
func (w *World) lockerOn(tile maps.Tile) (*Locker, bool) {
	for _, locker := range w.lockers {
		if locker.Tile == tile {
			return locker, true
		}
	}

	return nil, false
}

// LockerHolds returns what the locker on a tile holds, in the order it was put in, and nil if
// there is no locker there or it is empty.
func (w *World) LockerHolds(tile maps.Tile) []entity.Entity {
	locker, ok := w.lockerOn(tile)
	if !ok || len(locker.held) == 0 {
		return nil
	}

	return append([]entity.Entity(nil), locker.held...)
}

// CanStow returns true if a scientist can put what they carried last in the locker on a tile:
// they are up and carry something, and the locker has room.
func CanStow(ctx *World, scientist entity.Entity, tile maps.Tile) bool {
	locker, ok := ctx.lockerOn(tile)
	if !ok || len(locker.held) >= ctx.Tuning.Fixtures.LockerCapacity || ctx.Fallen(scientist) {
		return false
	}

	inventoryComponent, ok := ctx.InventoryComponentManager.GetComponent(scientist)
	return ok && len(inventoryComponent.Items) > 0
}

// Stow puts the object that a scientist picked up last in the locker on a tile. It returns
// false, and does nothing, if they cannot (CanStow). How near they are is not asked.
func Stow(ctx *World, scientist entity.Entity, tile maps.Tile) bool {
	if !CanStow(ctx, scientist, tile) {
		return false
	}

	locker, _ := ctx.lockerOn(tile)
	inventoryComponent, ok := ctx.InventoryComponentManager.GetComponent(scientist)
	if !ok {
		return false
	}

	last := len(inventoryComponent.Items) - 1
	locker.held = append(locker.held, inventoryComponent.Items[last])
	inventoryComponent.Items = inventoryComponent.Items[:last]

	return true
}

// CanRetrieve returns true if a scientist can take the object that was put in the locker on a
// tile last: it holds something, and they are up and have room to carry it.
func CanRetrieve(ctx *World, scientist entity.Entity, tile maps.Tile) bool {
	locker, ok := ctx.lockerOn(tile)
	if !ok || len(locker.held) == 0 || ctx.Fallen(scientist) {
		return false
	}

	inventoryComponent, ok := ctx.InventoryComponentManager.GetComponent(scientist)
	return ok && !ctx.InventoryFull(inventoryComponent)
}

// Retrieve takes the object that was put in the locker on a tile last into the inventory of a
// scientist. It returns false, and does nothing, if they cannot (CanRetrieve).
func Retrieve(ctx *World, scientist entity.Entity, tile maps.Tile) bool {
	if !CanRetrieve(ctx, scientist, tile) {
		return false
	}

	locker, _ := ctx.lockerOn(tile)
	inventoryComponent, ok := ctx.InventoryComponentManager.GetComponent(scientist)
	if !ok {
		return false
	}

	last := len(locker.held) - 1
	inventoryComponent.Items = append(inventoryComponent.Items, locker.held[last])
	locker.held = locker.held[:last]

	return true
}

// Stock puts a new object of a kind in the locker on a tile, as if it had been handed in. It
// returns false, and creates nothing, if there is no locker there or it is full.
func (w *World) Stock(tile maps.Tile, kind ObjectKind) bool {
	locker, ok := w.lockerOn(tile)
	if !ok || len(locker.held) >= w.Tuning.Fixtures.LockerCapacity {
		return false
	}

	object := CreateObject(w, kind, locker.Position)
	if objectComponent, ok := w.ObjectComponentManager.GetComponent(object); ok {
		objectComponent.Carried = true
	}
	w.PhysicsComponentManager.RemoveComponent(object)
	locker.held = append(locker.held, object)

	return true
}

// findLocker finds a receiving locker, measured to the middle of its tile.
func findLocker(ctx *World, from math.Vector, within float32) (Interactable, float32, bool) {
	var nearest *Locker
	for _, candidate := range ctx.lockers {
		if distance := candidate.Position.Sub(from).Len(); distance < within {
			nearest, within = candidate, distance
		}
	}

	if nearest == nil {
		return Interactable{}, 0, false
	}

	return Interactable{Kind: InteractableLocker, Position: nearest.Position, Tile: nearest.Tile}, within, true
}

func lockerChoices(choices []Choice, ctx *World, scientist entity.Entity, target Interactable) []Choice {
	return append(choices,
		Choice{Action: ActionStow, Enabled: CanStow(ctx, scientist, target.Tile)},
		Choice{Action: ActionRetrieve, Enabled: CanRetrieve(ctx, scientist, target.Tile)},
	)
}

func actAtLocker(ctx *World, scientist entity.Entity, target Interactable, action Action) bool {
	switch action {
	case ActionStow:
		return Stow(ctx, scientist, target.Tile)
	case ActionRetrieve:
		return Retrieve(ctx, scientist, target.Tile)
	}

	return false
}
