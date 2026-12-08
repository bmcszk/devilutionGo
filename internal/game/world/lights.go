package world

import "github.com/bmcszk/devilutionGo/internal/light"

// Lights is the session's light state: the dLight/dPreLight pair the reveal and
// the light list write, plus the level type whose light tables the cone pass
// reads.
//
// Upstream keeps both grids as globals next to the dungeon arrays
// (levels/dun_tile_data.cpp:54); here they live on the session state so two
// sessions never share a light image, and the cone math itself lives in
// internal/light (ADR-022: mechanism there, the session's arrays here).
type Lights struct {
	// Current is dLight: the shade drawn per world tile (0 bright .. 15 dark).
	Current light.LightGridArray
	// Pre is dPreLight: the shade a light's footprint returns to when the light
	// moves away (DoUnLight, lighting.cpp:104-115).
	Pre light.LightGridArray
	// levelType is the dungeon_type the cone pass's crypt/nest branch reads
	// (lighting.cpp:153-159).
	levelType light.LevelType
}

// Lights returns the session's light grids (read access for the pass and the
// exporter).
func (s *State) Lights() *Lights { return &s.lights }

// LevelType is the light package's copy of the loaded level's dungeon_type.
// A session with no level reports the town type, which takes the plain
// brighten-the-centre branch.
func (l *Lights) LevelType() light.LevelType { return l.levelType }

// InitLight is InitGlobals' dLight default (levels/gendung.cpp:301-307): 0 (full
// brightness) in town, LightsMax (fully dark) everywhere else. dPreLight takes
// the same image, so a light that never moved restores the same shade.
func (l *Lights) InitLight(levelType light.LevelType) { l.resetFor(levelType) }

// SavePreLighting is SavePreLighting (lighting.cpp:400-403): dPreLight takes
// dLight's image, the snapshot a moving light restores to.
func (l *Lights) SavePreLighting() { l.Pre = l.Current }

// Lighter is the light.LightGrid the runtime light pool drives: DoUnLight
// restores dPreLight over a footprint and DoLighting stamps a cone.
//
// It is the session's own adapter, so the pool (internal/light) never learns
// where the arrays live.
func (l *Lights) Lighter(solid func(light.Point) bool) light.LightGrid {
	return light.LightGrid{
		UnLight: func(position light.Point, radius uint8) {
			light.DoUnLight(&l.Pre, &l.Current, position, radius)
		},
		Lighting: func(position light.Point, radius uint8, offset light.Offset) {
			light.DoLighting(&l.Current, l.tables(), l.levelType, position, radius, offset)
		},
		IsSolid: solid,
	}
}

// tables is the level's light tables. They are derived from the level type, so
// they are rebuilt per call instead of held: MakeLightTables is a pure function
// of the type and the pool draws at most one cone per light per tick.
func (l *Lights) tables() light.LightTables { return light.MakeLightTables(l.levelType) }

// resetFor writes the default shade into both grids and records the level type
// the cone pass branches on.
func (l *Lights) resetFor(levelType light.LevelType) {
	l.levelType = levelType

	defaultLight := uint8(light.LightsMax)
	if levelType == light.DTYPE_TOWN {
		defaultLight = 0
	}

	for x := range light.GridWidth {
		for y := range light.GridHeight {
			l.Current[x][y] = defaultLight
			l.Pre[x][y] = defaultLight
		}
	}
}
