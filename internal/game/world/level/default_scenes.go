package level

import (
	"github.com/efritz/lunar-fever/internal/game/maps"
	"github.com/efritz/lunar-fever/internal/game/world"
)

// The names of the scenes of the default level, which the scenes that follow them name.
const (
	SceneOpening        = "opening"
	SceneTutorialInfect = "tutorial infect"
	SceneTutorialSwitch = "tutorial switch"
	SceneWard           = "ward"
)

// defaultWardTile is a tile of the ward of the medbay, whose room the ward's scene is about.
var defaultWardTile = maps.Tile{Row: 31, Col: 21}

// defaultScenes returns the scenes of the default level, which a new game from the main menu
// plays (Level.PlayScenes):
//
//   - The opening, a cutscene of about eight seconds: the camera on Patient Zero in the hub, who
//     says where they are, then on the nearest scientist, who walks over, says a line to them, and
//     goes back to their routine as the camera comes back.
//   - The tutorial, directly after the opening ends or is skipped: a prompt to infect a scientist,
//     shown until the player's body begins to, and then one to move into another host, shown until
//     the player does. The doors are locked from the first prompt until the second is done, so
//     the player has few places to go, and are given back if the pause menu skips the tutorial.
//   - The ward, a beat the first time the player's body enters the ward of the medbay: the nearest
//     scientist turns to them and says a line.
func defaultScenes() []world.Scene {
	return []world.Scene{
		{
			Name:    SceneOpening,
			Type:    world.SceneCutscene,
			Trigger: world.SceneTrigger{On: world.OnNewGame},
			Once:    true,
			Cast: []world.SceneCast{
				{Name: "zero", By: world.CastTitle, Title: world.TitlePatientZero},
				{Name: "colleague", By: world.CastNearestOfRole, Role: world.RoleScientist, To: "zero"},
			},
			Steps: []world.SceneStep{
				{Do: world.DoCamera, At: "zero", Ms: 400},
				{Do: world.DoSay, Who: "zero", Text: "Operations hub. My head is splitting.", Ms: 2500, Wait: true},
				{Do: world.DoCamera, At: "colleague", Ms: 800},
				{Do: world.DoErrand, Who: "colleague", At: "zero", Wait: true},
				{Do: world.DoFace, Who: "colleague", At: "zero", Ms: 3000},
				{Do: world.DoSay, Who: "colleague", Text: "{zero.first}, you look awful. Get some rest.", Ms: 3000, Wait: true},
			},
		},
		{
			Name:      SceneTutorialInfect,
			Type:      world.ScenePrompt,
			Trigger:   world.SceneTrigger{On: world.OnSceneEnded, Scene: SceneOpening},
			Once:      true,
			Skippable: true,
			Steps: []world.SceneStep{
				{Do: world.DoLockDoors},
				{Do: world.DoPrompt, Text: "Hold E near a scientist and choose Infect."},
				{Do: world.DoWait, Until: world.UntilInfects},
			},
		},
		{
			Name:      SceneTutorialSwitch,
			Type:      world.ScenePrompt,
			Trigger:   world.SceneTrigger{On: world.OnSceneEnded, Scene: SceneTutorialInfect, UnlessSkipped: true},
			Once:      true,
			Skippable: true,
			Steps: []world.SceneStep{
				{Do: world.DoPrompt, Text: "Press Q to move into another host."},
				{Do: world.DoWait, Until: world.UntilPossesses},
				{Do: world.DoUnlockDoors},
			},
		},
		{
			Name:    SceneWard,
			Type:    world.SceneBeat,
			Trigger: world.SceneTrigger{On: world.OnRoomEntered, Tile: defaultWardTile},
			Once:    true,
			Cast: []world.SceneCast{
				{Name: "patient", By: world.CastTriggerBody},
				{Name: "nurse", By: world.CastNearestOfRole, Role: world.RoleScientist, Tile: defaultWardTile},
			},
			Steps: []world.SceneStep{
				{Do: world.DoFace, Who: "nurse", At: "patient", Ms: 3000},
				{Do: world.DoSay, Who: "nurse", Text: "Back again, {patient.first}? Sit down, I'll find you a bed.", Ms: 3000, Wait: true},
			},
		},
	}
}
