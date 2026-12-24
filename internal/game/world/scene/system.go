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
	"github.com/efritz/lunar-fever/internal/game/maps/rooms"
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
	ended   []endedScene
	reacted []entity.Entity

	// heard is what the player has done since the update before that a DoWait may wait for.
	heard []world.SceneUntil
}

// endedScene is a scene that ended, and whether it was skipped.
type endedScene struct {
	name    string
	skipped bool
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
	s.InfectionStarted.Subscribe(func(e world.InfectionStartedEvent) {
		if player, ok := s.Controlled(); ok && player == e.Source {
			s.hear(world.UntilInfects)
		}
	})
	s.EntityPossessed.Subscribe(func(world.EntityPossessedEvent) {
		s.hear(world.UntilPossesses)
	})
}

// hear keeps what the player has done for the waits of the running scenes.
func (s *sceneSystem) hear(deed world.SceneUntil) {
	if len(s.Scenes.Running) > 0 {
		s.heard = append(s.heard, deed)
	}
}

func (s *sceneSystem) Process(elapsedMs int64) {
	// A world that was given no scene does no work for them
	if len(s.Scenes.All) == 0 {
		return
	}

	s.showLines(elapsedMs)
	s.skip()
	s.triggers()
	s.startPending()
	s.run(elapsedMs)

	s.reacted = s.reacted[:0]
	s.heard = s.heard[:0]
}

// showLines counts the time of each line shown down, and takes away the ones whose time is up. A
// line held until its scene ends is not counted.
func (s *sceneSystem) showLines(elapsedMs int64) {
	lines := s.Scenes.Lines[:0]
	for _, line := range s.Scenes.Lines {
		if line.Held {
			lines = append(lines, line)
			continue
		}

		if line.RemainingMs -= elapsedMs; line.RemainingMs > 0 {
			lines = append(lines, line)
		}
	}

	s.Scenes.Lines = lines
}

// skip skips the running cutscene or skippable prompt if a skip was asked for since the update before: each member of
// its cast is given the last errand or work of the steps that are left for it, so that the world
// goes on with what the scene meant to set going, and the scene ends, skipped, with its lines and
// its camera. The scenes that follow it start in the next update, as after any end.
func (s *sceneSystem) skip() {
	if !s.Scenes.SkipAsked {
		return
	}

	s.Scenes.SkipAsked = false

	for i := range s.Scenes.Running {
		running := &s.Scenes.Running[i]
		scene := &s.Scenes.All[running.Scene]
		if !scene.CanSkip() {
			continue
		}

		s.giveLast(scene, running)
		s.end(i, false, true)

		return
	}
}

// giveLast gives each member of a running scene's cast the last errand or work of the steps not yet
// given, if one is left for it.
func (s *sceneSystem) giveLast(scene *world.Scene, running *world.RunningScene) {
	first := running.Step
	if running.Begun {
		first++
	}

	for _, member := range running.Cast {
		if member.IsTile {
			continue
		}

		for k := len(scene.Steps) - 1; k >= first; k-- {
			step := &scene.Steps[k]
			if step.Who == member.Name && (step.Do == world.DoErrand || step.Do == world.DoWork) {
				s.give(scene, running, step)
				break
			}
		}
	}
}

// triggers makes pending the scenes whose trigger has come since the update before: those of a new
// game in the first update, those that follow a scene that has ended, and those whose body has
// entered their room.
func (s *sceneSystem) triggers() {
	if !s.begun {
		s.begun = true

		for i, scene := range s.Scenes.All {
			if scene.Trigger.On == world.OnNewGame {
				s.trigger(i, world.SceneTriggered{})
			}
		}
	}

	for _, ended := range s.ended {
		for i, scene := range s.Scenes.All {
			if scene.Trigger.On == world.OnSceneEnded && scene.Trigger.Scene == ended.name && (!ended.skipped || !scene.Trigger.UnlessSkipped) {
				s.trigger(i, world.SceneTriggered{})
			}
		}
	}

	s.ended = s.ended[:0]

	s.roomTriggers()
}

// roomTriggers looks at the body of each scene armed with OnRoomEntered, and triggers the scene if
// the body is in the room of its tile and was not in the update before. A body first looked at, or
// one that is not the body looked at before (the player switched bodies), has not entered: it was
// put there, not walked in.
func (s *sceneSystem) roomTriggers() {
	for k := range s.Scenes.Rooms {
		watch := &s.Scenes.Rooms[k]
		trigger := s.Scenes.All[watch.Scene].Trigger

		body, ok := s.find(trigger.Body, nil, world.SceneTriggered{})
		inside := ok && s.inRoom(body, trigger.Tile)

		if inside && watch.Checked && watch.Body == body && !watch.Inside {
			s.trigger(watch.Scene, world.SceneTriggered{Body: body, HasBody: true, Tile: trigger.Tile, HasTile: true})
		}

		watch.Checked, watch.Body, watch.Inside = ok, body, inside
	}
}

// inRoom returns true if a body is in the room of a tile, which is a room and not the outside.
func (s *sceneSystem) inRoom(body entity.Entity, tile maps.Tile) bool {
	position, ok := s.position(body)
	if !ok {
		return false
	}

	room := s.Rooms.At(tile.Row, tile.Col)
	return room != rooms.Outside && s.Rooms.AtPoint(position) == room
}

// trigger makes a scene pending, unless it is running or pending already, or has played and is
// Once, or ended less than its CooldownMs ago: the trigger is then let go.
func (s *sceneSystem) trigger(i int, triggered world.SceneTriggered) {
	scene := &s.Scenes.All[i]

	if s.running(i) || s.pending(i) {
		return
	}

	if scene.Once && s.Scenes.Played[i] > 0 {
		return
	}

	if endedAt := s.Scenes.EndedAt[i]; endedAt >= 0 && s.Clock()-endedAt < scene.CooldownMs {
		return
	}

	s.Scenes.Pending = append(s.Scenes.Pending, world.PendingScene{Scene: i, Triggered: triggered})
}

// pending returns true if a scene's trigger has come and it has not started.
func (s *sceneSystem) pending(i int) bool {
	for _, pending := range s.Scenes.Pending {
		if pending.Scene == i {
			return true
		}
	}

	return false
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

// startPending starts the pending scenes, in the order their triggers came. A scene entered by a
// body whose body has left the room again is dropped. A cutscene waits while another runs or the
// world is not calm, and stays pending; a scene that cannot fill its cast does not start, and is no
// longer pending.
func (s *sceneSystem) startPending() {
	pending := s.Scenes.Pending[:0]

	for _, entry := range s.Scenes.Pending {
		i := entry.Scene
		scene := &s.Scenes.All[i]

		if scene.Trigger.On == world.OnRoomEntered && !s.inRoom(entry.Triggered.Body, scene.Trigger.Tile) {
			continue
		}

		if scene.Type == world.SceneCutscene && (s.cutsceneRunning() || !s.Calm()) {
			pending = append(pending, entry)
			continue
		}

		cast, ok := s.cast(scene, entry.Triggered)
		if !ok {
			continue
		}

		s.Scenes.Running = append(s.Scenes.Running, world.RunningScene{Scene: i, Cast: cast})
		s.Scenes.Played[i]++
		s.SceneStarted.Publish(world.SceneStartedEvent{Scene: scene.Name})

		if scene.Once {
			s.disarm(i)
		}
	}

	s.Scenes.Pending = pending
}

// disarm stops watching the room of a scene that will not play again.
func (s *sceneSystem) disarm(i int) {
	s.Scenes.Rooms = slices.DeleteFunc(s.Scenes.Rooms, func(watch world.RoomWatch) bool {
		return watch.Scene == i
	})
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

// cast binds each member of a scene's cast to a body (or, for CastTriggerTile, to a place), in the
// order of the cast, and returns false if one cannot be found: it is not there, has fallen, or is in
// a scene already, or the trigger brought no such body or tile.
func (s *sceneSystem) cast(scene *world.Scene, triggered world.SceneTriggered) ([]world.SceneCastMember, bool) {
	cast := make([]world.SceneCastMember, 0, len(scene.Cast))

	for _, member := range scene.Cast {
		if member.By == world.CastTriggerTile {
			if !triggered.HasTile {
				return nil, false
			}

			cast = append(cast, world.SceneCastMember{Name: member.Name, Tile: triggered.Tile, IsTile: true})
			continue
		}

		body, ok := s.find(member, cast, triggered)
		if !ok || s.Fallen(body) || s.inScene(body) || inCast(cast, body) {
			return nil, false
		}

		cast = append(cast, world.SceneCastMember{Name: member.Name, Entity: body, Infected: s.Infected(body)})
	}

	return cast, true
}

// find returns the body a member of a cast is bound to, given the members cast before it and what
// the trigger brought.
func (s *sceneSystem) find(member world.SceneCast, cast []world.SceneCastMember, triggered world.SceneTriggered) (entity.Entity, bool) {
	switch member.By {
	case world.CastPlayer:
		return s.Controlled()

	case world.CastTriggerBody:
		return triggered.Body, triggered.HasBody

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
			var ok bool
			if from, ok = s.memberPoint(cast, member.To); !ok {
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
		if !member.IsTile && member.Entity == body {
			return true
		}
	}

	return false
}

// memberNamed returns the body of the member of a cast with a name, and false for a member that is a
// place.
func memberNamed(cast []world.SceneCastMember, name string) (entity.Entity, bool) {
	member, ok := memberOf(cast, name)
	return member.Entity, ok && !member.IsTile
}

// memberOf returns the member of a cast with a name.
func memberOf(cast []world.SceneCastMember, name string) (world.SceneCastMember, bool) {
	for _, member := range cast {
		if member.Name == name {
			return member, true
		}
	}

	return world.SceneCastMember{}, false
}

// memberPoint returns where the member of a cast with a name is: where its body is, or the middle of
// its tile for a member that is a place.
func (s *sceneSystem) memberPoint(cast []world.SceneCastMember, name string) (math.Vector, bool) {
	member, ok := memberOf(cast, name)
	if !ok {
		return math.Vector{}, false
	}

	if member.IsTile {
		return maps.TileCenter(member.Tile.Row, member.Tile.Col), true
	}

	return s.position(member.Entity)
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

		s.end(i, broken, false)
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

		// A step given in this update has heard nothing the player did since: what was heard
		// came before it
		given := !running.Begun
		if !running.Begun {
			running.Begun, running.StepMs = true, 0
			s.SceneStepped.Publish(world.SceneSteppedEvent{Scene: scene.Name, Step: running.Step})

			if step.Do == world.DoEnd {
				return true, false
			}

			s.give(scene, running, step)
		}

		done, broken := s.done(running, step, given)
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
		if member.IsTile {
			continue
		}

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
		line := world.SceneLine{Scene: scene.Name, Prompt: step.Do == world.DoPrompt, Text: fill(s.World, step.Text, running.Cast), RemainingMs: step.Ms, Held: step.Ms <= 0}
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
			member, ok := memberOf(running.Cast, step.At)
			if !ok {
				return
			}

			if member.IsTile {
				camera.Tile = member.Tile
			} else {
				camera.Target, camera.HasTarget = member.Entity, true
			}
		}

		s.Scenes.Camera, s.Scenes.HoldsCamera = camera, true

	case world.DoLockDoors:
		s.lockDoors()

	case world.DoUnlockDoors:
		s.unlockDoors()

	case world.DoWait, world.DoEnd:
	}
}

// done returns true if the step a scene is at is done, and, as the second result, true if it can
// never be because the errand it waits on was let go.
func (s *sceneSystem) done(running *world.RunningScene, step *world.SceneStep, given bool) (bool, bool) {
	if !step.Wait && step.Do != world.DoWait {
		return true, false
	}

	who, hasWho := memberNamed(running.Cast, step.Who)

	switch {
	case step.Do == world.DoWait && step.Until != world.UntilNothing:
		return !given && slices.Contains(s.heard, step.Until), false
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

	return s.memberPoint(running.Cast, step.At)
}

// errandPoint returns where an errand goes: the middle of Tile, or, for an errand to the member At,
// the point of the floor a tile from it on the side of the walker.
func (s *sceneSystem) errandPoint(running *world.RunningScene, step *world.SceneStep, who entity.Entity) (math.Vector, bool) {
	if step.At == "" {
		return maps.TileCenter(step.Tile.Row, step.Tile.Col), true
	}

	to, ok := s.memberPoint(running.Cast, step.At)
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
// out their time, but for those held until it ends; a scene that is skipped takes all of its lines
// with it.
func (s *sceneSystem) end(i int, broken, skipped bool) {
	running := s.Scenes.Running[i]
	scene := &s.Scenes.All[running.Scene]
	name := scene.Name

	s.Scenes.Running = slices.Delete(s.Scenes.Running, i, i+1)
	s.Scenes.EndedAt[running.Scene] = s.Clock()

	if s.Scenes.HoldsCamera && s.Scenes.Camera.Scene == name {
		s.Scenes.Camera, s.Scenes.HoldsCamera = world.SceneCamera{}, false
	}

	s.Scenes.Lines = slices.DeleteFunc(s.Scenes.Lines, func(line world.SceneLine) bool {
		return line.Scene == name && (line.Held || skipped)
	})

	// A scene that is skipped gives back the doors it locked: the player has chosen to go on
	if skipped && scene.CanSkip() {
		s.unlockDoors()
	}

	s.ended = append(s.ended, endedScene{name: name, skipped: skipped})
	s.SceneEnded.Publish(world.SceneEndedEvent{Scene: name, Skipped: skipped, Broken: broken})
}

// lockDoors locks each door that is not locked, and keeps the ones it locked.
func (s *sceneSystem) lockDoors() {
	for _, door := range s.DoorCollection.Entities() {
		component, ok := s.DoorComponentManager.GetComponent(door)
		if !ok || component.Locked {
			continue
		}

		if world.SetDoorLocked(s.World, component.Edge, true) {
			s.Scenes.LockedDoors = append(s.Scenes.LockedDoors, component.Edge)
		}
	}
}

// unlockDoors gives back the doors that lockDoors locked.
func (s *sceneSystem) unlockDoors() {
	for _, edge := range s.Scenes.LockedDoors {
		world.SetDoorLocked(s.World, edge, false)
	}

	s.Scenes.LockedDoors = s.Scenes.LockedDoors[:0]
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
		if member.IsTile {
			continue
		}

		name, ok := world.TitledName(ctx, member.Entity)
		if !ok {
			name = unnamed
		}

		text = strings.ReplaceAll(text, "{"+member.Name+"}", name)

		first := unnamed
		if identity, ok := ctx.IdentityComponentManager.GetComponent(member.Entity); ok {
			first = identity.First
		}
		text = strings.ReplaceAll(text, "{"+member.Name+".first}", first)
	}

	return text
}
