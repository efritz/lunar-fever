package world

import (
	"fmt"

	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/entity"
	"github.com/efritz/lunar-fever/internal/game/maps"
)

// FixtureTuning is the numbers of the fixtures that are worked at.
type FixtureTuning struct {
	// LockerCapacity is how many slots a receiving locker has, each of which holds one object.
	LockerCapacity int

	// RackCapacity is how many slots a rack of suits has.
	RackCapacity int
}

// DefaultFixtureTuning returns the numbers of the fixtures that the game was tuned to by hand.
func DefaultFixtureTuning() FixtureTuning {
	return FixtureTuning{LockerCapacity: 8, RackCapacity: 4}
}

// Locker is a receiving locker: a set piece on a tile of floor with a number of slots
// (Tuning.Fixtures.LockerCapacity), each of which holds one object or is empty. A scientist at
// it puts a chosen object they carry in a chosen slot, and takes out what a chosen slot holds,
// so that an object can be handed to the base and found by whoever comes for it. It is not
// solid and not part of the tile map.
type Locker struct {
	// Tile is the tile the locker was placed on, and Position the middle of it.
	Tile     maps.Tile
	Position math.Vector

	// Rack is true for the rack of the suits, which is a locker that takes suits only, has
	// Tuning.Fixtures.RackCapacity slots, and is not called a receiving locker.
	Rack bool

	// store is what is in each slot (SlotStore), which takes small objects only, or suits only
	// for a rack.
	store *SlotStore
}

// Name is what the locker is called.
func (l Locker) Name() string {
	if l.Rack {
		return "Suit rack"
	}

	return "Receiving locker"
}

// capacityOf is how many slots the tuning gives a locker or a rack.
func (w *World) capacityOf(l *Locker) int {
	if l.Rack {
		return w.Tuning.Fixtures.RackCapacity
	}

	return w.Tuning.Fixtures.LockerCapacity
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

	w.lockers = append(w.lockers, &Locker{Tile: tile, Position: maps.TileCenter(tile.Row, tile.Col), store: NewSlotStore(SizeSmall)})

	return nil
}

// AddRack places a rack of suits on a tile of floor: a locker that holds suits and nothing else.
// It returns a problem, and changes nothing, if the tile is not floor or has a locker, a rack,
// or a terminal on it already.
func (w *World) AddRack(tile maps.Tile) error {
	if err := w.checkSetPiece("suit rack", tile); err != nil {
		return err
	}

	w.lockers = append(w.lockers, &Locker{Tile: tile, Position: maps.TileCenter(tile.Row, tile.Col), Rack: true, store: NewKindStore(ObjectSuit)})

	return nil
}

// checkSetPiece returns a problem if a locker or terminal cannot go on a tile.
func (w *World) checkSetPiece(name string, tile maps.Tile) error {
	if !w.TileMap.CanHoldItem(tile.Row, tile.Col) {
		return FixtureProblem{Name: name, Tile: tile, Reason: "the tile is not free floor"}
	}

	if w.setPieceOn(tile) {
		return FixtureProblem{Name: name, Tile: tile, Reason: "another locker, rack, terminal, or alarm is on the tile"}
	}

	return nil
}

// setPieceOn returns true if a locker, terminal, or alarm is on a tile.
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

	return w.alarmOn(tile) != nil
}

// Lockers returns the receiving lockers, in the order they were added. What each holds is
// asked of the world (LockerSlots).
func (w *World) Lockers() []Locker {
	lockers := make([]Locker, len(w.lockers))
	for i, locker := range w.lockers {
		lockers[i] = *locker
		lockers[i].store = locker.store.Clone()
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

// slotFree returns true if a slot can be put an object in: it is one of the slots the tuning
// gives the locker, and it is empty. A slot past the tuned number that still holds an object
// (the number was lowered since) can be emptied and not filled again.
func (w *World) slotFree(l *Locker, slot int) bool {
	return l.store.Free(slot, w.capacityOf(l))
}

// firstFree returns the first slot that an object can be put in, and false if every slot is
// filled.
func (w *World) firstFree(l *Locker) (int, bool) {
	return l.store.FirstFree(w.capacityOf(l))
}

// LockerSlots returns the slots of the locker on a tile, from the first: as many as the tuning
// gives it, or more while a slot past that number still holds an object. It returns nil if
// there is no locker there.
func (w *World) LockerSlots(tile maps.Tile) []LockerSlot {
	locker, ok := w.lockerOn(tile)
	if !ok {
		return nil
	}

	return locker.store.Slots(w.capacityOf(locker))
}

// LockerHolds returns the objects that the locker on a tile holds, in the order of their slots,
// and nil if there is no locker there or it is empty.
func (w *World) LockerHolds(tile maps.Tile) []entity.Entity {
	locker, ok := w.lockerOn(tile)
	if !ok {
		return nil
	}

	return locker.store.Held()
}

// carries returns the index in the inventory of a scientist of an object they carry, and
// false if they are not up, have no inventory, or do not carry it.
func (w *World) carries(scientist, object entity.Entity) (*InventoryComponent, int, bool) {
	if w.Fallen(scientist) {
		return nil, 0, false
	}

	inventoryComponent, ok := w.InventoryComponentManager.GetComponent(scientist)
	if !ok {
		return nil, 0, false
	}

	i := inventoryComponent.IndexOf(object)
	return inventoryComponent, i, i >= 0
}

// CanStowAt returns true if a scientist can put an object they carry in a slot of the locker on
// a tile: they are up and carry it, and the slot is one of the locker's and is empty.
func CanStowAt(ctx *World, scientist entity.Entity, tile maps.Tile, object entity.Entity, slot int) bool {
	locker, ok := ctx.lockerOn(tile)
	if !ok || !ctx.slotFree(locker, slot) {
		return false
	}

	if objectComponent, ok := ctx.ObjectComponentManager.GetComponent(object); !ok || locker.store.Accepts(objectComponent.Kind) != nil {
		return false
	}

	_, _, carried := ctx.carries(scientist, object)
	return carried
}

// StowAt puts an object a scientist carries in a slot of the locker on a tile. It returns
// false, and does nothing, if they cannot (CanStowAt). How near they are is not asked.
func StowAt(ctx *World, scientist entity.Entity, tile maps.Tile, object entity.Entity, slot int) bool {
	if !CanStowAt(ctx, scientist, tile, object, slot) {
		return false
	}

	locker, _ := ctx.lockerOn(tile)
	inventoryComponent, _, _ := ctx.carries(scientist, object)
	inventoryComponent.remove(object)
	if objectComponent, ok := ctx.ObjectComponentManager.GetComponent(object); ok {
		// A suit that is hung up is taken off, and open
		objectComponent.Worn, objectComponent.Sealed = false, false
	}
	locker.store.Put(slot, object)

	return true
}

// CanStow returns true if a scientist can put what they carried last in the locker on a tile,
// in the first slot that is empty: they are up and carry something, and the locker has a slot
// free. It is what Put in asks of an npc that is told no slot (`lockerWork`).
func CanStow(ctx *World, scientist entity.Entity, tile maps.Tile) bool {
	_, _, ok := stowFirst(ctx, scientist, tile)
	return ok
}

// stowFirst returns what Put in with no slot chosen would do: the object that a scientist picked up
// last, and the first empty slot of the locker on a tile.
func stowFirst(ctx *World, scientist entity.Entity, tile maps.Tile) (entity.Entity, int, bool) {
	locker, ok := ctx.lockerOn(tile)
	if !ok || ctx.Fallen(scientist) {
		return entity.Entity{}, 0, false
	}

	slot, ok := ctx.firstFree(locker)
	if !ok {
		return entity.Entity{}, 0, false
	}

	inventoryComponent, ok := ctx.InventoryComponentManager.GetComponent(scientist)
	carried := inventoryComponent.Carried()
	if !ok || len(carried) == 0 {
		return entity.Entity{}, 0, false
	}

	last := carried[len(carried)-1]
	if objectComponent, ok := ctx.ObjectComponentManager.GetComponent(last); !ok || locker.store.Accepts(objectComponent.Kind) != nil {
		return entity.Entity{}, 0, false
	}

	return last, slot, true
}

// Stow puts the object that a scientist picked up last in the first empty slot of the locker on
// a tile. It returns false, and does nothing, if they cannot (CanStow). How near they are is
// not asked.
func Stow(ctx *World, scientist entity.Entity, tile maps.Tile) bool {
	object, slot, ok := stowFirst(ctx, scientist, tile)
	return ok && StowAt(ctx, scientist, tile, object, slot)
}

// CanRetrieveFrom returns true if a scientist can take out what a slot of the locker on a tile
// holds: the slot holds something, and they are up and have room to carry it.
func CanRetrieveFrom(ctx *World, scientist entity.Entity, tile maps.Tile, slot int) bool {
	locker, ok := ctx.lockerOn(tile)
	if !ok || !locker.store.Filled(slot) || ctx.Fallen(scientist) {
		return false
	}

	inventoryComponent, ok := ctx.InventoryComponentManager.GetComponent(scientist)
	return ok && !ctx.InventoryFull(inventoryComponent)
}

// RetrieveFrom takes what a slot of the locker on a tile holds into the inventory of a
// scientist. It returns false, and does nothing, if they cannot (CanRetrieveFrom).
func RetrieveFrom(ctx *World, scientist entity.Entity, tile maps.Tile, slot int) bool {
	if !CanRetrieveFrom(ctx, scientist, tile, slot) {
		return false
	}

	locker, _ := ctx.lockerOn(tile)
	inventoryComponent, ok := ctx.InventoryComponentManager.GetComponent(scientist)
	if !ok {
		return false
	}

	ctx.putInInventory(inventoryComponent, locker.store.Take(slot))

	return true
}

// CanRetrieve returns true if a scientist can take out what the first filled slot of the
// locker on a tile holds. It is what Take out asks of an npc that is told no slot (`lockerWork`).
func CanRetrieve(ctx *World, scientist entity.Entity, tile maps.Tile) bool {
	slot, ok := firstFilledOn(ctx, tile)
	return ok && CanRetrieveFrom(ctx, scientist, tile, slot)
}

// Retrieve takes what the first filled slot of the locker on a tile holds into the inventory of
// a scientist. It returns false, and does nothing, if they cannot (CanRetrieve).
func Retrieve(ctx *World, scientist entity.Entity, tile maps.Tile) bool {
	slot, ok := firstFilledOn(ctx, tile)
	return ok && RetrieveFrom(ctx, scientist, tile, slot)
}

// IsRack returns true if the locker on a tile is a rack of suits.
func (w *World) IsRack(tile maps.Tile) bool {
	locker, ok := w.lockerOn(tile)
	return ok && locker.Rack
}

// CanSuitUpFrom returns true if a scientist can put on the suit a slot of the rack on a tile
// holds: the locker is a rack, they can take the suit out (CanRetrieveFrom), and they wear no suit.
func CanSuitUpFrom(ctx *World, scientist entity.Entity, tile maps.Tile, slot int) bool {
	locker, ok := ctx.lockerOn(tile)
	if !ok || !locker.Rack || !CanRetrieveFrom(ctx, scientist, tile, slot) {
		return false
	}

	_, wearing := WearsSuit(ctx, scientist)
	return !wearing
}

// SuitUpFrom takes the suit that a slot of the rack on a tile holds and puts it on, with the helmet
// open, in one step. It returns false, and does nothing, if they cannot (CanSuitUpFrom).
func SuitUpFrom(ctx *World, scientist entity.Entity, tile maps.Tile, slot int) bool {
	if !CanSuitUpFrom(ctx, scientist, tile, slot) {
		return false
	}

	locker, _ := ctx.lockerOn(tile)
	suit, _ := locker.store.At(slot)

	return RetrieveFrom(ctx, scientist, tile, slot) && PutOn(ctx, scientist, suit)
}

// firstSuitUp returns the first slot of the rack on a tile that a scientist can put the suit of
// on. It is what Put on asks of an npc that is told no slot (`lockerWork`).
func firstSuitUp(ctx *World, scientist entity.Entity, tile maps.Tile) (int, bool) {
	slot, ok := firstFilledOn(ctx, tile)
	return slot, ok && CanSuitUpFrom(ctx, scientist, tile, slot)
}

// firstFilledOn returns the first slot that holds something in the locker on a tile.
func firstFilledOn(ctx *World, tile maps.Tile) (int, bool) {
	locker, ok := ctx.lockerOn(tile)
	if !ok {
		return 0, false
	}

	return locker.store.FirstFilled()
}

// Stock puts a new object of a kind in the first empty slot of the locker on a tile, as if it
// had been handed in. It returns false, and creates nothing, if there is no locker there or it
// has no slot free, or the kind is large (a crate does not fit).
func (w *World) Stock(tile maps.Tile, kind ObjectKind) bool {
	locker, ok := w.lockerOn(tile)
	if !ok {
		return false
	}

	slot, ok := w.firstFree(locker)
	return ok && w.StockAt(tile, kind, slot)
}

// StockAt puts a new object of a kind in a slot of the locker on a tile. It returns false, and
// creates nothing, if there is no locker there or the slot is not one of its own or is filled.
func (w *World) StockAt(tile maps.Tile, kind ObjectKind, slot int) bool {
	locker, ok := w.lockerOn(tile)
	if !ok || locker.store.Accepts(kind) != nil || !w.slotFree(locker, slot) {
		return false
	}

	object := CreateObject(w, kind, locker.Position)
	if objectComponent, ok := w.ObjectComponentManager.GetComponent(object); ok {
		objectComponent.Carried = true
	}
	w.PhysicsComponentManager.RemoveComponent(object)
	locker.store.Put(slot, object)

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

// lockerChoices is the ring of a locker, which is one place however many slots it has: Open,
// which the world does nothing for, and the client answers with the panel of the slots. What
// is done at a slot is Put in and Take out (lockerWork), through InteractAtSlot, or through
// Interact for an npc that is told to act on the first slot that fits (the first empty one, the
// first filled one).
func lockerChoices(choices []Choice, ctx *World, scientist entity.Entity, target Interactable) []Choice {
	return append(choices, Choice{Action: ActionOpenLocker, Enabled: !ctx.Fallen(scientist)})
}

// lockerWork is what can be done at a locker and is not on its ring: Put in and Take out, which
// Interact and InteractAtSlot check as they do the choices of a ring.
func lockerWork(choices []Choice, ctx *World, scientist entity.Entity, target Interactable) []Choice {
	choices = append(choices,
		Choice{Action: ActionStow, Enabled: CanStow(ctx, scientist, target.Tile)},
		Choice{Action: ActionRetrieve, Enabled: CanRetrieve(ctx, scientist, target.Tile)},
	)

	// Put on is a rack's alone: a suit from its first full slot, put on at once
	if locker, ok := ctx.lockerOn(target.Tile); ok && locker.Rack {
		_, can := firstSuitUp(ctx, scientist, target.Tile)
		choices = append(choices, Choice{Action: ActionPutOn, Enabled: can})
	}

	return choices
}

func actAtLocker(ctx *World, scientist entity.Entity, target Interactable, action Action) bool {
	switch action {
	case ActionStow:
		return Stow(ctx, scientist, target.Tile)
	case ActionRetrieve:
		return Retrieve(ctx, scientist, target.Tile)
	case ActionPutOn:
		slot, ok := firstSuitUp(ctx, scientist, target.Tile)
		return ok && SuitUpFrom(ctx, scientist, target.Tile, slot)
	}

	return false
}

// slotPick is the slot, and for Put in the object, that a caller chose at a locker, in place of
// the first that fits.
type slotPick struct {
	slot   int
	object entity.Entity
}

// actAtLockerSlot does Put in or Take out at the slot that was chosen.
func actAtLockerSlot(ctx *World, scientist entity.Entity, target Interactable, action Action, pick slotPick) bool {
	switch action {
	case ActionUnload:
		return UnloadAt(ctx, scientist, target.Entity, pick.slot)
	case ActionStow:
		return StowAt(ctx, scientist, target.Tile, pick.object, pick.slot)
	case ActionRetrieve:
		return RetrieveFrom(ctx, scientist, target.Tile, pick.slot)
	case ActionPutOn:
		return SuitUpFrom(ctx, scientist, target.Tile, pick.slot)
	}

	return false
}

// InteractAtSlot is Interact at a receiving locker, for Put in or Take out at the slot a caller
// chose (and at a rover, for Unload of a slot): Put in puts the object they chose, which must be one the scientist carries, in the
// slot, and Take out takes out what the slot holds (object is not asked). It checks what
// Interact does (the scientist is alive, over its cooldown, and in reach of the locker), and
// that the locker offers the action (`lockerWork`), and then that the slot fits. It returns false, does nothing,
// and costs no cooldown for any other action or kind of thing and for a slot that does not fit.
func InteractAtSlot(ctx *World, scientist entity.Entity, target Interactable, action Action, slot int, object entity.Entity) bool {
	atLocker := target.Kind == InteractableLocker && (action == ActionStow || action == ActionRetrieve || action == ActionPutOn)
	atRover := target.Kind == InteractableRover && action == ActionUnload
	if !atLocker && !atRover {
		return false
	}

	return interact(ctx, scientist, target, action, &slotPick{slot: slot, object: object})
}
