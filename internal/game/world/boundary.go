package world

import (
	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/constants"
	"github.com/efritz/lunar-fever/internal/engine/core/physics"
)

// BoundaryTuning is where the world ends, as a group of the world's Tuning. Past the floor of
// the map is the regolith, which has no edge of its own: a body that is outside every room has
// nothing to stop it, and the ground is drawn to wherever the camera looks. So the world has a
// boundary of its own, which no body goes through.
type BoundaryTuning struct {
	// MarginUnits is how far past each edge of the tile map the boundary stands, in units.
	// Zero is the edge of the map itself. It is read when the bodies of the map are made
	// (CreateMapBodies), so a change is seen by the next world and not by the one that runs.
	MarginUnits float32
}

// DefaultBoundaryTuning returns where the boundary was put by hand: on the edge of the map,
// which leaves a rover the regolith that the map holds and no more.
func DefaultBoundaryTuning() BoundaryTuning {
	return BoundaryTuning{MarginUnits: 0}
}

// boundaryHalfThickness is half the thickness of each of the four bodies of the boundary. A
// rover covers at most about 16 units in a step, so one tile of thickness cannot be crossed
// between two steps.
const boundaryHalfThickness = constants.TileSize / 2

// createBoundary creates the four bodies that stand round the map, outside its edges and the
// margin the tuning gives, and so keep every body in it. The tile map has no floor or wall
// there, and the bodies are not drawn.
func createBoundary(ctx *World) {
	margin := ctx.Tuning.Boundary.MarginUnits
	if margin < 0 {
		margin = 0
	}

	width := float32(ctx.TileMap.Width() * constants.TileSize)
	height := float32(ctx.TileMap.Height() * constants.TileSize)

	// Each reaches past the corners, so that no gap is left there
	halfWidth := width/2 + margin + 2*boundaryHalfThickness
	halfHeight := height/2 + margin + 2*boundaryHalfThickness

	// North, south, west, and east
	createBoundaryBody(ctx, math.Vector{X: width / 2, Y: -margin - boundaryHalfThickness}, halfWidth, boundaryHalfThickness)
	createBoundaryBody(ctx, math.Vector{X: width / 2, Y: height + margin + boundaryHalfThickness}, halfWidth, boundaryHalfThickness)
	createBoundaryBody(ctx, math.Vector{X: -margin - boundaryHalfThickness, Y: height / 2}, boundaryHalfThickness, halfHeight)
	createBoundaryBody(ctx, math.Vector{X: width + margin + boundaryHalfThickness, Y: height / 2}, boundaryHalfThickness, halfHeight)
}

func createBoundaryBody(ctx *World, middle math.Vector, halfWidth, halfHeight float32) {
	e := ctx.EntityManager.Create()
	ctx.GroupManager.AddGroup(e, constants.KindBoundary)

	body := physics.NewBody(constants.KindBoundary, []physics.Fixture{
		physics.NewBasicFixture(
			0, 0, halfWidth, halfHeight, // bounds
			0.0, 0.5, // material
			0, 0, // friction
		),
	})
	body.Position = middle
	ctx.PhysicsComponentManager.AddComponent(e, &physics.PhysicsComponent{Body: body})
}
