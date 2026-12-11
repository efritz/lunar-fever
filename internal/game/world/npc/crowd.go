package npc

import (
	"cmp"
	"slices"

	"github.com/efritz/lunar-fever/internal/common/datastructures"
	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/constants"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/entity"
	"github.com/efritz/lunar-fever/internal/engine/core/physics"
)

const (
	// crowdCell is the width of a cell of the grid the scientists are filed in. An npc asks
	// about places a body's width across and about the few hundred units it could close
	// with another body inside the avoidance horizon, and a cell of four tiles answers the
	// first from one or two cells and the second from a few.
	crowdCell = float32(4 * constants.TileSize)

	// crowdSlack is added to the distance asked about, so that a body whose distance
	// rounds to just inside it is never filed just outside the cells looked in.
	crowdSlack = float32(1)
)

// crowd is the scientists that an npc keeps clear of, gathered once at the start of an
// update, and finds the ones near a place without looking at them all. An npc asks about
// the bodies near itself, near where it is going, and near the spots it found blocked, and
// each of those is a few of the scientists however many there are.
//
// Nothing in an update of the npcs moves a body, adds or removes a scientist, or turns its
// collisions on or off, so where the bodies were filed holds for every npc of the update.
// Their velocities do change, as each npc is steered, and are read from the bodies when
// they are asked for.
type crowd struct {
	// bodies are the scientists that can be run into, in the order of their ids, and grid
	// finds the ones near a place by where each is among them.
	bodies []scientistBody
	grid   *datastructures.PointGrid

	// fastest is no less than the speed of any of the bodies. It bounds how far off a body
	// can be and still meet an npc inside the avoidance horizon.
	fastest float32

	// points, found, and near are scratch space: where the bodies are, for the grid; what
	// the grid found; and the neighbors made of those, which are good until the next are
	// asked for.
	points []math.Vector
	found  []int32
	near   []avoidanceNeighbor
}

// scientistBody is a scientist that can be run into, and its body.
type scientistBody struct {
	entity entity.Entity
	body   *physics.Body
}

func newCrowd() *crowd {
	return &crowd{grid: datastructures.NewPointGrid(crowdCell)}
}

// reset empties the crowd for the update that is starting. The bodies of the last update
// are let go of, and not only written over.
func (c *crowd) reset() {
	clear(c.bodies)
	c.bodies = c.bodies[:0]
}

// add puts a scientist in the crowd. They are added in the order of their ids.
func (c *crowd) add(scientist entity.Entity, body *physics.Body) {
	c.bodies = append(c.bodies, scientistBody{entity: scientist, body: body})
}

// sortByID puts the bodies that were added in the order of their ids, which bodies of two
// collections added one after the other are not.
func (c *crowd) sortByID() {
	slices.SortFunc(c.bodies, func(a, b scientistBody) int { return cmp.Compare(a.entity.ID, b.entity.ID) })
}

// file files the bodies that were added by where they are now.
func (c *crowd) file() {
	c.points = c.points[:0]
	c.fastest = 0

	for _, other := range c.bodies {
		c.points = append(c.points, other.body.Position)
		c.sped(other.body.LinearVelocity)
	}

	c.grid.Fill(c.points)
}

// sped tells the crowd of a velocity that one of its bodies has been given since it was
// filed, which may be faster than any it had.
func (c *crowd) sped(velocity math.Vector) {
	c.fastest = max(c.fastest, velocity.Len())
}

// around returns the scientists that may be within a distance of a place, apart from the
// given one: every one that is, and some that are not, since they are found by the cell
// they are in. Whoever asks measures the ones it is given. They are in the order of their
// ids and as each is now, with the velocity that an npc moved earlier in the update was
// steered to. What is returned is good until the crowd is asked again.
func (c *crowd) around(except entity.Entity, center math.Vector, distance float32) []avoidanceNeighbor {
	c.found = c.grid.Near(center, distance+crowdSlack, c.found[:0])
	c.near = c.near[:0]

	// What the grid finds is in the order of its cells. Where that is most of the crowd,
	// as it is for a crowd that is all in one place, the whole crowd in the order it
	// already has is as good an answer, and costs less than putting most of it in order.
	if 2*len(c.found) >= len(c.bodies) {
		for _, other := range c.bodies {
			c.near = c.appendNeighbor(c.near, other, except)
		}

		return c.near
	}

	slices.Sort(c.found)
	for _, i := range c.found {
		c.near = c.appendNeighbor(c.near, c.bodies[i], except)
	}

	return c.near
}

// appendNeighbor appends a scientist as it is now to the given neighbors, unless it is the
// one to leave out.
func (c *crowd) appendNeighbor(neighbors []avoidanceNeighbor, other scientistBody, except entity.Entity) []avoidanceNeighbor {
	if other.entity == except {
		return neighbors
	}

	return append(neighbors, avoidanceNeighbor{
		Entity:   other.entity,
		Position: other.body.Position,
		Velocity: other.body.LinearVelocity,
	})
}

// find returns the scientist with the given id as it is now, wherever it is. The flag is
// false if it is not one that can be run into.
func (c *crowd) find(id int64) (avoidanceNeighbor, bool) {
	i, ok := slices.BinarySearchFunc(c.bodies, id, func(other scientistBody, id int64) int {
		return cmp.Compare(other.entity.ID, id)
	})
	if !ok {
		return avoidanceNeighbor{}, false
	}

	other := c.bodies[i]
	return avoidanceNeighbor{Entity: other.entity, Position: other.body.Position, Velocity: other.body.LinearVelocity}, true
}
