package world

import (
	"encoding/binary"
	"errors"
	"hash/fnv"
	"slices"

	"github.com/bmcszk/devilutionGo/internal/engine"
	"github.com/bmcszk/devilutionGo/internal/game/kernel"
	"github.com/bmcszk/devilutionGo/internal/light"
)

// spawnSearchRadius is the FindClosestValidPosition bound of the spawn search
// (player.cpp:3259).
const spawnSearchRadius = 50

// ErrNoSlot reports that a save slot holds no session to load. A caller that
// gets a different error has a broken store, not an empty slot.
var ErrNoSlot = errors.New("world: save slot holds no session")

// syncInitOffsets is the SyncInitPlrPos offset table (player.cpp:3240).
var syncInitOffsets = [8][2]int{
	{0, 0}, {1, 0}, {0, 1}, {1, 1}, {2, 0}, {0, 2}, {1, 2}, {2, 1},
}

// Place is where a level load put the player, plus the level identity the load
// announces.
type Place struct {
	// Tile is the tile the player stands on after the SyncInitPlrPos search.
	Tile Tile
	// Level and LevelType are the loaded level's identity.
	Level, LevelType int
}

// LevelSource serves the level image a Descend command asks for: the seam the
// diablo layer fills with its committed corpus, so world owns no layout.
type LevelSource interface {
	// LevelImage returns the level's grid image and the tile the player enters
	// on; ok=false when the level cannot be loaded.
	LevelImage(level, levelType int) (*LevelLayout, Tile, bool)
}

// StartingPack is the hero one class's data raises: the base stats and the
// starting life and mana CreatePlayer copies out of the class attributes
// (player.cpp:2287-2330). Life and mana arrive in the 1/64 raw scale upstream
// stores them in (player.h:236-243).
type StartingPack struct {
	// Class is the class ordinal the pack belongs to (classdat.tsv row).
	Class int
	// BaseStr, BaseMag, BaseDex and BaseVit are the class's starting stats.
	BaseStr, BaseMag, BaseDex, BaseVit int
	// HPBase, MaxHPBase, ManaBase and MaxManaBase are the starting vitals.
	HPBase, MaxHPBase, ManaBase, MaxManaBase int
}

// PackSource serves the starting pack a CreatePack command asks for: the seam
// the diablo layer fills from its committed class data, so world owns no table.
type PackSource interface {
	// StartingPack returns the pack for a class ordinal; ok=false when the
	// class has no pack to raise.
	StartingPack(class int) (StartingPack, bool)
}

// LoadedState is one decoded save's session state: the world image the hydrate
// verb writes into a live State — the grids, the hero and the level identity.
// It is a plain value, so the decoder that produces it (persist) owns no world
// type and world owns no save format (ADR-008, ADR-022).
//
// A nil grid image reports false from RestoreLoaded: a load with no level is
// not a session.
type LoadedState struct {
	// Level and LevelType are the save header's currlevel and dungeon_type
	// (loadsave.cpp:2783-2787).
	Level, LevelType int
	// LevelSeed is DungeonSeeds[currlevel]: the seed the level was generated
	// from (loadsave.cpp:2824-2826).
	LevelSeed uint32
	// HeroTile is the tile the hero stands on — the save's view position at the
	// pin (the census's (49,63)), which is what a loaded hero occupies.
	HeroTile Tile
	// Lay is the level image the grid maps onto: the pieces, the SOL
	// classification and the transparency regions.
	Lay *LevelLayout
	// Flags is dFlags per cell, in the save's row-outer order
	// (loadsave.cpp:2874-2878), indexed [y*SizeX+x].
	Flags []uint8
	// Monsters is the decoded dMonster grid, indexed [y*SizeX+x]
	// (dun_tile_data.hpp:118).
	Monsters []int32
	// Items is the decoded dItem grid, indexed [y*SizeX+x] (the value is the
	// item index + 1, items.cpp:100).
	Items []uint8
	// Objects is the decoded dObject grid, indexed [y*SizeX+x] (the value is
	// the Objects index + 1).
	Objects []int8
	// CorseGrid is the decoded dCorpse grid, indexed [y*SizeX+x]; the world
	// grid carries no corpse array yet, so it rides here for the consumers that
	// need it later (recorded deviation, home: the corpse slice).
	CorpseGrid []int8
	// PreLights is the save's dPreLight image, row-outer [y*SizeX+x]
	// (loadsave.cpp:2640-2643). The hydrate writes it as dPreLight and re-derives
	// dLight from it; an empty image keeps the InitGlobals default.
	PreLights []uint8
	// AutomapView is the save's explored map, row-outer [y*AutomapWidth+x]
	// (loadsave.cpp:2644-2649). The load rewrites MAP_EXP_OLD to MAP_EXP_SELF
	// (:2645), which the hydrate does.
	AutomapView []uint8
	// HeroLightRadius is the hero block's _pLightRad: the radius of the one light
	// a hydrated single-player session repaints dLight from (loadsave.cpp:2650-2652:
	// the memcpy and ChangeLightXY; the paint itself is ProcessLightList, :2674).
	HeroLightRadius uint8
	// KillCounts is MonsterKillCounts as the save carries it (loadsave.cpp:2811-2816).
	KillCounts []int32
}

// SessionRecord is one save slot's session: where the hero stood, the level the
// session had loaded and the pack the hero was raised from. It is the world's
// own value, so the archive seam below carries no storage type (ADR-008).
type SessionRecord struct {
	// Slot is the save slot the record belongs to (MAX_CHARACTERS slots,
	// pfile.h:24).
	Slot int
	// LevelSeed is LevelSeeds[currlevel]: the seed the frozen level was
	// generated from (loadsave.cpp:1907-1918, re-seeded on load through
	// SetRndSeedForDungeonLevel, diablo.cpp:3097-3105).
	LevelSeed uint32
	// Level and LevelType are the frozen level's identity; Loaded is false for
	// a session that never entered a dungeon.
	Level, LevelType int
	Loaded           bool
	// Hero is the tile the hero stood on when the slot was written; a load
	// drops the hero back onto it through the SyncInitPlrPos window
	// (player.cpp:3235-3271).
	Hero Tile
	// Pack is the pack the hero was raised from (CreatePlayer,
	// player.cpp:2283-2330).
	Pack StartingPack
}

// SessionArchive reads and writes session records by slot. It is a
// consumer-defined seam: the diablo layer fills it with the persist store, so
// world owns no storage, no file format and no database handle (ADR-008).
type SessionArchive interface {
	// SaveSlot freezes rec into its slot and reports a write failure.
	SaveSlot(rec SessionRecord) error
	// LoadSlot returns the record in slot, or ErrNoSlot when the slot holds
	// none.
	LoadSlot(slot int) (SessionRecord, error)
}

// LoadLevel replaces the grid with layout and moves the player to the level's
// entry tile — the half of LoadGameLevel (diablo.cpp:3142-3200) this slice owns.
// SyncInitPlrPos then searches the entry tile's window for a tile the player may
// stand on (player.cpp:3235-3271), so a level whose entry is a wall still boots
// onto a legal tile; ok=false leaves the grid loaded and the player in place.
func (s *State) LoadLevel(layout *LevelLayout, spawn Tile, level, levelType int) (Place, bool) {
	if !s.grid.loadImage(layout) {
		return Place{}, false
	}

	tile, ok := s.spawnNear(spawn)
	if !ok {
		return Place{}, false
	}

	s.setHero(tile)
	s.level = level
	s.levelKind = LevelKind(levelType)
	s.loaded = true
	s.grid.Flags[tile.Y][tile.X] |= FlagExplored

	return Place{Tile: tile, Level: level, LevelType: levelType}, true
}

// spawnNear is SyncInitPlrPos (player.cpp:3235-3271): the two-by-two window the
// player is dropped into, then FindClosestValidPosition out to 50 tiles
// (player.cpp:3240-3261).
func (s *State) spawnNear(spawn Tile) (Tile, bool) {
	if tile, ok := s.spawnInWindow(spawn); ok {
		return tile, true
	}

	near, ok := engine.FindClosestValidPosition(
		func(p engine.Point) bool { return s.PosOkPlayer(Tile{X: p.X, Y: p.Y}) },
		engine.Point{X: spawn.X, Y: spawn.Y}, 1, spawnSearchRadius,
	)

	return Tile{X: near.X, Y: near.Y}, ok
}

// spawnInWindow walks the SyncInitPlrPos offset table in upstream order
// (player.cpp:3240-3247).
func (s *State) spawnInWindow(spawn Tile) (Tile, bool) {
	for _, offset := range syncInitOffsets {
		tile := Tile{X: spawn.X + offset[0], Y: spawn.Y + offset[1]}
		if s.PosOkPlayer(tile) {
			return tile, true
		}
	}

	return Tile{}, false
}

// LayoutDigest folds the grid's layout — the piece layer and its SOL
// classification — into one word, so a state hash that folds the digest changes
// whenever the level does. Both layers are read in the layout's own x-major
// order (dun_tile_data.hpp:99), never by map iteration.
func (g *Grid) LayoutDigest() uint64 {
	h := fnv.New64a()

	var buf [4]byte

	for x := range SizeX {
		for y := range SizeY {
			piece := g.Piece[y][x]

			binary.LittleEndian.PutUint32(buf[:], uint32(piece))
			_, _ = h.Write(buf[:])

			binary.LittleEndian.PutUint32(buf[:], uint32(g.tileProperties(x, y)))
			_, _ = h.Write(buf[:])
		}
	}

	return h.Sum64()
}

// tileProperties is one tile's SOL entry, zero for a piece index the record does
// not cover (the same bound TileHasAny applies).
func (g *Grid) tileProperties(x, y int) TileProperties {
	piece := g.Piece[y][x]
	if piece < 0 || piece >= len(g.SOLData) {
		return TileNone
	}

	return g.SOLData[piece]
}

// PosOkPlayer is PosOkPlayer (player.cpp:3086-3112): the
// tile must be inside the dungeon, walkable, and free of a living monster. The
// other-player branch needs the multiplayer player registry, which this slice
// does not carry yet, so it stops there instead of inventing occupancy.
//
// The monster branch is upstream's, in its order: a town session blocks every
// occupied tile (dMonster ids only exist on a loaded dungeon level), and on a
// dungeon level only a corpse leaves the tile free (player.cpp:3099-3109).
func (s *State) PosOkPlayer(tile Tile) bool {
	if !InDungeonBounds(tile.X, tile.Y) || !s.grid.IsTileWalkable(tile.X, tile.Y) {
		return false
	}

	return s.monsterCellAllowsPlayer(tile)
}

func (s *State) monsterCellAllowsPlayer(tile Tile) bool {
	cell := s.grid.Occupancy.Monster[tile.Y][tile.X]
	if cell == 0 {
		return true
	}
	if s.levelKind.IsTown() || cell <= 0 {
		return false
	}
	return !s.monsterAlive(tile)
}

// TakeFloorItem removes the item lying on the player's own tile and reports the
// Items index it held — the floor half of InvGetItem, which reads dItem at the
// item's position and clears it through CleanupItems (inv.cpp:1678, :1053-1057).
// A tile with no item changes nothing, so the handler announces nothing.
func (s *State) TakeFloorItem() (int, Tile, bool) {
	tile := s.hero
	if !InDungeonBounds(tile.X, tile.Y) {
		return 0, Tile{}, false
	}

	cell := s.grid.Occupancy.Item[tile.Y][tile.X]
	if cell == 0 {
		return 0, Tile{}, false
	}

	s.grid.Occupancy.Item[tile.Y][tile.X] = 0

	return cell - 1, tile, true
}

// RegisterSessionVerbs wires the transitions the walk owns as kernel verbs: a
// Descend loads the level image source serves, a Loot takes the item under the
// player. Each announces its change and stays silent when nothing changed
// (ADR-018 laws 2 and 3).
func RegisterSessionVerbs(k *kernel.Kernel, s *State, source LevelSource) {
	k.Register(kernel.KindDescend, descendHandler(s, source))
	k.Register(kernel.KindLoot, lootHandler(s))
}

// RegisterCreatePack wires the session's hero creation as a kernel verb: the
// pack the class source serves raises the hero on the command's spawn tile and
// the handler announces it (ADR-018 laws 2 and 3).
func RegisterCreatePack(k *kernel.Kernel, s *State, packs PackSource) {
	k.Register(kernel.KindCreatePack, createPackHandler(s, packs))
}

// RegisterSaveLoad wires the session's save and load verbs: a SaveSlot freezes
// the session through the archive seam, a LoadSlot puts it back. Each announces
// its change and stays silent when nothing changed (ADR-018 laws 2 and 3).
func RegisterSaveLoad(k *kernel.Kernel, s *State, archive SessionArchive, source LevelSource) {
	k.Register(kernel.KindSaveSlot, saveSlotHandler(s, archive))
	k.Register(kernel.KindLoadSlot, loadSlotHandler(s, archive, source))
}

// saveSlotHandler applies one SaveSlot command: A is the slot, B the level seed
// the slot freezes.
func saveSlotHandler(s *State, archive SessionArchive) kernel.Handler {
	return func(c kernel.Command, _ *kernel.Streams) []kernel.Event {
		record, ok := s.sessionRecord()
		if !ok {
			return nil
		}

		record.Slot, record.LevelSeed = int(c.A), uint32(c.B)

		if err := archive.SaveSlot(record); err != nil {
			// A write that failed left the session where it was, so the pass
			// announces nothing (law 2). The archive reports its own failure.
			return nil
		}

		return []kernel.Event{
			{Kind: kernel.KindSavedSlot, A: int32(record.Slot), B: int32(record.Level), C: int32(record.LevelSeed)},
		}
	}
}

// loadSlotHandler applies one LoadSlot command: A is the slot, B the level seed
// the caller expects the slot to hold. A slot written from another level seed
// names a different dungeon than the one the caller means, so the handler stays
// silent instead of restoring state nobody asked for (law 2).
func loadSlotHandler(s *State, archive SessionArchive, source LevelSource) kernel.Handler {
	return func(c kernel.Command, _ *kernel.Streams) []kernel.Event {
		record, err := archive.LoadSlot(int(c.A))
		if err != nil || record.LevelSeed != uint32(c.B) {
			return nil
		}

		place, ok := s.restoreSession(record, source)
		if !ok {
			return nil
		}

		return []kernel.Event{{
			Kind: kernel.KindLoadedSlot,
			A:    int32(record.Slot),
			B:    int32(place.Level),
			C:    int32(place.LevelType)<<16 | int32(place.Tile.Y*SizeX+place.Tile.X),
		}}
	}
}

// createPackHandler applies one CreatePack command: A is the class ordinal, B
// and C the spawn tile.
func createPackHandler(s *State, packs PackSource) kernel.Handler {
	return func(c kernel.Command, _ *kernel.Streams) []kernel.Event {
		pack, ok := packs.StartingPack(int(c.A))
		if !ok {
			return nil
		}

		tile := Tile{X: int(c.B), Y: int(c.C)}
		if !s.CreateFromPack(pack, tile) {
			return nil
		}

		return []kernel.Event{{Kind: kernel.KindCreatedPack, A: int32(pack.Class), B: int32(tile.X), C: int32(tile.Y)}}
	}
}

// descendHandler applies one Descend command: A is the level number, B the
// dungeon_type the caller expects.
func descendHandler(s *State, source LevelSource) kernel.Handler {
	return func(c kernel.Command, _ *kernel.Streams) []kernel.Event {
		layout, spawn, ok := source.LevelImage(int(c.A), int(c.B))
		if !ok {
			return nil
		}

		place, ok := s.LoadLevel(layout, spawn, int(c.A), int(c.B))
		if !ok {
			return nil
		}

		return []kernel.Event{{
			Kind: kernel.KindDescended,
			A:    int32(place.Level),
			B:    int32(place.LevelType),
			C:    int32(place.Tile.Y*SizeX + place.Tile.X),
		}}
	}
}

// lootHandler applies one Loot command to the slice.
func lootHandler(s *State) kernel.Handler {
	return func(kernel.Command, *kernel.Streams) []kernel.Event {
		index, tile, ok := s.TakeFloorItem()
		if !ok {
			return nil
		}

		return []kernel.Event{{Kind: kernel.KindLooted, A: int32(index), B: int32(tile.X), C: int32(tile.Y)}}
	}
}

// RestoreHero puts the hero on tile and marks the session as hero-bearing: the
// loaded sibling of CreateFromPack. It is the tile half only — the hero's stats
// live in the diablo layer's entity, which the caller owns — so nothing here
// derives a pack.
//
// The tile rules a create enforces are NOT applied: a loaded hero stands where
// the save says it stands (LoadPlayer copies the position verbatim,
// loadsave.cpp:1380-1400), and a save whose tile the grid now refuses is a save
// the level generator disagrees with, not a spawn to relocate.
func (s *State) RestoreHero(tile Tile) {
	s.setHero(tile)
	s.packRaised = true
}

// RestoreLoadedState writes the decoded save's world image: the level layout onto
// the grid, dFlags/occupancy cell for cell, the hero and the level identity. It
// is the world half of WM_DIABLOADGAME (diablo.cpp:2712-2715) and it is the
// second boot path — a session that already raised a hero or hydrated refuses it
// (ok=false, nothing written) so the two boots stay exclusive.
//
// The monster registry and the item registry are the caller's half: they are
// wired through their own restore verbs, because their slot arrays live in the
// diablo layer (ADR-008).
//
// The light grids are the save's, in upstream's load order: dPreLight is loaded
// from the stream (loadsave.cpp:2640-2643), dLight is RECOMPUTED from it — the
// memcpy at :2650-2652 then the hero light's cone painted by ProcessLightList
// (:2674) — because upstream never trusts the stream's dLight bytes, and the
// explored map is loaded with MAP_EXP_OLD rewritten to MAP_EXP_SELF (:2644-2649).
// A LoadedState with no dPreLight image keeps InitGlobals' default
// (levels/gendung.cpp:301-307), which is all a save without light state can
// honestly restore.
func (s *State) RestoreLoadedState(loaded LoadedState) bool {
	if loaded.Lay == nil || s.hydrated || s.packRaised {
		return false
	}

	if !s.grid.loadImage(loaded.Lay) {
		return false
	}

	s.writeLoadedFlags(loaded.Flags)
	s.writeLoadedOccupancy(loaded)
	s.writeLoadedAutomap(loaded.AutomapView)

	s.setHero(loaded.HeroTile)
	s.lights.InitLight(light.LevelType(loaded.LevelType))

	if len(loaded.PreLights) != 0 {
		s.lights.RestorePreLight(loaded.PreLights)
		s.lights.RepaintHeroLight(loaded.HeroTile, loaded.HeroLightRadius)
	}

	s.level = loaded.Level
	s.levelKind = LevelKind(loaded.LevelType)
	s.loaded = true
	s.levelSeed = loaded.LevelSeed
	s.killCounts = slices.Clone(loaded.KillCounts)
	s.hydrated = true

	return true
}

// writeLoadedAutomap writes the save's AutomapView in the save's row-outer order
// (loadsave.cpp:2644-2649), rewriting the vanilla MAP_EXP_OLD mark to
// MAP_EXP_SELF (:2645). A grid the caller left empty writes nothing.
func (s *State) writeLoadedAutomap(cells []uint8) {
	for y := range AutomapHeight {
		for x := range AutomapWidth {
			index := y*AutomapWidth + x
			if index >= len(cells) {
				return
			}

			s.automap[x][y] = loadedExplorer(cells[index])
		}
	}
}

// loadedExplorer is one saved automap byte as the load leaves it: the vanilla
// MAP_EXP_OLD mark becomes MAP_EXP_SELF (loadsave.cpp:2645).
func loadedExplorer(explorer uint8) uint8 {
	if light.Exploration(explorer) == light.ExpOld {
		return uint8(light.ExpSelf)
	}

	return explorer
}

// Hydrated reports whether the session was hydrated from a save: the state the
// gate's second-hydrate rule and the demo boot both read.
func (s *State) Hydrated() bool { return s.hydrated }

// LoadedLevelSeed is LevelSeeds[currlevel] as the hydrate wrote it.
func (s *State) LoadedLevelSeed() uint32 { return s.levelSeed }

// KillCounts returns MonsterKillCounts as the save carries it, kills included.
func (s *State) KillCounts() []int32 { return slices.Clone(s.killCounts) }

// SetKillCount writes one type's MonsterKillCounts entry: the sink a kill path
// hands the registry so the table a save writes is the live one.
func (s *State) SetKillCount(typeIndex int, count int32) {
	if typeIndex < 0 || typeIndex >= len(s.killCounts) {
		return
	}

	s.killCounts[typeIndex] = count
}

// writeLoadedFlags copies the save's dFlags cells onto the grid, in the save's
// row-outer order (loadsave.cpp:2874-2878).
func (s *State) writeLoadedFlags(flags []uint8) {
	for y := range SizeY {
		for x := range SizeX {
			index := y*SizeX + x
			if index >= len(flags) {
				return
			}

			s.grid.Flags[y][x] = DungeonFlag(flags[index])
		}
	}
}

// writeLoadedOccupancy copies the save's three occupant grids onto the grid. The
// dMonster cell keeps its sign (a negative cell is a monster in flight,
// monster.cpp:5045-5050); dItem and dObject keep their index+1 encoding.
func (s *State) writeLoadedOccupancy(loaded LoadedState) {
	writeLoadedMonsters(&s.grid.Occupancy, loaded.Monsters)
	writeLoadedIndexes(loaded.Items, func(y, x, value int) { s.grid.Occupancy.Item[y][x] = value })
	writeLoadedIndexes(loaded.Objects, func(y, x, value int) { s.grid.Occupancy.Object[y][x] = value })
}

// writeLoadedMonsters writes the dMonster grid.
func writeLoadedMonsters(occupancy *Occupancy, cells []int32) {
	for y := range SizeY {
		for x := range SizeX {
			if index := y*SizeX + x; index < len(cells) {
				occupancy.Monster[y][x] = cells[index]
			}
		}
	}
}

// writeLoadedIndexes writes one byte- or int8-valued occupant grid through set,
// which receives the cell's [y][x] coordinates and the decoded value. A grid the
// caller left empty writes nothing.
func writeLoadedIndexes[T uint8 | int8](cells []T, set func(int, int, int)) {
	for y := range SizeY {
		for x := range SizeX {
			if index := y*SizeX + x; index < len(cells) {
				set(y, x, int(cells[index]))
			}
		}
	}
}

// CanStep is CanStep for two session tiles (tile_properties.cpp:66-86): the path
// search's step predicate, so a walk path is built over the same corner rules a
// single step is judged by.
func (s *State) CanStep(from, to Tile) bool {
	return s.grid.CanStep(from.X, from.Y, to.X, to.Y)
}

// MoveHero writes the hero onto tile — the tile write every completed walk step
// performs (DoWalk's `player.position.tile = player.position.temp`,
// player.cpp:417-422): the old dPlayer cell is cleared, the new one claimed, and
// the tile is marked explored (the reveal that rides the same step,
// player.cpp:427-428).
func (s *State) MoveHero(tile Tile) {
	s.setHero(tile)

	if InDungeonBounds(tile.X, tile.Y) {
		s.grid.Flags[tile.Y][tile.X] |= FlagExplored
	}
}

// PathExists reports whether FindPath reaches tile from the hero over the same
// predicates MakePlrPath uses. The gate's RuleNoPath reads it: a click no path
// reaches cannot change anything (ADR-018 law 6).
func (s *State) PathExists(tile Tile) bool {
	if !InDungeonBounds(tile.X, tile.Y) {
		return false
	}

	path := make([]int8, engine.MaxPathLengthPlayer)

	steps := engine.FindPath(
		func(from, to engine.Point) bool { return s.CanStep(Tile{X: from.X, Y: from.Y}, Tile{X: to.X, Y: to.Y}) },
		func(point engine.Point) bool { return s.PosOkPlayer(Tile{X: point.X, Y: point.Y}) },
		engine.Point{X: s.hero.X, Y: s.hero.Y}, engine.Point{X: tile.X, Y: tile.Y}, path)

	return steps > 0
}
