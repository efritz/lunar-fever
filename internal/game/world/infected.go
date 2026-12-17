package world

import (
	"github.com/efritz/lunar-fever/internal/constants"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/entity"
)

// InfectedComponent says that a scientist is infected: a member of the hive mind. It holds
// nothing yet; being in the manager is the state. It is added by Infect, with the StrangeComponent, and never removed:
// nothing cures.
type InfectedComponent struct{}

type InfectedComponentType struct{}

var infectedComponentType = InfectedComponentType{}

func (c *InfectedComponent) ComponentType() InfectedComponentType {
	return infectedComponentType
}

// EntityInfectedEvent says that a scientist has been infected. It is announced once for each
// scientist, by Infect.
type EntityInfectedEvent struct{ Entity entity.Entity }

// CanInfect returns true if an entity can be infected: a scientist who has not fallen and is
// not infected already.
func CanInfect(ctx *World, e entity.Entity) bool {
	return ctx.GroupManager.HasGroup(e, constants.KindScientist) && !ctx.Fallen(e) && !ctx.Infected(e)
}

// Infect makes a scientist infected and announces it. It returns false, and does nothing, if
// the entity cannot be infected (CanInfect): it is not a scientist, it has fallen, or it is
// infected already.
func Infect(ctx *World, e entity.Entity) bool {
	if !CanInfect(ctx, e) {
		return false
	}

	ctx.InfectedComponentManager.AddComponent(e, &InfectedComponent{})
	ctx.StrangeComponentManager.AddComponent(e, &StrangeComponent{})
	ctx.EntityInfected.Publish(EntityInfectedEvent{e})

	return true
}

// Infected returns true if an entity is an infected scientist. An infected scientist that
// dies stays infected: a body that lies where it fell is still one.
func (w *World) Infected(e entity.Entity) bool {
	return w.InfectedComponentManager.HasComponent(e)
}
