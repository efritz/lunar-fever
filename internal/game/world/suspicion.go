package world

import "github.com/efritz/lunar-fever/internal/engine/core/ecs/entity"

// thousandths is how many units of a level make a point.
const thousandths = 1000

// SuspicionComponent is what an npc suspects of whoever the player controls. It is held by the
// observer and not by the body: a switch changes who the body is, and the levels stay with those
// who hold them (the plan's first decision). It is given to each npc when it is made.
type SuspicionComponent struct {
	// Level is the suspicion in thousandths of a point, from 0 to SuspicionMax points.
	Level int64

	// Watching is true while the npc stands and faces the body it suspects, from the level
	// reaching Tuning.Suspicion.WatchAt until it falls to CalmAt. Subject is the body it
	// watches, and is no one while it is not.
	Watching bool
	Subject  entity.Entity

	// Wary is true from the level reaching Tuning.Suspicion.WaryAt until it has fallen to nothing,
	// so that an npc becomes wary, and reacts, once for each time it is roused from calm.
	Wary bool
}

type SuspicionComponentType struct{}

var suspicionComponentType = SuspicionComponentType{}

func (c *SuspicionComponent) ComponentType() SuspicionComponentType {
	return suspicionComponentType
}

// NewSuspicionComponent returns the component of an npc that suspects nothing.
func NewSuspicionComponent() *SuspicionComponent {
	return &SuspicionComponent{}
}

// Suspicion returns the suspicion of an npc in whole points, from 0 to SuspicionMax. It is 0
// for an entity that keeps none.
func Suspicion(ctx *World, e entity.Entity) int64 {
	component, ok := ctx.SuspicionComponentManager.GetComponent(e)
	if !ok {
		return 0
	}

	return component.Level / thousandths
}

// SetSuspicion sets the suspicion of an npc to a number of points, clamped to the range from 0
// to SuspicionMax. It returns false, and does nothing, for an entity that keeps none. Whether the
// npc watches follows from the level, in the next update of the suspicion system.
func SetSuspicion(ctx *World, e entity.Entity, points int64) bool {
	component, ok := ctx.SuspicionComponentManager.GetComponent(e)
	if !ok {
		return false
	}

	component.Level = min(max(points, 0), SuspicionMax) * thousandths

	return true
}

// Watching returns the body that an npc is watching, and false if it is not watching one.
func Watching(ctx *World, e entity.Entity) (entity.Entity, bool) {
	component, ok := ctx.SuspicionComponentManager.GetComponent(e)
	if !ok || !component.Watching {
		return entity.Entity{}, false
	}

	return component.Subject, true
}
