package maprender

import (
	"github.com/efritz/lunar-fever/internal/engine/window/rendering"
	"github.com/efritz/lunar-fever/internal/game/maps"
)

// itemColors is the color of each kind of item, in the editor and in the game, so that a kind
// has the one color wherever it is drawn. A new kind of item is one row.
var itemColors = [maps.ItemKinds]rendering.Color{
	maps.ItemCharge:   {0.95, 0.55, 0.1, 1},
	maps.ItemPlayer:   {0.25, 0.8, 0.35, 1},
	maps.ItemRover:    {0.45, 0.45, 0.5, 1},
	maps.ItemNpc:      {0.3, 0.55, 0.95, 1},
	maps.ItemAirLock:  {0.2, 0.85, 0.85, 1},
	maps.ItemVent:     {0.6, 0.6, 0.7, 1},
	maps.ItemPatient:  {0.6, 0.9, 0.2, 1},
	maps.ItemSwitch:   {0.95, 0.8, 0.2, 1},
	maps.ItemSurface:  {0.55, 0.4, 0.3, 1},
	maps.ItemCase:     {0.85, 0.85, 0.9, 1},
	maps.ItemBadge:    {0.3, 0.4, 0.9, 1},
	maps.ItemKeycard:  {0.9, 0.2, 0.55, 1},
	maps.ItemLocker:   {0.55, 0.65, 0.75, 1},
	maps.ItemTerminal: {0.3, 0.85, 0.55, 1},
	maps.ItemAlarm:    {0.95, 0.55, 0.2, 1},

	maps.ItemRoverDoor: {0.4, 0.7, 0.95, 1},
	maps.ItemCrate:     {0.6, 0.42, 0.22, 1},
	maps.ItemSuit:      {0.95, 0.62, 0.1, 1},
	maps.ItemCanister:  {0.44, 0.76, 0.91, 1},
	maps.ItemRack:      {0.8, 0.5, 0.2, 1},
	maps.ItemRobot:     {0.75, 0.78, 0.82, 1},
}

// itemFallbackColor is the color of a kind that has no row, which is not one of the kinds.
var itemFallbackColor = rendering.Color{0.7, 0.7, 0.7, 1}

// ItemColor returns the color an item of a kind is drawn in: on the map of the editor, on the
// button of its tool, and, for a charge, on the floor of the game.
func ItemColor(kind maps.ItemKind) rendering.Color {
	if kind < 0 || kind >= maps.ItemKinds {
		return itemFallbackColor
	}

	return itemColors[kind]
}
