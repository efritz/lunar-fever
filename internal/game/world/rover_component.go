package world

import "github.com/efritz/lunar-fever/internal/engine/core/ecs/entity"

// RoverComponent is who is driving a rover, what they ask of it, and how far its front
// tires are turned. Whoever drives sets Throttle, Steer, and Brake, and the rover system
// turns them into where the rover goes.
type RoverComponent struct {
	// Driver is the scientist at the wheel while Driven is true. A rover that nobody
	// drives is braked where it is.
	Driver entity.Entity
	Driven bool

	// Throttle is from -1, which is full reverse, to 1, which is full ahead. Steer is from
	// -1, which turns the tires all the way left, to 1. Brake stops the rover whatever the
	// throttle says.
	Throttle float32
	Steer    float32
	Brake    bool

	// Steering is how far the front tires are turned, in radians. A positive angle is to
	// the right of the way the rover faces.
	Steering float32

	// Cargo is the crates the rover carries, in as many slots as Tuning.Rover.CargoSlots
	// (rover_cargo.go). A loaded crate is Carried and has no body, so it is where the rover is
	// with no work of the rover system.
	Cargo *SlotStore
}

type RoverComponentType struct{}

var roverComponentType = RoverComponentType{}

func (c *RoverComponent) ComponentType() RoverComponentType {
	return roverComponentType
}
