package world

import "github.com/efritz/lunar-fever/internal/engine/core/ecs/entity"

// Role is what a scientist is in the base, which a badge says of whoever carries it. A role may
// keep a routine (World.RoutineOf), which says where it goes.
type Role int

const (
	// RoleScientist is anyone of the base who has not been given another role.
	RoleScientist Role = iota

	// RoleFreightHandler takes what is delivered from stores to the rover bay.
	RoleFreightHandler
)

// Name returns the word for a role that a player is shown.
func (r Role) Name() string {
	switch r {
	case RoleScientist:
		return "Scientist"
	case RoleFreightHandler:
		return "Freight handler"
	default:
		return ""
	}
}

// GiveBadge puts a new badge naming a role in the inventory of a scientist. It is issued to
// them (ObjectComponent.IssuedTo) if they have a name. It returns false,
// and gives nothing, if the scientist has no inventory or no room in it.
func GiveBadge(ctx *World, carrier entity.Entity, role Role) bool {
	badge, ok := CreateCarriedObject(ctx, ObjectBadge, carrier)
	if !ok {
		return false
	}

	if objectComponent, ok := ctx.ObjectComponentManager.GetComponent(badge); ok {
		objectComponent.Role = role

		if identity, ok := ctx.IdentityComponentManager.GetComponent(carrier); ok {
			objectComponent.IssuedTo = identity.Initial()
		}
	}

	return true
}

// RoleOf returns the role that a scientist's badge names, and false if they carry none. Of
// two badges it is the one that was picked up first. Nothing else says a scientist's role:
// what they wear and where they stand do not.
func RoleOf(ctx *World, scientist entity.Entity) (Role, bool) {
	inventoryComponent, ok := ctx.InventoryComponentManager.GetComponent(scientist)
	if !ok {
		return 0, false
	}

	for _, item := range inventoryComponent.Carried() {
		if objectComponent, ok := ctx.ObjectComponentManager.GetComponent(item); ok && objectComponent.Kind == ObjectBadge {
			return objectComponent.Role, true
		}
	}

	return 0, false
}

// HasKeycard returns true if a scientist carries a keycard. A keycard is what overrides the
// rules of a door of an air lock for whoever holds it.
func HasKeycard(ctx *World, scientist entity.Entity) bool {
	inventoryComponent, ok := ctx.InventoryComponentManager.GetComponent(scientist)
	if !ok {
		return false
	}

	for _, item := range inventoryComponent.Carried() {
		if objectComponent, ok := ctx.ObjectComponentManager.GetComponent(item); ok && objectComponent.Kind == ObjectKeycard {
			return true
		}
	}

	return false
}
