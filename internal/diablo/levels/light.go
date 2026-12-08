package levels

import (
	"github.com/bmcszk/devilutionGo/internal/light"
)

// This file ports the level-state half of the lighting subsystem: the dLight
// grid and the DoLighting write pass (Source/lighting.cpp:64-82, 117-180) that
// the static level light passes drive. The dynamic light list (AddLight,
// ProcessLightList, Source/lighting.cpp:254-430) and vision are separate ports.

// Light is one entry of the static light-source list a level pass hands to
// [DoLighting].
type Light struct {
	// Position is the world tile the light is centred on.
	Position Point
	// Radius indexes LightFalloffs (Source/lighting.cpp:170).
	Radius uint8
}

// Offset is DisplacementOf<int8_t> (engine/displacement.hpp:14-30): the
// sub-tile light offset DoLighting uses to pick a light cone.
type Offset struct{ DeltaX, DeltaY int8 }

// InitLight resets `dLight` to InitGlobals' default (levels/gendung.cpp:301-307):
// 0 in town, LightsMax everywhere else.
func (d *Dungeon) InitLight() {
	defaultLight := uint8(light.LightsMax)
	if d.LevelType == Town {
		defaultLight = 0
	}

	d.Light = [MAXDUNX][MAXDUNY]uint8{}
	for x := range d.Light {
		for y := range d.Light[x] {
			d.Light[x][y] = defaultLight
		}
	}
}

// ApplyLights stamps a finished level's static light sources into dLight. It is
// the single build-time entry point for the three dPiece-driven families:
// CreateL5Dungeon calls the crypt pass (levels/drlg_l1.cpp:1305-1312) and
// CreateL3Dungeon PlaceLights (levels/drlg_l3.cpp:2198-2199), which dispatches to
// the caves or nest pass (:2180-2188), all after Pass3.
//
// The light tables are built here rather than read from a global, so a test
// scripts the level type without touching package state.
func ApplyLights(d *Dungeon, pieces PieceGrid) {
	tables := light.MakeLightTables(LevelLightType(d.LevelType))
	for _, source := range levelLightSources(d, pieces) {
		DoLighting(d, tables, source.Position, source.Radius, Offset{})
	}
}

// DoLighting lights every tile within 15 world tiles of position down to
// LightFalloffs[radius][distance], and only ever brightens a tile: a lower
// dLight value means a brighter tile (Source/lighting.cpp:117-180).
//
// The cone math lives in internal/light (cone.go) so the session's per-tick
// light list stamps the same cone into its own grid; this entry point hands it
// the generator's Dungeon array and level type.
func DoLighting(d *Dungeon, tables light.LightTables, position Point, radius uint8, offset Offset) {
	light.DoLighting((*light.LightGridArray)(&d.Light), tables, LevelLightType(d.LevelType),
		light.Point{X: position.X, Y: position.Y}, radius, light.Offset{DeltaX: offset.DeltaX, DeltaY: offset.DeltaY})
}

// LevelLightType maps the generator's dungeon_type onto the light package's
// LevelType copy. Both enums carry dungeon_type's ordinals
// (levels/gendung_defs.hpp:15-26), so the mapping is value-preserving.
func LevelLightType(levelType LevelType) light.LevelType {
	switch levelType {
	case Town:
		return light.DTYPE_TOWN
	case Cathedral:
		return light.DTYPE_CATHEDRAL
	case Catacombs:
		return light.DTYPE_CATACOMBS
	case Caves:
		return light.DTYPE_CAVES
	case Hell:
		return light.DTYPE_HELL
	case Nest:
		return light.DTYPE_NEST
	case Crypt:
		return light.DTYPE_CRYPT
	default:
		return light.LevelType(levelType)
	}
}

// levelLightSources is the static light collection of one level type. Only the
// three dPiece-driven families this package owns are modelled; the town,
// catacombs and hell generators call DoLighting nowhere.
func levelLightSources(d *Dungeon, pieces PieceGrid) []Light {
	switch d.LevelType {
	case Crypt:
		return PlaceCryptLights(pieces)
	case Caves:
		return PlaceCaveLights(pieces)
	case Nest:
		return PlaceHiveLights(pieces)
	default:
		return nil
	}
}
