package physics

import (
	"github.com/efritz/lunar-fever/internal/common/datastructures"
	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/component"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/entity"
)

// BodyIndex finds the entities whose bodies are near a place without looking at every body.
// It holds every entity with a physics component, whether or not its collisions are
// disabled, by the bounds its body covers.
//
// The collision resolution system brings the index up to date at the start of each step and
// again once it has pushed bodies apart, so a system that runs after it finds bodies where
// they are. A body moved by anything else is found where it was until the next step, or
// until Refresh is called.
type BodyIndex struct {
	physicsComponentManager *component.TypedManager[*PhysicsComponent, PhysicsComponentType]
	collection              *entity.Collection
	grid                    *datastructures.SpatialGrid[entity.Entity]

	// indexed holds what is in the grid, in the order of the collection. It and previous
	// swap on each refresh so that telling which entities are gone allocates nothing.
	indexed  []indexedBody
	previous []indexedBody

	// dynamic holds the places in indexed of the bodies that have mass. Most bodies are
	// walls, which nothing moves: one is put in the grid when it joins the index and is not
	// looked at again, so a step looks only at these.
	dynamic []int

	// version is that of the collection when its entities were last listed, and listed is
	// false until they have been.
	version uint64
	listed  bool
}

// indexedBody is an entity in the index, with what its bounds in the grid were worked out
// from. Most bodies are walls, and a body that is where it was has the bounds it had.
type indexedBody struct {
	entity    entity.Entity
	component *PhysicsComponent

	body     *Body
	position math.Vector
	rotation math.Matrix32
}

// NewBodyIndex creates an index of the bodies of a collection, which is the one made by
// NewCollection. The area is where bodies are expected to be and cellSize about the size of
// one: a body outside the area is still found, only less quickly.
func NewBodyIndex(componentManager *component.Manager, collection *entity.Collection, area math.Rect, cellSize float32) *BodyIndex {
	return &BodyIndex{
		physicsComponentManager: component.NewTypedManager[*PhysicsComponent](componentManager),
		collection:              collection,
		grid:                    datastructures.NewSpatialGrid[entity.Entity](area, cellSize),
	}
}

// Refresh brings the index in line with the bodies as they are: it adds the entities that
// have gained a body, moves the ones whose bodies have moved, and drops the ones that are
// gone.
//
// A body without mass is where it is put when its entity joins the index, and a body that
// is given to it, or a move of it, is found when the members of the collection next change.
// A body that has mass is looked at on every refresh.
func (x *BodyIndex) Refresh() {
	// On most steps no entity has joined or left, and the bodies to look at are the ones
	// that were looked at last.
	if version := x.collection.Version(); !x.listed || version != x.version {
		x.version, x.listed = version, true
		x.list()

		for i := range x.indexed {
			x.place(&x.indexed[i])
		}
	}

	for _, i := range x.dynamic {
		x.place(&x.indexed[i])
	}
}

// list makes indexed the entities of the collection, each with what was indexed of it if it
// was, and takes out of the grid the ones that are gone. An entity keeps the one physics
// component for as long as it is in the collection, so the component is looked up here and
// not on every refresh.
func (x *BodyIndex) list() {
	x.indexed, x.previous = x.previous[:0], x.indexed

	// Both lists are ordered by id, so the entities that were indexed are passed in step
	// with the ones that are to be: one that is passed over is gone.
	i := 0
	for _, entity := range x.collection.Entities() {
		component, ok := x.physicsComponentManager.GetComponent(entity)
		if !ok {
			continue
		}

		for ; i < len(x.previous) && x.previous[i].entity.ID < entity.ID; i++ {
			x.grid.Remove(x.previous[i].entity)
		}

		indexed := indexedBody{entity: entity}
		if i < len(x.previous) && x.previous[i].entity == entity {
			indexed = x.previous[i]
			i++
		}

		indexed.component = component
		x.indexed = append(x.indexed, indexed)
	}

	for ; i < len(x.previous); i++ {
		x.grid.Remove(x.previous[i].entity)
	}

	x.dynamic = x.dynamic[:0]
	for i := range x.indexed {
		if !x.indexed[i].component.Body.Static() {
			x.dynamic = append(x.dynamic, i)
		}
	}
}

// place puts the bounds of an entity's body in the grid unless they are there. The bounds of
// a body follow from where it is and how it is turned.
func (x *BodyIndex) place(indexed *indexedBody) {
	body := indexed.component.Body
	if indexed.body == body && indexed.position == body.Position && indexed.rotation == body.Rotation {
		return
	}

	x.grid.Set(indexed.entity, body.CoverBound())
	indexed.body, indexed.position, indexed.rotation = body, body.Position, body.Rotation
}

// Bounds returns the bounds that the index holds an entity by, which are those of its body
// when the index last looked.
func (x *BodyIndex) Bounds(entity entity.Entity) (math.Rect, bool) {
	return x.grid.Bounds(entity)
}

// Query visits each entity whose body's bounds overlap or touch an area, once, with those
// bounds. It stops when visit returns false. The bounds are of the whole body as it is
// turned, so a body they give may not itself reach the area. The order is the same on every
// run but is not the order of the entities: a caller that needs one sorts what it is given.
// The index may not be refreshed or updated while it is queried.
func (x *BodyIndex) Query(area math.Rect, visit func(entity entity.Entity, bounds math.Rect) bool) {
	x.grid.Query(area, visit)
}

// QueryRadius visits each entity whose body's bounds come within a distance of a point, as
// Query does.
func (x *BodyIndex) QueryRadius(center math.Vector, radius float32, visit func(entity entity.Entity, bounds math.Rect) bool) {
	x.grid.QueryRadius(center, radius, visit)
}
