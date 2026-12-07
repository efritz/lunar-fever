package world

import (
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/system"
)

// roverSystem drives each rover as its driver asks, and carries the driver with it. A rover
// that nobody drives is braked, and a driver who has died is no longer one: the body falls
// out where the rover is.
type roverSystem struct {
	*World
}

func NewRoverSystem(ctx *World) system.System {
	return &roverSystem{World: ctx}
}

func (s *roverSystem) Process(elapsedMs int64) {
	for _, rover := range s.RoverCollection.Entities() {
		roverComponent, ok := s.RoverComponentManager.GetComponent(rover)
		if !ok {
			continue
		}

		physicsComponent, ok := s.PhysicsComponentManager.GetComponent(rover)
		if !ok {
			continue
		}

		driverPhysicsComponent, ok := s.PhysicsComponentManager.GetComponent(roverComponent.Driver)
		if roverComponent.Driven && (!ok || s.Fallen(roverComponent.Driver)) {
			roverComponent.Driven = false
			if ok {
				driverPhysicsComponent.CollisionsDisabled = false
			}
		}

		if !roverComponent.Driven {
			roverComponent.Throttle, roverComponent.Steer, roverComponent.Brake = 0, 0, true
		}

		driveRover(physicsComponent.Body, roverComponent, &s.Tuning.Rover, elapsedMs)

		if roverComponent.Driven {
			carry(driverPhysicsComponent.Body, physicsComponent.Body)
		}
	}
}
