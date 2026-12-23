// Package scene runs the scenes of a world (world.Scene): it starts a scene whose trigger has come,
// casts it, and gives its steps to the world one after another as the orders the world already
// carries out. It keeps what it does on the world (World.Scenes), so that the client and the console
// read it, and runs headless, in the game, the simulator, and tests alike.
package scene

import (
	"slices"
	"strings"

	"github.com/efritz/lunar-fever/internal/common/math"
	"github.com/efritz/lunar-fever/internal/constants"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/entity"
	"github.com/efritz/lunar-fever/internal/engine/core/ecs/system"
	"github.com/efritz/lunar-fever/internal/game/maps"
	"github.com/efritz/lunar-fever/internal/game/world"
	"github.com/efritz/lunar-fever/internal/game/world/npc"
)

// sceneSystem starts, casts, and runs the scenes of a world. It runs after the interaction cooldown
// and before the controllers (systems.Add), so that what a scene leaves the player holds in the
// update it is set.
type sceneSystem struct {
	*world.World

	// begun is true once the first update has been, which is the trigger of a scene on a new game.
	begun bool

	// ended are the names of the scenes that ended in the update before, which start the scenes
	// that follow them in this one, and reacted the npcs that took a reaction since the update
	// before, which leave the scenes they are in.
	ended   []string
	reacted []entity.Entity
}

func NewSystem(ctx *world.World) system.System {
	return &sceneSystem{World: ctx}
}

// Init has the system hear the npcs that take a reaction, which ends a scene they are in.
func (s *sceneSystem) Init() {
	s.NpcReacted.Subscribe(func(e world.NpcReactedEvent) {
		if len(s.Scenes.Running) > 0 {
			s.reacted = append(s.reacted, e.Npc)
		}
	})
}

func (s *sceneSystem) Process(elapsedMs int64) {
	// A world that was given no scene does no work for them
	if len(s.Scenes.All) == 0 {
		return
	}

	s.showLines(elapsedMs)
	s.triggers()
	s.startPending()
	s.run(elapsedMs)

	s.reacted = s.reacted[:0]
}

// showLines counts the time of each line shown down, and takes away the ones whose time is up.
func (s *sceneSystem) showLines(elapsedMs int64) {
	lines := s.Scenes.Lines[:0]
	for _, line := range s.Scenes.Lines {
		if line.RemainingMs -= elapsedMs; line.RemainingMs > 0 {
			lines = append(lines, line)
		}
	}

	s.Scenes.Lines = lines
}

// triggers makes pending the scenes whose trigger has come since the update before: those of a new
// game in the first update, and those that follow a scene that has ended.
func (s *sceneSystem) triggers() {
	if !s.begun {
		s.begun = true

		for i, scene := range s.Scenes.All {
			if scene.Trigger.On == world.OnNewGame {
				s.trigger(i)
			}
		}
	}

	for _, name := range s.ended {
		for i, scene := range s.Scenes.All {
			if scene.Trigger.On == world.OnSceneEnded && scene.Trigger.Scene == name {
				s.trigger(i)
			}
		}
	}

	s.ended = s.ended[:0]
}

// trigger makes a scene pending, unless it is running or pending already, or has played and is
// Once, or ended less than its CooldownMs ago: the trigger is then let go.
func (s *sceneSystem) trigger(i int) {
	scene := &s.Scenes.All[i]

	if s.running(i) || slices.Contains(s.Scenes.Pending, i) {
		return
	}

	if scene.Once && s.Scenes.Played[i] > 0 {
		return
	}

	if endedAt := s.Scenes.EndedAt[i]; endedAt >= 0 && s.Clock()-endedAt < scene.CooldownMs {
		return
	}

	s.Scenes.Pending = append(s.Scenes.Pending, i)
}

// running returns true if a scene is playing.
func (s *sceneSystem) running(i int) bool {
	for _, running := range s.Scenes.Running {
		if running.Scene == i {
			return true
		}
	}

	return false
}

// startPending starts the pending scenes, in the order their triggers came. A cutscene waits while
// another runs or the world is not calm, and stays pending; a scene that cannot fill its cast does
// not start, and is no longer pending.
func (s *sceneSystem) startPending() {
	pending := s.Scenes.Pending[:0]

	for _, i := range s.Scenes.Pending {
		scene := &s.Scenes.All[i]

		if scene.Type == world.SceneCutscene && (s.cutsceneRunning() || !s.Calm()) {
			pending = append(pending, i)
			continue
		}

		cast, ok := s.cast(scene)
		if !ok {
			continue
		}

		s.Scenes.Running = append(s.Scenes.Running, world.RunningScene{Scene: i, Cast: cast})
		s.Scenes.Played[i]++
		s.SceneStarted.Publish(world.SceneStartedEvent{Scene: scene.Name})
	}

	s.Scenes.Pending = pending
}

// cutsceneRunning returns true if a cutscene is playing.
func (s *sceneSystem) cutsceneRunning() bool {
	for _, running := range s.Scenes.Running {
		if s.Scenes.All[running.Scene].Type == world.SceneCutscene {
			return true
		}
	}

	return false
}

// cast binds each member of a scene's cast to a body, in the order of the cast, and returns false
// if one cannot be found: it is not there, has fallen, or is in a scene already.
func (s *sceneSystem) cast(scene *world.Scene) ([]world.SceneCastMember, bool) {
	cast := make([]world.SceneCastMember, 0, len(scene.Cast))

	for _, member := range scene.Cast {
		body, ok := s.find(member, cast)
		if !ok || s.Fallen(body) || s.inScene(body) || inCast(cast, body) {
			return nil, false
		}

		cast = append(cast, world.SceneCastMember{Name: member.Name, Entity: body, Infected: s.Infected(body)})
	}

	return cast, true
}

// find returns the body a member of a cast is bound to, given the members cast before it.
func (s *sceneSystem) find(member world.SceneCast, cast []world.SceneCastMember) (entity.Entity, bool) {
	switch member.By {
	case world.CastPlayer:
		return s.Controlled()

	case world.CastTitle:
		return s.first(func(scientist entity.Entity) bool {
			identity, ok := s.IdentityComponentManager.GetComponent(scientist)
			return ok && identity.Title == member.Title
		})

	case world.CastIdentity:
		return s.first(func(scientist entity.Entity) bool {
			name, ok := world.FullName(s.World, scientist)
			return ok && name == member.Identity
		})

	case world.CastNearestOfRole:
		from := maps.TileCenter(member.Tile.Row, member.Tile.Col)
		if member.To != "" {
			to, ok := memberNamed(cast, member.To)
			if !ok {
				return entity.Entity{}, false
			}

			if from, ok = s.position(to); !ok {
				return entity.Entity{}, false
			}
		}

		return s.nearestOfRole(member.Role, from, cast)
	}

	return entity.Entity{}, false
}

// first returns the first scientist, in the order of the collection, that matches.
func (s *sceneSystem) first(matches func(entity.Entity) bool) (entity.Entity, bool) {
	for _, scientist := range s.ScientistCollection.Entities() {
		if matches(scientist) {
			return scientist, true
		}
	}

	return entity.Entity{}, false
}

// nearestOfRole returns the scientist of a role nearest to a point that is up, not infected, not the
// body the player holds, and in no scene, the first in the order of the collection of those as near.
func (s *sceneSystem) nearestOfRole(role world.Role, from math.Vector, cast []world.SceneCastMember) (entity.Entity, bool) {
	controlled, _ := s.Controlled()

	var nearest entity.Entity
	found, within := false, float32(0)

	for _, scientist := range s.ScientistCollection.Entities() {
		if scientist == controlled || s.Fallen(scientist) || s.Infected(scientist) || s.inScene(scientist) || inCast(cast, scientist) {
			continue
		}

		if has, ok := world.RoleOf(s.World, scientist); (ok && has != role) || (!ok && role != world.RoleScientist) {
			continue
		}

		position, ok := s.position(scientist)
		if !ok {
			continue
		}

		if distance := position.Sub(from).Len(); !found || distance < within {
			nearest, within, found = scientist, distance, true
		}
	}

	return nearest, found
}

// inScene returns true if a body is in the cast of a running scene.
func (s *sceneSystem) inScene(body entity.Entity) bool {
	for _, running := range s.Scenes.Running {
		if inCast(running.Cast, body) {
			return true
		}
	}

	return false
}

func inCast(cast []world.SceneCastMember, body entity.Entity) bool {
	for _, member := range cast {
		if member.Entity == body {
			return true
		}
	}

	return false
}

func memberNamed(cast []world.SceneCastMember, name string) (entity.Entity, bool) {
	for _, member := range cast {
		if member.Name == name {
			return member.Entity, true
		}
	}

	return entity.Entity{}, false
}

// position returns where a body is, and false for an entity with no body.
func (s *sceneSystem) position(body entity.Entity) (math.Vector, bool) {
	physicsComponent, ok := s.PhysicsComponentManager.GetComponent(body)
	if !ok {
		return math.Vector{}, false
	}

	return physicsComponent.Body.Position, true
}

// run takes each running scene through the update, in the order they started, and ends those that
// are over or broken.
func (s *sceneSystem) run(elapsedMs int64) {
	for i := 0; i < len(s.Scenes.Running); {
		over, broken := s.advance(&s.Scenes.Running[i], elapsedMs)
		if !over {
			i++
			continue
		}

		s.end(i, broken)
	}
}

// advance takes a running scene through an update: the step it is at counts the time, and, once it
// is done, the next is given, until one is not done or the steps are over. It returns true if the
// scene is over, and whether it was broken off where a member of its cast was lost.
func (s *sceneSystem) advance(running *world.RunningScene, elapsedMs int64) (bool, bool) {
	if s.lost(running) {
		return true, true
	}

	scene := &s.Scenes.All[running.Scene]
	if running.Begun {
		running.StepMs += elapsedMs
	}

	for running.Step < len(scene.Steps) {
		step := &scene.Steps[running.Step]

		if !running.Begun {
			running.Begun, running.StepMs = true, 0
			s.SceneStepped.Publish(world.SceneSteppedEvent{Scene: scene.Name, Step: running.Step})

			if step.Do == world.DoEnd {
				return true, false
			}

			s.give(scene, running, step)
		}

		done, broken := s.done(running, step)
		if broken {
			return true, true
		}

		if !done {
			s.aim(running, step)
			return false, false
		}

		running.Step++
		running.Begun = false
	}

	return true, false
}

// lost returns true if a member of a running scene's cast has fallen, been infected since it was
// cast, taken a reaction, or been sent to answer an alarm.
func (s *sceneSystem) lost(running *world.RunningScene) bool {
	for _, member := range running.Cast {
		if s.Fallen(member.Entity) || (!member.Infected && s.Infected(member.Entity)) || slices.Contains(s.reacted, member.Entity) {
			return true
		}

		if _, answering := s.AnswerComponentManager.GetComponent(member.Entity); answering {
			return true
		}
	}

	return false
}

// give gives the action of a step to the world.
func (s *sceneSystem) give(scene *world.Scene, running *world.RunningScene, step *world.SceneStep) {
	who, hasWho := memberNamed(running.Cast, step.Who)

	switch step.Do {
	case world.DoSay, world.DoPrompt:
		line := world.SceneLine{Scene: scene.Name, Prompt: step.Do == world.DoPrompt, Text: fill(s.World, step.Text, running.Cast), RemainingMs: step.Ms}
		if !line.Prompt {
			if !hasWho {
				return
			}

			line.Speaker = who
		}

		s.Scenes.Lines = append(s.Scenes.Lines, line)
		s.SceneLine.Publish(world.SceneLineEvent{Scene: line.Scene, Speaker: line.Speaker, Prompt: line.Prompt, Text: line.Text})

	case world.DoErrand:
		if point, ok := s.errandPoint(running, step, who); hasWho && ok {
			npc.SendOnErrand(s.World, who, point, step.Ms)
		}

	case world.DoWork:
		if hasWho {
			thing := world.Interactable{Kind: step.Thing, Tile: step.Tile, Position: maps.TileCenter(step.Tile.Row, step.Tile.Col)}
			npc.TellOnErrand(s.World, who, thing, step.Action, step.Ms)
		}

	case world.DoFace:
		if point, ok := s.pointOf(running, step); hasWho && ok {
			npc.FaceOnErrand(s.World, who, point, step.Ms)
		}

	case world.DoHold:
		if hasWho {
			world.InterruptRoutine(s.World, who, step.Ms)
		}

	case world.DoCamera:
		if scene.Type != world.SceneCutscene {
			return
		}

		camera := world.SceneCamera{Scene: scene.Name, Tile: step.Tile, EaseMs: step.Ms}
		if step.At != "" {
			at, ok := memberNamed(running.Cast, step.At)
			if !ok {
				return
			}

			camera.Target, camera.HasTarget = at, true
		}

		s.Scenes.Camera, s.Scenes.HoldsCamera = camera, true

	case world.DoWait, world.DoEnd:
	}
}

// done returns true if the step a scene is at is done, and, as the second result, true if it can
// never be because the errand it waits on was let go.
func (s *sceneSystem) done(running *world.RunningScene, step *world.SceneStep) (bool, bool) {
	if !step.Wait && step.Do != world.DoWait {
		return true, false
	}

	who, hasWho := memberNamed(running.Cast, step.Who)

	switch {
	case step.Do == world.DoErrand || step.Do == world.DoWork || (step.Do == world.DoWait && step.Who != ""):
		if !hasWho {
			return true, false
		}

		state := npc.ErrandOf(s.World, who)
		return !state.Active(), state == npc.ErrandDropped
	default:
		return running.StepMs >= step.Ms, false
	}
}

// aim turns an npc facing a member of the cast toward where that member now is.
func (s *sceneSystem) aim(running *world.RunningScene, step *world.SceneStep) {
	if step.Do != world.DoFace || step.At == "" {
		return
	}

	who, ok := memberNamed(running.Cast, step.Who)
	if !ok {
		return
	}

	if point, ok := s.pointOf(running, step); ok {
		npc.AimErrand(s.World, who, point)
	}
}

// pointOf returns the point a step is about: where the member At is, or the middle of Tile where At
// is empty.
func (s *sceneSystem) pointOf(running *world.RunningScene, step *world.SceneStep) (math.Vector, bool) {
	if step.At == "" {
		return maps.TileCenter(step.Tile.Row, step.Tile.Col), true
	}

	at, ok := memberNamed(running.Cast, step.At)
	if !ok {
		return math.Vector{}, false
	}

	return s.position(at)
}

// errandPoint returns where an errand goes: the middle of Tile, or, for an errand to the member At,
// the point of the floor a tile from it on the side of the walker.
func (s *sceneSystem) errandPoint(running *world.RunningScene, step *world.SceneStep, who entity.Entity) (math.Vector, bool) {
	if step.At == "" {
		return maps.TileCenter(step.Tile.Row, step.Tile.Col), true
	}

	at, ok := memberNamed(running.Cast, step.At)
	if !ok {
		return math.Vector{}, false
	}

	to, ok := s.position(at)
	if !ok {
		return math.Vector{}, false
	}

	side := math.Vector{X: 0, Y: 1}
	if from, ok := s.position(who); ok {
		if away := from.Sub(to); away.Len() > 0.0001 {
			side = away.Divs(away.Len())
		}
	}

	return s.Mesh().ClosestPoint(to.Add(side.Muls(constants.TileSize)))
}

// end ends a running scene: the camera it holds is let go, it is announced, and the scenes that
// follow it are triggered in the next update. What it told its cast is kept, and its lines are shown
// out their time.
func (s *sceneSystem) end(i int, broken bool) {
	running := s.Scenes.Running[i]
	name := s.Scenes.All[running.Scene].Name

	s.Scenes.Running = slices.Delete(s.Scenes.Running, i, i+1)
	s.Scenes.EndedAt[running.Scene] = s.Clock()

	if s.Scenes.HoldsCamera && s.Scenes.Camera.Scene == name {
		s.Scenes.Camera, s.Scenes.HoldsCamera = world.SceneCamera{}, false
	}

	s.ended = append(s.ended, name)
	s.SceneEnded.Publish(world.SceneEndedEvent{Scene: name, Broken: broken})
}

// unnamed is what a member of a cast with no identity is called in a scene's text.
const unnamed = "Scientist"

// fill puts the titled name of each member of a cast in the place of "{name}" in a scene's text. A
// member with no identity is called unnamed.
func fill(ctx *world.World, text string, cast []world.SceneCastMember) string {
	if !strings.Contains(text, "{") {
		return text
	}

	for _, member := range cast {
		name, ok := world.TitledName(ctx, member.Entity)
		if !ok {
			name = unnamed
		}

		text = strings.ReplaceAll(text, "{"+member.Name+"}", name)
	}

	return text
}
