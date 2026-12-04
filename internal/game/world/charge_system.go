package world

import (
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/entity"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/system"
)

// chargeSystem runs down the fuse of every charge that is armed, announces each tick of it,
// and sets off each one whose fuse has run out.
type chargeSystem struct {
	*World

	// spent are the charges whose fuses ran out in this update. They are set off once
	// every fuse has been counted, as setting one off takes it out of the collection.
	spent []entity.Entity
}

func NewChargeSystem(ctx *World) system.System {
	return &chargeSystem{World: ctx}
}

func (s *chargeSystem) Process(elapsedMs int64) {
	s.spent = s.spent[:0]

	for _, object := range s.ObjectCollection.Entities() {
		objectComponent, ok := s.ObjectComponentManager.GetComponent(object)
		if !ok || !objectComponent.Armed {
			continue
		}

		ticksLeft := fuseTicksLeft(objectComponent.FuseMs)
		objectComponent.FuseMs -= elapsedMs

		switch {
		case objectComponent.FuseMs <= 0:
			s.spent = append(s.spent, object)
		case fuseTicksLeft(objectComponent.FuseMs) < ticksLeft:
			s.announceTick(object)
		}
	}

	for _, object := range s.spent {
		Detonate(s.World, object)
	}
}

func (s *chargeSystem) announceTick(object entity.Entity) {
	if physicsComponent, ok := s.PhysicsComponentManager.GetComponent(object); ok {
		s.ChargeFuseTicked.Publish(ChargeFuseTickedEvent{Position: physicsComponent.Body.Position})
	}
}
