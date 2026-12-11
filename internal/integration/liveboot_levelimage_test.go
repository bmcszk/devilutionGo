package integration_test

// GOAL7 LEVEL IMAGE — THE DUNGEON THE BOOT SAVE WAS PLAYED IN.
//
// Upstream's boot HAS the dungeon. LoadGame ends in LoadGameLevel(firstflag,
// ENTRY_LOAD) (loadsave.cpp:2542), whose standard-level branch calls
// CreateLevel(lvldir) (diablo.cpp:3319-3321) and then LoadLevelSOLData
// (diablo.cpp:3402-3416). CreateLevel re-runs the level's own generator from the
// save's seed words — CreateDungeon(DungeonSeeds[currlevel], entry)
// (diablo.cpp:1441-1443) → CreateL5Dungeon's SetRndSeed + GenerateLevel + Pass3
// (levels/drlg_l1.cpp:1298-1313) — and GenerateLevel re-anchors to
// LevelSeeds[currlevel] when the save recorded one (levels/drlg_l1.cpp:1166-1169).
// LoadLevelSOLData then classifies every piece from the level's SOL record
// (levels/dun_tile_data.cpp:100-164).
//
// The level STREAM is not the geometry: LoadLevel reads dCorpse, the monster /
// item / object blocks, dFlags, dItem, dMonster, dObject, dLight, dPreLight and
// AutomapView (loadsave.cpp:2013-2042, :2076-2108) — dPiece and SOLData are
// rebuilt from the seeds, exactly as above. The live-boot session walked a FLAT
// image instead (gamesave/source.go spanLayout: one piece id, SOL 0), which is
// the trajectory divergence the oracle records; this file is the gate that the
// boot save's session carries ITS OWN dungeon.
//
// Every expectation below is read off the save's own bytes (its seeds, its
// dMonster grid, its view position) or off the ported generator the DRLG parity
// gates pin — nothing here is an invented coordinate.

import (
	"encoding/binary"
	"encoding/csv"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"testing"

	"github.com/bmcszk/devilutionGo/internal/diablo/gamesave"
	"github.com/bmcszk/devilutionGo/internal/diablo/levels"
	"github.com/bmcszk/devilutionGo/internal/game/testsupport"
	"github.com/bmcszk/devilutionGo/internal/game/world"
	"github.com/bmcszk/devilutionGo/internal/persist"
	"github.com/bmcszk/devilutionGo/internal/render"
)

// The boot save's measured level census, read off the rebuilt image by this
// wave. liveBootSolidTiles is the count of world tiles whose SOL entry carries
// TileProperties::Solid: the flat image's count was 0, and the count is pinned
// so a generation change cannot pass silently.
const (
	liveBootSolidTiles  = 9676
	liveBootLayoutTiles = world.SizeX * world.SizeY

	// liveBootBorder is the world-tile dirt skirt Pass3 fills around the level
	// (levels/gendung.cpp:594-612) and liveBootEndTile is the tape's measured end
	// tile on the rebuilt image: the flat image ended it at {81,0}, the north
	// dirt edge.
	liveBootBorder   = 16
	liveBootEndTileX = 83
	liveBootEndTileY = 45

	// liveBootCathedralLevel is the level both archives were recorded on
	// (currlevel), and liveBootCathedralSeed / liveBootCathedralLevelSeed are the
	// seed words they carry for it: the generation seed (loadsave.cpp:2517-2521)
	// and the re-generation seed (loadsave.cpp:1919-1932). The cross-check reads
	// all four words off the archives and pins them to this pair.
	liveBootCathedralLevel     = 1
	liveBootCathedralSeed      = 1545811660
	liveBootCathedralLevelSeed = 2688303048
)

// The retail level records the rebuild reads, from the committed corpora the
// DRLG and render parity gates own (internal/testdata/drlg/README.md,
// internal/testdata/render/tiles): this test package is the composition root, so
// it supplies the asset bytes the span decoder never opens.
const (
	// liveBootMegaTilePath is levels\l1data\l1.til (diablo.cpp:1360-1385).
	liveBootMegaTilePath = "../../internal/testdata/drlg/assets/l1.til.csv"
	// liveBootSOLPath is levels\l1data\l1.sol (levels/dun_tile_data.cpp:100-164).
	liveBootSOLPath = "../../internal/testdata/render/tiles/sol/l1.sol.hex"
)

// cathedralSeedWord is one of the level's seed words as each archive carries it,
// next to the value the fixture header documents for both.
type cathedralSeedWord struct {
	name       string
	boot       uint32
	reference  uint32
	documented uint32
}

// TestLiveBootLayoutCarriesTheSaveDungeon is the level-image gate: the session
// booted from the PRE-demo save must stand on the Cathedral level 1 floor plan
// its own seeds describe, not on a flat sheet.
func TestLiveBootLayoutCarriesTheSaveDungeon(t *testing.T) {
	// given the session booted from the committed PRE-demo save
	state := liveBootWorld(t)

	// when its level image is read
	grid := state.Grid()
	solid, walkable := countTiles(func(x, y int) bool { return grid.IsTileSolid(x, y) })

	// then the image carries real walls: the SOL record the level's own pieces
	// index classifies part of the grid solid (LoadLevelSOLData,
	// levels/dun_tile_data.cpp:100-164)

	if solid == 0 {
		t.Fatalf("the boot session's layout is %d/%d walkable: the flat image is still "+
			"installed, so nothing constrains the walk", walkable, liveBootLayoutTiles)
	}

	if walkable == 0 {
		t.Fatalf("the boot session's layout is %d/%d solid: no tile is walkable", solid, liveBootLayoutTiles)
	}

	// and the count is the generator's, measured: the save's seed words expanded
	// through the ported DRLG (levels/l1.go) and Pass3 (levels/piece.go)
	if solid != liveBootSolidTiles {
		t.Fatalf("the boot layout has %d solid tiles, want the measured %d", solid, liveBootSolidTiles)
	}

	// and the world-tile border is the level's dirt skirt (fillDirtPieces,
	// levels/gendung.cpp:594-612): the far corners are solid, the flat image's
	// were not
	for _, corner := range []world.Tile{{X: 0, Y: 0}, {X: world.SizeX - 1, Y: world.SizeY - 1}} {
		if !grid.IsTileSolid(corner.X, corner.Y) {
			t.Fatalf("corner %v is walkable: the level's dirt border did not install", corner)
		}
	}

	// and the save's own view position is walkable — a load that refuses the
	// tile the save puts the hero on is a generation the save disagrees with
	hero := state.Hero()
	if grid.IsTileSolid(hero.X, hero.Y) {
		t.Fatalf("the hero's own tile %v is solid in the rebuilt image", hero)
	}

	// and every monster the save's dMonster grid places stands on a walkable
	// tile: InitMonsters spawns on free floor, so the save's grid is the
	// geometry's own cross-check (loadsave.cpp:2886-2888)
	assertSaveCellsAreWalkable(t, grid, "dMonster", liveBootMonsterCells(t))
}

// TestLiveBootLayoutPositionsAreTheSavesOwn pins the second cross-check: the
// save's dItem grid — the eleven dropped items the boot level carries — must lie
// on walkable tiles of the rebuilt image too. A piece grid generated for the
// wrong seed puts its rooms somewhere else and fails here.
func TestLiveBootLayoutPositionsAreTheSavesOwn(t *testing.T) {
	// given the booted session and the save's own item grid
	state := liveBootWorld(t)
	cells := liveBootItemCells(t)

	// when every dropped item's tile is classified
	grid := state.Grid()

	// then every dropped item lies on floor
	assertSaveCellsAreWalkable(t, grid, "dItem", cells)
}

// TestLiveBootOracleEndTileIsInTheDungeon is the trajectory instrument this wave
// can honestly move: with the level image installed the replay's hero no longer
// runs off the level. MEASURED: the flat image ended the tape at {81,0} — the
// north dirt edge, the class owner's "unconstrained" run — and the rebuilt image
// ends it at {83,45}, one tile from the boot tile {77,46} it walked from. The
// reference ends at {49,63}, so the walk itself is still the open chain (the
// click → destination → walk class); this pin freezes only the EDGE claim and the
// measured tile, so neither can drift back or forward without a deliberate edit.
func TestLiveBootOracleEndTileIsInTheDungeon(t *testing.T) {
	// given the live replay on the rebuilt level image
	run := replayTheLiveTape(t)

	// when the tape's end tile and the grid under it are read
	point := run.lane.hero.Position.Tile
	end := world.Tile{X: point.X, Y: point.Y}
	grid := run.lane.state.Grid()

	// then the hero stands on floor of the level, not in its dirt skirt
	if grid.IsTileSolid(end.X, end.Y) {
		t.Fatalf("the replayed hero ends on the solid tile %v", end)
	}

	assertInsideTheBorder(t, end)

	// and the measured end tile is the one this wave recorded
	if end != (world.Tile{X: liveBootEndTileX, Y: liveBootEndTileY}) {
		t.Fatalf("the replayed hero ends at %v, want the measured {%d %d}", end, liveBootEndTileX, liveBootEndTileY)
	}
}

// TestReferenceSaveLayoutMatchesItsOwnDungeon is the second instance: the
// POST-demo reference save of the same game carries the SAME seed words as the
// boot save for the level both were recorded on (DungeonSeeds[1] = 1545811660,
// LevelSeeds[1] = 2688303048 — both read below off BOTH archives' own bytes), so
// its boot must rebuild the SAME floor plan, piece for piece, and its own
// dMonster and dItem grids, which the tape's play rewrote, must lie on that plan
// too. Two archives, one image: the cross-check cannot be fitted to the boot save
// alone.
func TestReferenceSaveLayoutMatchesItsOwnDungeon(t *testing.T) {
	// given both archives, decoded through the same production import
	bootSpan := liveBootSource(t).Span()
	bootSeeds := liveBootLevelSeeds(t)
	reference := referenceImageSource(t)
	referenceSeeds := referenceLevelSeeds(t)

	// when the level's two seed words are read from each archive in turn — the
	// seed the level was GENERATED from (loadsave.cpp:2517-2521, diablo.cpp:1441-1443)
	// and the seed GenerateLevel re-anchors to (loadsave.cpp:1919-1932,
	// levels/drlg_l1.cpp:1166-1169)
	words := []cathedralSeedWord{
		{
			name:       "DungeonSeeds[1]",
			boot:       bootSpan.DungeonSeeds[liveBootCathedralLevel],
			reference:  reference.Span().DungeonSeeds[liveBootCathedralLevel],
			documented: liveBootCathedralSeed,
		},
		{
			name:       "LevelSeeds[1]",
			boot:       bootSeeds[liveBootCathedralLevel].Seed,
			reference:  referenceSeeds[liveBootCathedralLevel].Seed,
			documented: liveBootCathedralLevelSeed,
		},
	}

	for _, word := range words {
		t.Run(word.name, func(t *testing.T) { assertSeedWordShared(t, word) })
	}

	// given the reference save booted WITH its own rebuilt level image
	loaded, ok := reference.Loaded()
	if !ok {
		t.Fatal("the production import could not decode the reference save")
	}

	state := world.NewState()
	if !state.RestoreLoadedState(loaded.World) {
		t.Fatal("the hydrate refused the reference save's world image")
	}

	// then the two rides are ONE image, not merely one census: every cell of the
	// [y][x] dPiece grid is the boot save's piece, classified by the same SOL
	// record the level's own pieces index
	grid := state.Grid()
	assertSameFloorPlan(t, liveBootWorld(t).Grid(), grid)

	// and the census of that shared image is the measured one
	solid, _ := countTiles(func(x, y int) bool { return grid.IsTileSolid(x, y) })
	if solid != liveBootSolidTiles {
		t.Fatalf("the reference layout has %d solid tiles, want the boot layout's %d", solid, liveBootSolidTiles)
	}

	// and the played-through save's grids still agree with that plan
	monsters := loaded.World.Monsters
	items := loaded.World.Items

	assertSaveCellsAreWalkable(t, grid, "dMonster",
		occupiedCells("dMonster", len(monsters), func(i int) int { return int(monsters[i]) }))
	assertSaveCellsAreWalkable(t, grid, "dItem",
		occupiedCells("dItem", len(items), func(i int) int { return int(items[i]) }))
}

// referenceImageSource is the reference archive's source with its own rebuilt
// image: the same wiring as the boot source, over the post-demo save.
func referenceImageSource(t *testing.T) gamesave.Source {
	t.Helper()

	source, err := gamesave.NewImageSource(
		referenceStreamEntry(t),
		referenceMode,
		referenceLevelSeeds(t),
		levels.Quests{},
		liveBootLevelAssets(t),
	)
	if err != nil {
		t.Fatalf("gamesave.NewImageSource(reference): %v", err)
	}

	return source
}

// referenceLevelSeeds is the reference archive's `levelseeds` entry.
func referenceLevelSeeds(t *testing.T) persist.LevelSeeds {
	t.Helper()

	entry, err := persist.ReadArchiveEntry(
		persist.LegacySVStore{Path: stageReferenceArchive(t), Mode: referenceMode}, persist.LevelSeedsEntryName)
	if err != nil {
		t.Fatalf("read reference levelseeds entry: %v", err)
	}

	seeds, err := persist.DecodeLevelSeeds(entry, referenceMode)
	if err != nil {
		t.Fatalf("decode reference levelseeds entry: %v", err)
	}

	return seeds
}

// assertSeedWordShared fails unless the reference archive carries the same seed
// word as the boot archive, and that word is the documented one.
func assertSeedWordShared(t *testing.T, word cathedralSeedWord) {
	t.Helper()

	if word.reference != word.boot {
		t.Fatalf("%s: the reference save carries %d, the boot save %d: the two archives do not share "+
			"the seed word their floor plan is rebuilt from", word.name, word.reference, word.boot)
	}

	if word.boot != word.documented {
		t.Fatalf("%s: the boot save carries %d, want the documented %d", word.name, word.boot, word.documented)
	}
}

// assertSameFloorPlan fails on the first tile where the two hydrated images
// disagree, and on differing SOL classifications of the same pieces.
func assertSameFloorPlan(t *testing.T, boot, reference *world.Grid) {
	t.Helper()

	for y := range world.SizeY {
		for x := range world.SizeX {
			if reference.Piece[y][x] != boot.Piece[y][x] {
				t.Fatalf("the reference save rebuilds a different piece grid than the boot save at {%d %d}: "+
					"piece %d, the boot save's image has %d", x, y, reference.Piece[y][x], boot.Piece[y][x])
			}
		}
	}

	if !slices.Equal(reference.SOLData, boot.SOLData) {
		t.Fatalf("the two archives' floor plans classify their pieces differently: %d SOL entries, "+
			"the boot save's %d", len(reference.SOLData), len(boot.SOLData))
	}
}

// assertSaveCellsAreWalkable fails on the first save cell that the rebuilt
// image classifies solid, naming the grid and the tile.
func assertSaveCellsAreWalkable(t *testing.T, grid *world.Grid, name string, cells []liveBootCell) {
	t.Helper()

	if len(cells) == 0 {
		t.Fatalf("the save's %s grid marked no cell: the cross-check is vacuous", name)
	}

	for _, cell := range cells {
		if grid.IsTileSolid(cell.tile.X, cell.tile.Y) {
			t.Fatalf("the save's %s marks tile %v as occupied, but the rebuilt level image "+
				"classifies it solid: the generation and the save disagree", name, cell.tile)
		}
	}
}

// assertInsideTheBorder fails on a tile in the level's dirt skirt.
func assertInsideTheBorder(t *testing.T, tile world.Tile) {
	t.Helper()

	lastInside := world.SizeX - liveBootBorder

	if tile.X < liveBootBorder || tile.Y < liveBootBorder || tile.X >= lastInside || tile.Y >= lastInside {
		t.Fatalf("tile %v is in the %d-tile dirt border the level's Pass3 fills "+
			"(levels/gendung.cpp:594-612)", tile, liveBootBorder)
	}
}

// countTiles counts the tiles that satisfy one predicate.
func countTiles(matches func(x, y int) bool) (yes, no int) {
	for y := range world.SizeY {
		for x := range world.SizeX {
			if matches(x, y) {
				yes++
			} else {
				no++
			}
		}
	}

	return yes, no
}

// liveBootImageSource is the boot source the live session hydrates from: the
// production span PLUS the level image the save's own seeds rebuild
// (gamesave.NewImageSource → GameSpan.LevelImage). It replaces the flat span
// source for every live-boot gate, so the session the tape plays walks the
// dungeon the save was recorded in.
func liveBootImageSource(t *testing.T) gamesave.Source {
	t.Helper()

	source, err := gamesave.NewImageSource(
		liveBootStreamEntry(t),
		referenceMode,
		liveBootLevelSeeds(t),
		levels.Quests{},
		liveBootLevelAssets(t),
	)
	if err != nil {
		t.Fatalf("gamesave.NewImageSource(boot): %v", err)
	}

	return source
}

// liveBootLevelSeeds is the archive's `levelseeds` entry (loadsave.cpp:1919-1932):
// the per-level re-generation seeds the boot save recorded. Level 1 has one, so
// the generator re-anchors to it (levels/drlg_l1.cpp:1166-1169).
func liveBootLevelSeeds(t *testing.T) persist.LevelSeeds {
	t.Helper()

	entry, err := persist.ReadArchiveEntry(liveBootStore(t), persist.LevelSeedsEntryName)
	if err != nil {
		t.Fatalf("read boot levelseeds entry: %v", err)
	}

	seeds, err := persist.DecodeLevelSeeds(entry, referenceMode)
	if err != nil {
		t.Fatalf("decode boot levelseeds entry: %v", err)
	}

	return seeds
}

// liveBootLevelAssets supplies the cathedral's retail tile records from the
// committed corpora.
func liveBootLevelAssets(t *testing.T) gamesave.LevelAssets {
	t.Helper()

	return gamesave.LevelAssets{MegaTiles: liveBootMegaTiles(t), SOL: liveBootSOL(t)}
}

// liveBootMegaTiles rebuilds the levels\l1data\l1.til record from the committed
// mega-tile table: "count,4" then count*4 micro ids, written back as the
// little-endian MegaTile array LoadFileInMem<MegaTile> reads
// (diablo.cpp:1360-1385, levels/dun_tile_data.hpp:56-61).
func liveBootMegaTiles(t *testing.T) []byte {
	t.Helper()

	records := readCorpusCSV(t, liveBootMegaTilePath)
	if len(records) != 2 {
		t.Fatalf("%s: %d records, want 2", liveBootMegaTilePath, len(records))
	}

	count, err := strconv.Atoi(records[0][0])
	if err != nil {
		t.Fatalf("%s: header count: %v", liveBootMegaTilePath, err)
	}

	if got := len(records[1]); got != count*4 {
		t.Fatalf("%s: %d micro ids, want %d", liveBootMegaTilePath, got, count*4)
	}

	out := make([]byte, 0, count*8)

	for _, field := range records[1] {
		micro, err := strconv.ParseUint(field, 10, 16)
		if err != nil {
			t.Fatalf("%s: micro id %q: %v", liveBootMegaTilePath, field, err)
		}

		out = binary.LittleEndian.AppendUint16(out, uint16(micro))
	}

	return out
}

// liveBootSOL decodes the committed cathedral SOL record and applies the level
// type's hand patches — LoadLevelSOLData's own last step
// (levels/dun_tile_data.cpp:100-164). The rebuild takes the PATCHED record: the
// sim package may not import the render layer that ports the patch table
// (ADR-017 sim purity), so the composition root runs it, like the town layout.
func liveBootSOL(t *testing.T) []byte {
	t.Helper()

	dump, err := os.ReadFile(filepath.Clean(liveBootSOLPath))
	if err != nil {
		t.Fatalf("read committed SOL record: %v", err)
	}

	sol, err := testsupport.DecodeXXD(dump)
	if err != nil {
		t.Fatalf("decode committed SOL record: %v", err)
	}

	values, err := render.LoadSOLData(sol)
	if err != nil {
		t.Fatalf("LoadSOLData: %v", err)
	}

	return solBytes(render.ApplySOLHandPatches(values, render.LevelCathedral))
}

// solBytes is one patched SOLData array as the record bytes the layout holds.
func solBytes(values render.SOLData) []byte {
	out := make([]byte, render.MaxTiles)
	for i, entry := range values {
		out[i] = byte(entry)
	}

	return out
}

// readCorpusCSV parses one committed comma-separated corpus file.
func readCorpusCSV(t *testing.T, path string) [][]string {
	t.Helper()

	file, err := os.Open(filepath.Clean(path))
	if err != nil {
		t.Fatalf("open corpus %s: %v", path, err)
	}

	defer func() { _ = file.Close() }()

	reader := csv.NewReader(file)
	reader.FieldsPerRecord = -1

	records, err := reader.ReadAll()
	if err != nil {
		t.Fatalf("parse corpus %s: %v", path, err)
	}

	return records
}
