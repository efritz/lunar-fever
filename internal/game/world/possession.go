package world

import (
	"github.com/efritz/lunar-fever/internal/constants"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/entity"
)

// EntityPossessedEvent says that the player has moved from one body to another. It is
// announced once for each switch, by Possess, after the bodies have been exchanged.
type EntityPossessedEvent struct {
	// From is the body the player left, which is an npc now. To is the body the player is.
	From entity.Entity
	To   entity.Entity
}

// Controlled returns the body the player is: the scientist with the player tag. The flag is
// false in a world with no player, as the simulator's is.
func (w *World) Controlled() (entity.Entity, bool) {
	players := w.PlayerCollection.Entities()
	if len(players) == 0 {
		return entity.Entity{}, false
	}

	return players[0], true
}

// CanPossess returns true if the player, who is the body from, could move into the body to
// now: to is a scientist that is not the player's, is infected, and has not fallen, and the
// player is not at the wheel of the rover. How far apart the bodies are is not asked: whoever
// offers the switch asks that (the offer of an infected scientist in reach, in Choices).
// The body the player leaves may have fallen: a player who has died can move on.
func CanPossess(ctx *World, from, to entity.Entity) bool {
	if from == to || !ctx.TagManager.HasTag(from, constants.TagPlayer) {
		return false
	}

	if !ctx.GroupManager.HasGroup(to, constants.KindScientist) || ctx.Fallen(to) || !ctx.Infected(to) {
		return false
	}

	_, driving := Driving(ctx, from)
	return !driving
}

// NextHost returns the host after the body from in the order of the entity ids, wrapping from
// the last to the first, that the player could move into now (CanPossess): the next of the
// player's hosts, wherever it is. The flag is false if there is none, so that with one host
// the key does nothing.
func NextHost(ctx *World, from entity.Entity) (entity.Entity, bool) {
	var (
		after, first         entity.Entity
		foundAfter, foundAny bool
	)

	for _, scientist := range ctx.ScientistCollection.Entities() {
		if !CanPossess(ctx, from, scientist) {
			continue
		}

		if !foundAny || scientist.ID < first.ID {
			first, foundAny = scientist, true
		}
		if scientist.ID > from.ID && (!foundAfter || scientist.ID < after.ID) {
			after, foundAfter = scientist, true
		}
	}

	if foundAfter {
		return after, true
	}

	return first, foundAny
}

// Possess moves the player from the body from into the infected scientist to, and returns
// true. The player is the one body with the player tag, so the tag moves. Every scientist has
// its own interaction component, which stays with it; the body entered has its cooldown
// cleared, so that there is none to wait out. The
// body that is left joins the npcs, and the body that is entered leaves them: the movement
// system takes the left body over, and it stands where it was left. Everything else stays with the body it
// belongs to: its health, its inventory, its infection.
//
// It returns false, and does nothing, if the player could not move (CanPossess).
func Possess(ctx *World, from, to entity.Entity) bool {
	if !CanPossess(ctx, from, to) {
		return false
	}

	interactionComponent, ok := ctx.InteractionComponentManager.GetComponent(to)
	if !ok {
		interactionComponent = &InteractionComponent{}
		ctx.InteractionComponentManager.AddComponent(to, interactionComponent)
	}
	interactionComponent.Interacting = false
	interactionComponent.CooldownTimer = 0

	ctx.TagManager.RemoveTag(from)
	ctx.TagManager.SetTag(to, constants.TagPlayer)
	ctx.GroupManager.RemoveGroup(to, constants.GroupNpc)
	ctx.GroupManager.AddGroup(from, constants.GroupNpc)

	ctx.EntityPossessed.Publish(EntityPossessedEvent{From: from, To: to})

	return true
}
