package world

import (
	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/constants"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/entity"
	"github.com/efritz/lunar-fever/internal/engine/core/physics"
)

// ObjectHalfSize is half the width and height of the body of an object lying on the floor,
// which is a square. It is small beside a scientist, whose body reaches 26 from its middle.
const ObjectHalfSize = float32(8)

// ObjectKind is what sort of thing an object is.
type ObjectKind int

const (
	// ObjectCharge is an explosive charge, which breaches the wall it lies by when it is
	// armed and its fuse has run out (Arm).
	ObjectCharge ObjectKind = iota

	// ObjectBeacon is a small emitter that does nothing the world can tell. It hums, which
	// is for the game's client to decide: the world only has it lie there and be carried.
	ObjectBeacon

	// ObjectCase is a sample case: something to be taken, carried, and handed over. The world
	// can tell nothing of what is in it.
	ObjectCase

	// ObjectBadge names the role of whoever carries it (ObjectComponent.Role, RoleOf).
	ObjectBadge

	// ObjectKeycard overrides the door of an air lock for whoever carries it (HasKeycard).
	ObjectKeycard
)

// Name returns the word for a kind of object that a player is shown.
func (k ObjectKind) Name() string {
	switch k {
	case ObjectCharge:
		return "Charge"
	case ObjectBeacon:
		return "Beacon"
	case ObjectCase:
		return "Case"
	case ObjectBadge:
		return "Badge"
	case ObjectKeycard:
		return "Keycard"
	default:
		return ""
	}
}

// ObjectComponent is what is recorded of an object: a thing of the world that is neither
// part of the base nor a scientist, and that a scientist can carry.
type ObjectComponent struct {
	Kind ObjectKind

	// Carried is true while the object is in an inventory, which says whose. A carried
	// object has no body: it is nowhere in the world until it is set down.
	Carried bool

	// Armed is true for a charge whose fuse is running, and FuseMs is then the time that is
	// left of it. The charge system counts it down and sets the charge off.
	Armed  bool
	FuseMs int64

	// Role is the role a badge names. It is the scientist's for any other object, which has
	// none.
	Role Role
}

type ObjectComponentType struct{}

var objectComponentType = ObjectComponentType{}

func (c *ObjectComponent) ComponentType() ObjectComponentType {
	return objectComponentType
}

// CreateObject creates an object of a kind, lying on the floor at a position.
func CreateObject(ctx *World, kind ObjectKind, position math.Vector) entity.Entity {
	object := ctx.EntityManager.Create()
	ctx.GroupManager.AddGroup(object, constants.KindObject)
	ctx.ObjectComponentManager.AddComponent(object, &ObjectComponent{Kind: kind})
	ctx.PhysicsComponentManager.AddComponent(object, &physics.PhysicsComponent{Body: newObjectBody(position)})

	return object
}

// newObjectBody returns the body of an object lying on the floor at a position. It is
// about a seventh of the mass of a scientist, so one who walks into it pushes it along.
func newObjectBody(position math.Vector) *physics.Body {
	body := physics.NewBody(constants.KindObject, []physics.Fixture{
		physics.NewBasicFixture(
			0, 0, ObjectHalfSize, ObjectHalfSize, // bounds
			0.3, 0.2, // material
			0, 0, // friction
		),
	})
	body.Position = position

	return body
}

// CreateCarriedObject creates an object of a kind in the inventory of a scientist, with no
// body. It returns false, and creates nothing, if the scientist has no inventory or no room
// in it.
func CreateCarriedObject(ctx *World, kind ObjectKind, carrier entity.Entity) (entity.Entity, bool) {
	inventoryComponent, ok := ctx.InventoryComponentManager.GetComponent(carrier)
	if !ok || ctx.InventoryFull(inventoryComponent) {
		return entity.Entity{}, false
	}

	object := ctx.EntityManager.Create()
	ctx.GroupManager.AddGroup(object, constants.KindObject)
	ctx.ObjectComponentManager.AddComponent(object, &ObjectComponent{Kind: kind, Carried: true})
	inventoryComponent.Items = append(inventoryComponent.Items, object)

	return object, true
}
