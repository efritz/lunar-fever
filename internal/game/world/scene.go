package world

import (
	"slices"

	"github.com/efritz/lunar-fever/internal/engine/core/ecs/entity"
	"github.com/efritz/lunar-fever/internal/game/maps"
)

// Scene is a named script that plays out in the running world: when its trigger comes, it picks
// its cast and hands them its steps one after another, as orders the world already carries out,
// while the world goes on around them. It is plain data, written in Go as a level's routines are,
// and run by the scene system (world/scene). A world plays the scenes it was given (AddScene).
type Scene struct {
	// Name is what the scene is called, which another scene's trigger and the announcements name
	// it by. The names of a world's scenes are its own to keep apart.
	Name string

	// Type says what the player keeps while the scene runs.
	Type SceneType

	// Trigger is what starts the scene.
	Trigger SceneTrigger

	// Once is true for a scene that plays at most once in a world. One that is not plays again
	// whenever its trigger comes, once CooldownMs of the clock have passed since it last ended.
	Once       bool
	CooldownMs int64

	// Cast is the bodies the scene acts on, each bound to a name when the scene starts, in this
	// order, so that one may be found by its nearness to one before it.
	Cast []SceneCast

	// Steps are the actions of the scene, in order.
	Steps []SceneStep

	// Allow is what a prompt leaves the player while it runs, and nil for a prompt that narrows
	// nothing. A cutscene leaves none of the inputs and a beat all of them, whatever it says.
	Allow []SceneInput

	// Skippable is true for a prompt that the pause menu offers to skip (a cutscene always is):
	// it ends, skipped, with the doors it locked given back, and the scenes whose trigger is its
	// end and says UnlessSkipped do not start.
	Skippable bool
}

// SceneType is what the player keeps while a scene runs.
type SceneType int

const (
	// SceneCutscene takes the player's keys (but pause, the objective, and the console) and may
	// move the camera. It waits for the world to be calm (World.Calm) before it starts, and at
	// most one runs at a time.
	SceneCutscene SceneType = iota

	// SceneBeat leaves the player in control and does not move the camera.
	SceneBeat

	// ScenePrompt leaves the player in control, may narrow what they can do, and waits on what
	// they do.
	ScenePrompt
)

// SceneOn is what a scene's trigger waits for.
type SceneOn int

const (
	// OnNewGame is the first update of a world that was given the scene before it.
	OnNewGame SceneOn = iota

	// OnSceneEnded is the end of the scene that SceneTrigger.Scene names, skipped or not.
	OnSceneEnded

	// OnRoomEntered is SceneTrigger.Body entering the room that SceneTrigger.Tile is in: in one
	// update it is in that room and in the update before it was not. The room is the one the tile
	// is in at the update, so a breach that joins or splits the rooms is followed.
	OnRoomEntered
)

// SceneTrigger is what starts a scene.
type SceneTrigger struct {
	On SceneOn

	// Scene is the name of the scene whose end starts this one, for OnSceneEnded.
	Scene string

	// UnlessSkipped is true for a scene that follows another's end only if it was not skipped,
	// for OnSceneEnded.
	UnlessSkipped bool

	// Body is how the body that enters the room is found, for OnRoomEntered: the player's body by
	// default (CastPlayer), or the scientist of a title or an identity. Tile is the tile whose room
	// it enters.
	Body SceneCast
	Tile maps.Tile
}

// SceneTriggered is what a trigger brought with it: the body that tripped it and the tile it is
// about, which the cast may name (CastTriggerBody, CastTriggerTile).
type SceneTriggered struct {
	Body    entity.Entity
	HasBody bool
	Tile    maps.Tile
	HasTile bool
}

// PendingScene is a scene whose trigger has come and that has not started, with what the trigger
// brought.
type PendingScene struct {
	Scene     int
	Triggered SceneTriggered
}

// RoomWatch is a scene armed with OnRoomEntered: the body its trigger watched in the update before,
// and whether that body was in the room. A scene that is Once is no longer watched once it has
// started.
type RoomWatch struct {
	Scene   int
	Checked bool
	Body    entity.Entity
	Inside  bool
}

// CastBy is how a member of a scene's cast is found when the scene starts.
type CastBy int

const (
	// CastPlayer is the body the player holds.
	CastPlayer CastBy = iota

	// CastTitle is the scientist whose identity has SceneCast.Title (TitlePatientZero).
	CastTitle

	// CastIdentity is the scientist whose full name is SceneCast.Identity ("Ines Varga").
	CastIdentity

	// CastNearestOfRole is the scientist of SceneCast.Role nearest to the member SceneCast.To, or
	// to SceneCast.Tile where To is empty, that is up, not infected, and not the body the player
	// holds. A scientist with no badge is of RoleScientist.
	CastNearestOfRole

	// CastTriggerBody is the body that tripped the trigger (the body that entered the room).
	CastTriggerBody

	// CastTriggerTile is the tile the trigger is about (the tile whose room was entered). It is a
	// place, not a body: a step may name it as At, and CastNearestOfRole may measure from it, but
	// it is no step's Who.
	CastTriggerTile
)

// SceneCast is one member of a scene's cast: a name the steps call it by, and how it is found.
type SceneCast struct {
	Name string
	By   CastBy

	// Title, Identity, and Role are what CastTitle, CastIdentity, and CastNearestOfRole look for.
	Title    string
	Identity string
	Role     Role

	// To is the member, cast before this one, that CastNearestOfRole measures from, and Tile the
	// tile it measures from where To is empty.
	To   string
	Tile maps.Tile
}

// SceneDo is the action of a step.
type SceneDo int

const (
	// DoSay shows Text over Who for Ms of the clock (World.SceneLines), or, with no Ms, until the
	// scene ends.
	DoSay SceneDo = iota

	// DoErrand sends Who on an errand (npc.SendOnErrand) to Tile, or beside the member At, to stand
	// Ms once there. It waits until the errand is over.
	DoErrand

	// DoWork tells Who to do Action at the Thing on Tile, as an errand (npc.TellOnErrand), and to
	// stand Ms once the world has answered. It waits until the errand is over.
	DoWork

	// DoFace has Who stand and turn toward the member At, or Tile where At is empty, for Ms, as an
	// errand (npc.FaceOnErrand).
	DoFace

	// DoHold holds Who's routine off for Ms (InterruptRoutine).
	DoHold

	// DoCamera has a cutscene's camera go to the member At, or Tile where At is empty, eased over
	// Ms, and stay there until the next camera step or the end of the scene (World.SceneCamera).
	// A scene of another type does not move the camera, and the step does nothing.
	DoCamera

	// DoPrompt shows a prompt's Text for Ms (World.SceneLines, with no speaker), or, with no Ms,
	// until the scene ends.
	DoPrompt

	// DoWait waits Ms, or, with Who, until Who's errand is over, or, with Until, until the player
	// has done what it names since the step was given. It always waits.
	DoWait

	// DoLockDoors locks every door that is not locked (SetDoorLocked), and keeps which it locked,
	// so that DoUnlockDoors, or the skip of the scene, gives back those and no other.
	DoLockDoors

	// DoUnlockDoors unlocks the doors that DoLockDoors locked.
	DoUnlockDoors

	// DoEnd ends the scene.
	DoEnd
)

// SceneStep is one action of a scene and whether the scene waits for it to be done before the
// next. Which fields an action reads is said of each SceneDo.
type SceneStep struct {
	Do SceneDo

	// Who is the member the step acts on (or speaks), and At the member it is about.
	Who string
	At  string

	// Tile is the place of a step about a place, and Thing the kind of thing on it that DoWork
	// works at with Action.
	Tile   maps.Tile
	Thing  InteractableKind
	Action Action

	// Text is what is said, with "{name}" for the titled name of a member of the cast and
	// "{name.first}" for its first name.
	Text string

	// Until is what the player does that ends a DoWait.
	Until SceneUntil

	// Ms is how long the step lasts, on the world's clock.
	Ms int64

	// Wait is true for a step that the scene waits on before the next: a line until it has been
	// shown its Ms, an errand until it is over, and the rest for Ms. A step that does not wait is
	// given and the next follows in the same update.
	Wait bool
}

// SceneUntil is something the player does, which a DoWait may wait for.
type SceneUntil int

const (
	// UntilNothing is a wait that is for no deed of the player's.
	UntilNothing SceneUntil = iota

	// UntilInfects is the body the player holds beginning to infect a scientist (InfectionStarted).
	UntilInfects

	// UntilPossesses is the player moving into another body (EntityPossessed).
	UntilPossesses
)

// SceneCastMember is a member of the cast of a running scene: its name and the body it was bound
// to, and whether that body was infected when it was (an infection after it ends the scene). A
// member cast by CastTriggerTile is the place Tile (IsTile) and has no body.
type SceneCastMember struct {
	Name     string
	Entity   entity.Entity
	Infected bool
	Tile     maps.Tile
	IsTile   bool
}

// RunningScene is a scene that is playing: which of the world's scenes it is, the step it is at,
// whether that step has been given (Begun) and how long it has run since, and its cast.
type RunningScene struct {
	Scene  int
	Step   int
	Begun  bool
	StepMs int64
	Cast   []SceneCastMember
}

// SceneLine is a line that a scene shows: Text over Speaker, or, with no speaker (Prompt), a prompt
// in window space, for RemainingMs more of the clock, or, Held, until its scene ends.
type SceneLine struct {
	Scene       string
	Speaker     entity.Entity
	Prompt      bool
	Text        string
	RemainingMs int64
	Held        bool
}

// SceneCamera is where a cutscene holds the camera: on the body Target or, with no target
// (HasTarget false), the point of Tile, eased to over EaseMs. The world keeps it and does not act on
// it: the client's camera reads it.
type SceneCamera struct {
	Scene     string
	Target    entity.Entity
	HasTarget bool
	Tile      maps.Tile
	EaseMs    int64
}

// SceneState is the scenes of a world: those it was given, those that are running and waiting to
// start, the lines shown, and the camera a cutscene holds. The scene system keeps it; it is plain
// values, kept on the world (World.Scenes) for the client and the console to read.
type SceneState struct {
	// All are the scenes the world was given (AddScene), in that order, and Played how many times
	// each has started, by the same index. EndedAt is the clock when each last ended, or -1.
	All     []Scene
	Played  []int
	EndedAt []int64

	// Running are the scenes playing, in the order they started, and Pending the scenes whose
	// trigger has come and that have not started, which is a cutscene waiting for calm.
	Running []RunningScene
	Pending []PendingScene

	// Rooms are the scenes armed with OnRoomEntered, in the order they were given. The room check
	// of each update looks at these alone, so a world with none armed does no room work.
	Rooms []RoomWatch

	// Lines are the lines being shown, in the order they were said.
	Lines []SceneLine

	// Camera is where a cutscene holds the camera, while HoldsCamera is true.
	Camera      SceneCamera
	HoldsCamera bool

	// LockedDoors are the doors that a scene locked and has not given back, one edge for each
	// doorway, in the order they were locked.
	LockedDoors []maps.EdgeRef

	// SkipAsked is true from a skip asked for (SkipScene) until the scene system's next update,
	// which skips the running cutscene.
	SkipAsked bool
}

// AddScene gives the world a scene to play when its trigger comes. A scene on a new game is given
// before the first update.
func (w *World) AddScene(scene Scene) {
	w.Scenes.All = append(w.Scenes.All, scene)
	w.Scenes.Played = append(w.Scenes.Played, 0)
	w.Scenes.EndedAt = append(w.Scenes.EndedAt, -1)

	if scene.Trigger.On == OnRoomEntered {
		w.Scenes.Rooms = append(w.Scenes.Rooms, RoomWatch{Scene: len(w.Scenes.All) - 1})
	}
}

// SceneLines returns the lines the running scenes are showing, in the order they were said.
func (w *World) SceneLines() []SceneLine {
	return w.Scenes.Lines
}

// SceneCamera returns where a cutscene holds the camera, and false while none does.
func (w *World) SceneCamera() (SceneCamera, bool) {
	return w.Scenes.Camera, w.Scenes.HoldsCamera
}

// SceneInput is something the player does, which a running scene may not allow.
type SceneInput int

const (
	SceneInputWalk SceneInput = iota
	SceneInputRadialMenu
	SceneInputSwitchBody
	SceneInputInventory
	SceneInputLockerPanel
)

// SceneAllows returns true if the running scenes leave the player an input: a cutscene leaves none,
// a beat leaves every one, and a prompt those its scene allows (Scene.Allow), every one where it
// says none. Pause, the objective, the debug overlay, and the console are not inputs a scene takes.
func (w *World) SceneAllows(input SceneInput) bool {
	for _, running := range w.Scenes.Running {
		scene := &w.Scenes.All[running.Scene]

		switch scene.Type {
		case SceneCutscene:
			return false
		case ScenePrompt:
			if scene.Allow != nil && !slices.Contains(scene.Allow, input) {
				return false
			}
		case SceneBeat:
		}
	}

	return true
}

// SceneSkippable returns true while a cutscene or a skippable prompt runs, which the pause menu
// offers to skip.
func (w *World) SceneSkippable() bool {
	for _, running := range w.Scenes.Running {
		if w.Scenes.All[running.Scene].CanSkip() {
			return true
		}
	}

	return false
}

// CanSkip returns true for a cutscene and for a prompt marked Skippable.
func (s *Scene) CanSkip() bool {
	return s.Type == SceneCutscene || s.Type == ScenePrompt && s.Skippable
}

// SkipScene asks for the running cutscene to be skipped, which the scene system does in its next
// update: its lines, its camera, and its waits are dropped, and each member of its cast is given the
// last errand or work that was left for it. A skip asked for while no cutscene runs does nothing.
func (w *World) SkipScene() {
	w.Scenes.SkipAsked = true
}

// Calm returns true if the world is calm enough for a cutscene to start: no npc is watching the body
// the player holds, no alarm is raised, and no room is losing air (no burst of air is under way,
// through a hole or an open door). It is a function of the world alone.
func (w *World) Calm() bool {
	if len(w.Bursts) > 0 {
		return false
	}

	for _, alarm := range w.alarms {
		if alarm.Raised {
			return false
		}
	}

	body, ok := w.Controlled()
	if !ok {
		return true
	}

	for _, npc := range w.NpcCollection.Entities() {
		if subject, watching := Watching(w, npc); watching && subject == body {
			return false
		}
	}

	return true
}

type (
	// SceneStartedEvent says that a scene has started, with its cast bound.
	SceneStartedEvent struct{ Scene string }

	// SceneSteppedEvent says that a running scene has begun a step, by its index.
	SceneSteppedEvent struct {
		Scene string
		Step  int
	}

	// SceneEndedEvent says that a scene has ended: at its last step or DoEnd, skipped, or broken
	// off where a member of its cast fell, was infected, or was taken by a reaction or an answer.
	SceneEndedEvent struct {
		Scene   string
		Skipped bool
		Broken  bool
	}

	// SceneLineEvent says that a scene has shown a line (or a prompt, with no speaker).
	SceneLineEvent struct {
		Scene   string
		Speaker entity.Entity
		Prompt  bool
		Text    string
	}
)
