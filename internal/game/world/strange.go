package world

import (
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/entity"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/system"
)

// StrangeComponent is how far a host has drifted from a person: the longer nobody attends to a host
// the player has left, the higher it is. It is kept by every host (Infect adds it), and is 0 for
// the host the player holds. Nothing acts on it yet.
type StrangeComponent struct {
	// Level is the strangeness in thousandths of a point, from 0 to StrangenessMax points.
	Level int64
}

type StrangeComponentType struct{}

var strangeComponentType = StrangeComponentType{}

func (c *StrangeComponent) ComponentType() StrangeComponentType {
	return strangeComponentType
}

// Strangeness returns the strangeness of a host in whole points, from 0 to StrangenessMax. It is 0
// for an entity that keeps none.
func Strangeness(ctx *World, e entity.Entity) int64 {
	component, ok := ctx.StrangeComponentManager.GetComponent(e)
	if !ok {
		return 0
	}

	return component.Level / thousandths
}

// IsStrange returns true for a host whose strangeness is at Tuning.Strangeness.StrangeAt or more.
func IsStrange(ctx *World, e entity.Entity) bool {
	component, ok := ctx.StrangeComponentManager.GetComponent(e)
	return ok && component.Level >= ctx.Tuning.Strangeness.StrangeAt*thousandths
}

// SetStrangeness sets the strangeness of a host to a number of points, clamped to the range from 0
// to StrangenessMax. It returns false, and does nothing, for an entity that keeps none. A host
// that is held is brought back to 0 by the next update of the strangeness system.
func SetStrangeness(ctx *World, e entity.Entity, points int64) bool {
	component, ok := ctx.StrangeComponentManager.GetComponent(e)
	if !ok {
		return false
	}

	component.Level = min(max(points, 0), StrangenessMax) * thousandths

	return true
}

// WorkAtHost has a host fall by Tuning.Strangeness.WorkedAt points at once: the player has chosen
// something from its radial menu. It does nothing for an entity that keeps no strangeness.
func WorkAtHost(ctx *World, host entity.Entity) {
	if component, ok := ctx.StrangeComponentManager.GetComponent(host); ok {
		component.Level = max(component.Level-ctx.Tuning.Strangeness.WorkedAt*thousandths, 0)
	}
}

// strangenessSystem raises and lowers the strangeness of each host. A host the player holds is 0.
// Every other that is up rises by Tuning.Strangeness.DriftPerSecond and falls by the largest
// attention it has: in view of the held body (InViewPerSecond), or near it (NearPerSecond). A
// fallen host keeps what it had. It keeps no state of its own, and its levels are integers, so
// the same updates give the same levels at any length of step.
type strangenessSystem struct {
	*World
}

func NewStrangenessSystem(ctx *World) system.System {
	return &strangenessSystem{World: ctx}
}

func (s *strangenessSystem) Process(elapsedMs int64) {
	held, hasHeld := s.Controlled()
	t := &s.Tuning.Strangeness

	for _, host := range s.ScientistCollection.Entities() {
		component, ok := s.StrangeComponentManager.GetComponent(host)
		if !ok {
			continue
		}

		if hasHeld && host == held {
			component.Level = 0
			continue
		}

		if s.Fallen(host) {
			continue
		}

		rate := t.DriftPerSecond
		if hasHeld {
			rate -= s.attention(held, host)
		}

		component.Level = min(max(component.Level+rate*elapsedMs, 0), StrangenessMax*thousandths)
	}
}

// attention returns the points a second that the held body takes off a host: the larger of what
// it gives by seeing the host, and by being near it. A fallen held body attends to no one.
func (s *strangenessSystem) attention(held, host entity.Entity) int64 {
	if s.Fallen(held) {
		return 0
	}

	t := &s.Tuning.Strangeness
	attention := int64(0)

	if s.Sees(held, host, s.Tuning.Suspicion.SightReach, s.Tuning.Suspicion.SightHalfAngle) {
		attention = t.InViewPerSecond
	}

	if heldBody, ok := s.PhysicsComponentManager.GetComponent(held); ok {
		if hostBody, ok := s.PhysicsComponentManager.GetComponent(host); ok {
			if hostBody.Body.Position.Sub(heldBody.Body.Position).Len() <= t.NearReach {
				attention = max(attention, t.NearPerSecond)
			}
		}
	}

	return attention
}
