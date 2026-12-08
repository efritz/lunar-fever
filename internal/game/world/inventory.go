package world

import (
	"slices"

	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/constants"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/entity"
	"github.com/efritz/lunar-fever/internal/engine/core/physics"
)

// dropGap is the room left between a scientist and the object they set down, so that
// setting it down does not push either of them.
const dropGap = float32(4)

// InventoryComponent is the objects that a scientist is carrying, in the order they were
// picked up.
type InventoryComponent struct {
	Items []entity.Entity
}

// InventoryFull returns true if nothing more can be carried in an inventory, which is when it
// holds Tuning.Body.InventoryCapacity objects.
func (w *World) InventoryFull(c *InventoryComponent) bool {
	return len(c.Items) >= w.Tuning.Body.InventoryCapacity
}

type InventoryComponentType struct{}

var inventoryComponentType = InventoryComponentType{}

func (c *InventoryComponent) ComponentType() InventoryComponentType {
	return inventoryComponentType
}

// CanPickUp returns true if a scientist can take an object into their inventory: they are
// up and have room, and the object is one that nobody is carrying, that is not armed, and
// that is small (a crate is pushed along the floor, and a rover carries it).
// How near it is is not asked here. A scientist finds what is in their reach with
// InteractableFor.
func CanPickUp(ctx *World, scientist, object entity.Entity) bool {
	inventoryComponent, ok := ctx.InventoryComponentManager.GetComponent(scientist)
	if !ok || ctx.InventoryFull(inventoryComponent) || ctx.Fallen(scientist) {
		return false
	}

	objectComponent, ok := ctx.ObjectComponentManager.GetComponent(object)
	return ok && !objectComponent.Carried && !objectComponent.Armed && objectComponent.Kind.Size() == SizeSmall
}

// PickUp takes an object from the floor into the inventory of a scientist. The object has
// no body from then on, and is nowhere in the world until it is set down. It returns
// false, and does nothing, if the scientist cannot pick it up (CanPickUp).
func PickUp(ctx *World, scientist, object entity.Entity) bool {
	if !CanPickUp(ctx, scientist, object) {
		return false
	}

	inventoryComponent, ok := ctx.InventoryComponentManager.GetComponent(scientist)
	if !ok {
		return false
	}
	objectComponent, ok := ctx.ObjectComponentManager.GetComponent(object)
	if !ok {
		return false
	}

	inventoryComponent.Items = append(inventoryComponent.Items, object)
	objectComponent.Carried = true
	ctx.PhysicsComponentManager.RemoveComponent(object)

	return true
}

// Drop sets the object that a scientist picked up last down on the floor in front of them.
// It returns false, and does nothing, if they carry nothing or have nowhere to put it
// (DropSpot).
func Drop(ctx *World, scientist entity.Entity) bool {
	inventoryComponent, ok := ctx.InventoryComponentManager.GetComponent(scientist)
	if !ok {
		return false
	}

	last := lastNotWorn(ctx, inventoryComponent)
	return last >= 0 && DropObject(ctx, scientist, inventoryComponent.Items[last])
}

// DropObject sets an object that a scientist carries down on the floor in front of them. It
// returns false, and does nothing, if they do not carry it, it is a suit they wear, or they have
// nowhere to put it (DropSpot).
func DropObject(ctx *World, scientist, object entity.Entity) bool {
	inventoryComponent, ok := ctx.InventoryComponentManager.GetComponent(scientist)
	if !ok {
		return false
	}

	index := slices.Index(inventoryComponent.Items, object)
	if index < 0 {
		return false
	}

	objectComponent, ok := ctx.ObjectComponentManager.GetComponent(object)
	if !ok || objectComponent.Worn {
		return false
	}

	spot, ok := DropSpot(ctx, scientist)
	if !ok {
		return false
	}

	inventoryComponent.Items = slices.Delete(inventoryComponent.Items, index, index+1)
	objectComponent.Carried = false
	ctx.PhysicsComponentManager.AddComponent(object, &physics.PhysicsComponent{Body: newObjectBody(objectComponent.Kind, spot)})

	// What is asked next, in this update, finds the object where it was put.
	ctx.BodyIndex.Refresh()

	return true
}

// lastNotWorn returns the place in an inventory of the object that was picked up last and is
// not a suit that is worn, or -1 if there is none: what Drop sets down.
func lastNotWorn(ctx *World, inventoryComponent *InventoryComponent) int {
	for i := len(inventoryComponent.Items) - 1; i >= 0; i-- {
		if objectComponent, ok := ctx.ObjectComponentManager.GetComponent(inventoryComponent.Items[i]); ok && !objectComponent.Worn {
			return i
		}
	}

	return -1
}

// DropSpot returns where a scientist would set an object down: on the floor just ahead of
// them, the way they face. The flag is false if they have fallen, are driving a rover, or
// have something in the way there. Nothing is set down through a wall or onto a body.
func DropSpot(ctx *World, scientist entity.Entity) (math.Vector, bool) {
	if ctx.Fallen(scientist) {
		return math.Vector{}, false
	}
	if _, driving := Driving(ctx, scientist); driving {
		return math.Vector{}, false
	}

	physicsComponent, ok := ctx.PhysicsComponentManager.GetComponent(scientist)
	if !ok {
		return math.Vector{}, false
	}
	body := physicsComponent.Body

	// A body faces up the screen at no rotation.
	ahead := body.Rotation.Mul(math.Vector{Y: -1})
	across := ahead.Orthogonalize().Muls(ObjectHalfSize)
	spot := body.Position.Add(ahead.Muls(constants.AgentRadius + dropGap + ObjectHalfSize))

	// Everything from the scientist to the far side of the object has to be clear, so
	// that it is not put beyond a wall that stands between them.
	near := body.Position
	far := spot.Add(ahead.Muls(ObjectHalfSize))
	area := math.BoundsOf(near.Add(across), near.Sub(across), far.Add(across), far.Sub(across))

	if !clear(ctx, area, scientist, scientist) {
		return math.Vector{}, false
	}

	return spot, true
}

// CanLoot returns true if a scientist can take something from one who has fallen: the
// fallen one carries something, and the scientist is up and has room for it.
func CanLoot(ctx *World, scientist, fallen entity.Entity) bool {
	if scientist == fallen || ctx.Fallen(scientist) || !ctx.Fallen(fallen) {
		return false
	}

	inventoryComponent, ok := ctx.InventoryComponentManager.GetComponent(scientist)
	if !ok || ctx.InventoryFull(inventoryComponent) {
		return false
	}

	carried, ok := ctx.InventoryComponentManager.GetComponent(fallen)
	return ok && len(carried.Items) > 0
}

// Loot takes what a fallen scientist carried into the inventory of another, in the order
// it was picked up, for as long as there is room. What does not fit stays on the fallen
// one. It returns false, and does nothing, if nothing can be taken (CanLoot).
func Loot(ctx *World, scientist, fallen entity.Entity) bool {
	if !CanLoot(ctx, scientist, fallen) {
		return false
	}

	inventoryComponent, ok := ctx.InventoryComponentManager.GetComponent(scientist)
	if !ok {
		return false
	}
	carried, ok := ctx.InventoryComponentManager.GetComponent(fallen)
	if !ok {
		return false
	}

	taken := 0
	for _, object := range carried.Items {
		if ctx.InventoryFull(inventoryComponent) {
			break
		}

		// A suit that is looted is taken off, and open
		if objectComponent, ok := ctx.ObjectComponentManager.GetComponent(object); ok && objectComponent.Worn {
			objectComponent.Worn, objectComponent.Sealed = false, false
		}

		inventoryComponent.Items = append(inventoryComponent.Items, object)
		taken++
	}
	carried.Items = carried.Items[taken:]

	return true
}
