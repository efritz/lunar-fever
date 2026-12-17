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
	// ObjectCharge is an explosive charge, which breaches the wall it lies by and hurts and
	// throws what is about it when it is armed and its fuse has run out (Arm, Detonate).
	ObjectCharge ObjectKind = iota

	// ObjectCase is a sample case: something to be taken, carried, and handed over. The world
	// can tell nothing of what is in it.
	ObjectCase

	// ObjectBadge names the role of whoever carries it (ObjectComponent.Role, RoleOf).
	ObjectBadge

	// ObjectKeycard overrides the door of an air lock for whoever carries it (HasKeycard).
	ObjectKeycard

	// ObjectCrate is a crate: freight too big for a body to carry, which a body pushes along the
	// floor and a rover carries (SizeLarge).
	ObjectCrate

	// ObjectSuit is a space suit: worn by a scientist who carries it, and sealed where there is
	// air (suit.go).
	ObjectSuit

	// ObjectCanister is a canister of air that fits a suit: it is what the suit is breathed from
	// (suit.go), and is changed for another when it is used up.
	ObjectCanister
)

// ObjectSize is how big a kind of object is, which is the one thing that every place an object
// can be kept asks: whether it fits.
type ObjectSize int

const (
	// SizeSmall is what a body carries in its inventory and a locker holds. Every kind is
	// small but the crate.
	SizeSmall ObjectSize = iota

	// SizeLarge is what a body cannot carry, and has a body of its own on the floor that is
	// larger and heavier than a small object's.
	SizeLarge
)

// CrateHalfSize is half the width and height of the body of a crate lying on the floor: a 40
// unit square, beside the 52 of a scientist.
const CrateHalfSize = float32(20)

// Size returns how big an object of the kind is.
func (k ObjectKind) Size() ObjectSize {
	if k == ObjectCrate {
		return SizeLarge
	}

	return SizeSmall
}

// HalfSize returns half the width and height of the body of an object of the kind lying on
// the floor.
func (k ObjectKind) HalfSize() float32 {
	if k.Size() == SizeLarge {
		return CrateHalfSize
	}

	return ObjectHalfSize
}

// Name returns the word for a kind of object that a player is shown.
func (k ObjectKind) Name() string {
	switch k {
	case ObjectCharge:
		return "Charge"
	case ObjectCase:
		return "Case"
	case ObjectBadge:
		return "Badge"
	case ObjectKeycard:
		return "Keycard"
	case ObjectCrate:
		return "Crate"
	case ObjectSuit:
		return "Suit"
	case ObjectCanister:
		return "Canister"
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

	// Worn is true for a suit that its carrier has on, and Sealed for one whose helmet is shut,
	// which keeps its air in (suit.go). A worn suit is still in the inventory, and takes its
	// place.
	Worn   bool
	Sealed bool

	// OxygenSpentMs is, for a canister, how much of its air has been breathed, in milliseconds of
	// breathing: nothing for a canister that is full, and Tuning.Suit.OxygenMs for one that is
	// empty. It rises while a suit that it is fitted to has its helmet shut.
	OxygenSpentMs int64

	// Canister is the canister fitted to a suit, and Fitted is true while there is one: the air
	// that the wearer breathes with the helmet shut. A new suit is fitted with a full one, and
	// a canister that is fitted is in no inventory, and on no floor (PlacesOf).
	Canister entity.Entity
	Fitted   bool

	// Role is the role a badge names. It is the scientist's for any other object, which has
	// none.
	Role Role

	// IssuedTo is who a badge was issued to, as it is written on it ("I. Varga"), and is empty for
	// a badge that was issued to nobody named and for any other object. It stays on the badge
	// when someone else holds it, so a looted badge says whose it was.
	IssuedTo string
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
	ctx.PhysicsComponentManager.AddComponent(object, &physics.PhysicsComponent{Body: newObjectBody(kind, position)})
	fitCanister(ctx, object)

	return object
}

// newObjectBody returns the body of an object of a kind lying on the floor at a position. A
// small object is about a seventh of the mass of a scientist, so one who walks into it pushes
// it along. A crate is a few scientists, so a walker pushes it only slowly and a rover moves it.
func newObjectBody(kind ObjectKind, position math.Vector) *physics.Body {
	half, density := kind.HalfSize(), float32(0.3)
	if kind.Size() == SizeLarge {
		density = 1
	}

	body := physics.NewBody(constants.KindObject, []physics.Fixture{
		physics.NewBasicFixture(
			0, 0, half, half, // bounds
			density, 0.2, // material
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
	if !ok || kind.Size() != SizeSmall || ctx.InventoryFull(inventoryComponent) {
		return entity.Entity{}, false
	}

	object := ctx.EntityManager.Create()
	ctx.GroupManager.AddGroup(object, constants.KindObject)
	ctx.ObjectComponentManager.AddComponent(object, &ObjectComponent{Kind: kind, Carried: true})
	ctx.putInInventory(inventoryComponent, object)
	fitCanister(ctx, object)

	return object, true
}
