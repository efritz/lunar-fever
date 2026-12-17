package world

import (
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/entity"
	"github.com/efritz/lunar-fever/internal/game/world/crew"
)

// TitlePatientZero is the title of the first body of the player: the one they begin in, infected.
// It stays with that body whoever holds it, alive or dead.
const TitlePatientZero = "Patient Zero"

// IdentityComponent is who a scientist is: a first name and a surname, the color of the hair, and
// a title where it has one. It is drawn with the crew of the level (crew.Draw), and nothing the
// update reads depends on it. A body with none is a scientist who is not named, and is called by
// what it is (NameOf).
type IdentityComponent struct {
	crew.Identity

	// Title is a word that goes before the name, for the one body that has it (TitlePatientZero),
	// and is empty on every other.
	Title string
}

type IdentityComponentType struct{}

var identityComponentType = IdentityComponentType{}

func (c *IdentityComponent) ComponentType() IdentityComponentType {
	return identityComponentType
}

// GiveIdentity gives a scientist an identity, in place of the one it has, if any, with the
// title that it is to have.
func GiveIdentity(ctx *World, e entity.Entity, identity crew.Identity, title string) {
	if component, ok := ctx.IdentityComponentManager.GetComponent(e); ok {
		component.Identity, component.Title = identity, title
		return
	}

	ctx.IdentityComponentManager.AddComponent(e, &IdentityComponent{Identity: identity, Title: title})
}

// FullName returns the first name and the surname of a scientist, "Ines Varga", and false for a
// body that has no identity.
func FullName(ctx *World, e entity.Entity) (string, bool) {
	component, ok := ctx.IdentityComponentManager.GetComponent(e)
	if !ok {
		return "", false
	}

	return component.FullName(), true
}

// TitledName returns the name of a scientist with its title before it where it has one, "Patient
// Zero Ines Varga", and false for a body that has no identity.
func TitledName(ctx *World, e entity.Entity) (string, bool) {
	component, ok := ctx.IdentityComponentManager.GetComponent(e)
	if !ok {
		return "", false
	}

	if component.Title == "" {
		return component.FullName(), true
	}

	return component.Title + " " + component.FullName(), true
}
