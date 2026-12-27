package world

// AutomapWidth and AutomapHeight are DMAXX/DMAXY (levels/gendung_defs.hpp:6-9):
// the automap's own map grid, which a world tile maps into two-to-one
// (automap.cpp:1885).
const (
	AutomapWidth  = 40
	AutomapHeight = 40
)

// Tile is a dungeon tile coordinate (dun_tile_data.hpp positions).
type Tile struct{ X, Y int }

// State is the slice the movement handlers own: the grid plus the one tile the
// player stands on. The write paths are StepTo, LoadLevel, CreateFromPack and
// TakeFloorItem — one per verb handler that owns a field.
type State struct {
	grid       *Grid
	hero       Tile
	heroFuture Tile
	walkGen    uint64
	level      int
	// levelKind is the dungeon_type the loaded level reports (State.Level).
	levelKind LevelKind
	// loaded records that a dungeon level has been loaded, so the gate can
	// tell the first descend from a reload of the same level.
	loaded bool
	// pack is the hero the session raised, zero until CreateFromPack runs.
	pack       StartingPack
	packRaised bool
	// monsters is the liveness view the diablo layer injects: the grid stores
	// monster ids, the registry knows which are alive (ADR-008).
	monsters MonsterView
	// hydrated records that a decoded save replaced the session: the state the
	// hydrate verb sets and the gate's second-hydrate rule reads.
	hydrated bool
	// levelSeed is LevelSeeds[currlevel] as a hydrate wrote it
	// (loadsave.cpp:2824-2826); zero for a generated session.
	levelSeed uint32
	// killCounts is MonsterKillCounts as a hydrate wrote it
	// (loadsave.cpp:2811-2816).
	killCounts []int32
	// lights is the dLight/dPreLight pair the reveal and the light pool write.
	lights Lights
	// automap is AutomapView[DMAXX][DMAXY], indexed [x][y] like upstream
	// (automap.cpp:1550). It lives here because a save carries it and a hydrate
	// must restore it into the state the export reads.
	automap [AutomapWidth][AutomapHeight]uint8
}

// NewState builds the slice on a fresh grid with the player at origin.
func NewState() *State {
	return &State{grid: NewGrid()}
}

// SetMonsterView wires the liveness view the target predicate and the placement
// rules read. A session with no view reports every occupied tile as blocked,
// which is the honest answer for a registry it cannot see.
func (s *State) SetMonsterView(view MonsterView) { s.monsters = view }

// Grid returns the grid the slice owns (read access for the tile predicates
// and for the SOL data loader).
func (s *State) Grid() *Grid { return s.grid }

// Hero returns the tile the player stands on.
func (s *State) Hero() Tile { return s.hero }

// WalkabilityGeneration counts occupancy changes, the MarkWalkabilityChanged
// epoch RepeatPlayerAction's redundant-request cache compares (track.cpp:32-67).
func (s *State) WalkabilityGeneration() uint64 { return s.walkGen }

// HeroFuture returns the tile the player's own walk will stand on: position.future
// while a step is in flight, the current tile otherwise.
func (s *State) HeroFuture() Tile { return s.heroFuture }

// SetHeroFuture writes the player's future tile (position.future).
func (s *State) SetHeroFuture(tile Tile) { s.heroFuture = tile }

// AutomapView returns the explored byte at one automap coordinate
// (AutomapView, automap.cpp:1550). Out-of-range coordinates read unexplored.
func (s *State) AutomapView(x, y int) uint8 {
	if x < 0 || x >= AutomapWidth || y < 0 || y >= AutomapHeight {
		return 0
	}

	return s.automap[x][y]
}

// SetAutomapView keeps the highest explorer that reached one automap cell —
// SetAutomapView's write (automap.cpp:1883-1891).
func (s *State) SetAutomapView(x, y int, explorer uint8) {
	if x < 0 || x >= AutomapWidth || y < 0 || y >= AutomapHeight {
		return
	}

	if s.automap[x][y] < explorer {
		s.automap[x][y] = explorer
	}
}

// AutomapViewGrid returns the explored map in the save's row-outer order,
// [y*AutomapWidth+x] (loadsave.cpp:2914-2918).
func (s *State) AutomapViewGrid() []uint8 {
	image := make([]uint8, AutomapWidth*AutomapHeight)

	for y := range AutomapHeight {
		for x := range AutomapWidth {
			image[y*AutomapWidth+x] = s.automap[x][y]
		}
	}

	return image
}

// Level implements kernel.LevelView: the level number and dungeon_type the
// session loaded, and ok=false in town and before the first descend.
func (s *State) Level() (level, levelType int, ok bool) {
	return s.level, int(s.levelKind), s.loaded
}

// CreateFromPack raises the hero the pack describes onto tile — the state half
// of CreatePlayer (player.cpp:2283-2330): the class, its starting stats and its
// starting vitals. The tile must be somewhere the player may stand, so a hero is
// never raised into a wall; ok=false changes nothing.
func (s *State) CreateFromPack(pack StartingPack, tile Tile) bool {
	if !s.PosOkPlayer(tile) {
		return false
	}

	s.setHero(tile)
	s.pack = pack
	s.packRaised = true

	return true
}

// RaisedPack reports the hero the session raised: the pack and its tile, and
// ok=false while no CreatePack has raised one.
func (s *State) RaisedPack() (StartingPack, Tile, bool) {
	return s.pack, s.hero, s.packRaised
}

// HeroRaised reports whether a hero has been raised, the state a save needs to
// have anything to freeze.
func (s *State) HeroRaised() bool { return s.packRaised }

// SpawnAllowed reports whether a hero may be raised on tile: the tile rules the
// player's own position already answers, so a create cannot land in a wall.
func (s *State) SpawnAllowed(tile Tile) bool { return s.PosOkPlayer(tile) }

// StepTo walks the player ONE tile — the stick path's step (WalkInDir,
// plrctrls.cpp:1725-1747): the destination must be one tile away inside the
// dungeon, and the grid must let the player step there (CanStep reads the
// diagonal corners, tile_properties.cpp:66-86). A refused step moves nobody, so
// the handler emits no event (law 2).
//
// A CLICK is not a step: the destination machine (player.WalkTo) builds the
// whole path and DoWalk writes the tile at the walk animation's last frame, so
// no walk click reaches this function in the device lane (review F1/N7).
func (s *State) StepTo(tile Tile) bool {
	if s.Range(tile) != StepReach || !InDungeonBounds(tile.X, tile.Y) {
		return false
	}

	if !s.grid.CanStep(s.hero.X, s.hero.Y, tile.X, tile.Y) || !s.grid.IsTileWalkable(tile.X, tile.Y) {
		return false
	}

	s.setHero(tile)
	s.grid.Flags[tile.Y][tile.X] |= FlagExplored

	return true
}

// Sub returns the component-wise difference a - b.
func (a Tile) Sub(b Tile) Tile { return Tile{X: a.X - b.X, Y: a.Y - b.Y} }

// Range reports the Chebyshev distance from the player to tile: the number of
// diagonal steps between them, which is how the click gate measures reach.
func (s *State) Range(tile Tile) int {
	dx, dy := absInt(tile.X-s.hero.X), absInt(tile.Y-s.hero.Y)

	return max(dx, dy)
}

// TargetAt reports whether the tile holds a live target: the grid's dMonster
// names the monster and the injected view says whether it still has life, so an
// empty tile is (false, false) and a corpse is (false, true) — the pair the
// click gate's dead-target rule reads.
func (s *State) TargetAt(tile Tile) (alive, ok bool) {
	id, occupied := s.grid.MonsterIDAt(tile)
	if !occupied {
		return false, false
	}

	if s.monsters == nil {
		return false, true
	}

	alive, _ = s.monsters.MonsterAt(id)

	return alive, true
}

// sessionRecord freezes the session into the value a save slot carries: the
// hero's tile, the loaded level's identity and the pack the hero was raised
// from. A session that raised no hero has nothing worth freezing, so it reports
// false and the save stays silent (ADR-018 law 2).
func (s *State) sessionRecord() (SessionRecord, bool) {
	if !s.packRaised {
		return SessionRecord{}, false
	}

	return SessionRecord{
		Level: s.level, LevelType: int(s.levelKind), Loaded: s.loaded, Hero: s.hero, Pack: s.pack,
	}, true
}

// restoreSession puts a saved session back: the level image the source serves is
// loaded and the hero is dropped onto the saved tile through the same
// SyncInitPlrPos search a descend runs (player.cpp:3235-3271), so a level whose
// saved tile is a wall still restores onto a legal one. A town record has no
// level to load, so only the hero and the pack move; ok=false changes nothing.
func (s *State) restoreSession(record SessionRecord, source LevelSource) (Place, bool) {
	if !record.Loaded {
		s.setHero(record.Hero)
		s.pack, s.packRaised = record.Pack, true

		return Place{}, true
	}

	layout, _, ok := source.LevelImage(record.Level, record.LevelType)
	if !ok {
		return Place{}, false
	}

	place, ok := s.LoadLevel(layout, record.Hero, record.Level, record.LevelType)
	if !ok {
		return Place{}, false
	}

	s.pack, s.packRaised = record.Pack, true

	return place, true
}

// setHero moves the hero onto tile and mirrors the tile into the grid's
// Occupancy.Player (dPlayer, gendung.h: the cell holds the player id + 1), so
// the hero field and the grid can never disagree.
func (s *State) setHero(tile Tile) {
	if InDungeonBounds(s.hero.X, s.hero.Y) {
		s.grid.Occupancy.Player[s.hero.Y][s.hero.X] = 0
	}

	s.hero = tile
	s.heroFuture = tile
	s.walkGen++

	if InDungeonBounds(tile.X, tile.Y) {
		s.grid.Occupancy.Player[tile.Y][tile.X] = 1
	}
}

func absInt(v int) int {
	if v < 0 {
		return -v
	}

	return v
}

// markWalkability advances that epoch on an occupancy write.
func (s *State) markWalkability() { s.walkGen++ }
