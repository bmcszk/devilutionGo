package integration_test

// The boot save's session must carry ITS OWN dungeon: every expectation here is read
// off the save's own bytes (its seeds, its dMonster/dItem grids, its view position) or
// off the ported generator the DRLG parity gates pin.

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

// The boot save's measured level census: the solid-tile count is pinned so a
// generation change cannot pass silently (the flat image's count was 0).
const (
	liveBootSolidTiles  = 9676
	liveBootLayoutTiles = world.SizeX * world.SizeY

	// liveBootBorder is the world-tile dirt skirt Pass3 fills around the level, and
	// liveBootEndTileX and liveBootEndTileY the tape's measured end tile
	// on the rebuilt image.
	liveBootBorder   = 16
	liveBootEndTileX = 83
	liveBootEndTileY = 45

	// The cathedral level both archives were recorded on, with the two seed words they
	// carry for it: the generation seed and the re-generation seed.
	liveBootCathedralLevel     = 1
	liveBootCathedralSeed      = 1545811660
	liveBootCathedralLevelSeed = 2688303048
)

// The retail level records the rebuild reads, from the committed corpora the DRLG and
// render parity gates own: this package is the composition root, so it supplies the
// asset bytes the span decoder never opens.
const (
	liveBootMegaTilePath = "../../internal/testdata/drlg/assets/l1.til.csv"
	liveBootSOLPath      = "../../internal/testdata/render/tiles/sol/l1.sol.hex"
)

// cathedralSeedWord is one of the level's seed words as each archive carries it,
// next to the value both are documented to hold.
type cathedralSeedWord struct {
	name       string
	boot       uint32
	reference  uint32
	documented uint32
}

// TestLiveBootLayoutCarriesTheSaveDungeon pins that the session booted from the
// PRE-demo save stands on the Cathedral level 1 floor plan its own seeds describe.
func TestLiveBootLayoutCarriesTheSaveDungeon(t *testing.T) {
	// given the session booted from the committed PRE-demo save
	state := liveBootWorld(t)

	// when its level image is read
	grid := state.Grid()
	solid, walkable := countTiles(func(x, y int) bool { return grid.IsTileSolid(x, y) })

	// then the image carries real walls, not the flat sheet
	if solid == 0 {
		t.Fatalf("the boot session's layout is %d/%d walkable: the flat image is still "+
			"installed, so nothing constrains the walk", walkable, liveBootLayoutTiles)
	}

	if walkable == 0 {
		t.Fatalf("the boot session's layout is %d/%d solid: no tile is walkable", solid, liveBootLayoutTiles)
	}

	// and the count is the generator's, measured
	if solid != liveBootSolidTiles {
		t.Fatalf("the boot layout has %d solid tiles, want the measured %d", solid, liveBootSolidTiles)
	}

	// and the world-tile border is the level's dirt skirt: the far corners are solid,
	// the flat image's were not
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

	// and every monster the save's dMonster grid places stands on a walkable tile, so
	// the save's own grid is the geometry's cross-check
	assertSaveCellsAreWalkable(t, grid, "dMonster", liveBootMonsterCells(t))
}

// TestLiveBootLayoutPositionsAreTheSavesOwn pins the second cross-check: a piece grid
// generated for the wrong seed puts its rooms somewhere else and fails here.
func TestLiveBootLayoutPositionsAreTheSavesOwn(t *testing.T) {
	// given the booted session and the save's own item grid
	state := liveBootWorld(t)
	cells := liveBootItemCells(t)

	// when every dropped item's tile is classified
	grid := state.Grid()

	// then every dropped item lies on floor
	assertSaveCellsAreWalkable(t, grid, "dItem", cells)
}

// TestLiveBootOracleEndTileIsInTheDungeon freezes the EDGE claim and the measured end
// tile (<83,45> on the rebuilt image against <81,0> on the flat one): the walk itself
// is still open, the reference ends at <49,63>.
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

	// and the measured end tile is the one this run recorded
	if end != (world.Tile{X: liveBootEndTileX, Y: liveBootEndTileY}) {
		t.Fatalf("the replayed hero ends at %v, want the measured {%d %d}", end, liveBootEndTileX, liveBootEndTileY)
	}
}

// TestReferenceSaveLayoutMatchesItsOwnDungeon is the second instance: the POST-demo
// reference save carries the SAME seed words for the level both were recorded on, so
// its boot must rebuild the same floor plan, piece for piece, and its own rewritten
// dMonster/dItem grids must lie on that plan too.
func TestReferenceSaveLayoutMatchesItsOwnDungeon(t *testing.T) {
	// given both archives, decoded through the same production import
	bootSpan := liveBootSource(t).Span()
	bootSeeds := liveBootLevelSeeds(t)
	reference := referenceImageSource(t)
	referenceSeeds := referenceLevelSeeds(t)

	// when the level's two seed words are read from each archive in turn: the seed the
	// level was generated from and the seed GenerateLevel re-anchors to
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

	// then the two rides are ONE image, not merely one census: every cell of the [y][x]
	// piece grid matches, classified by the same SOL record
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

// referenceImageSource is the reference archive's source with its own rebuilt image.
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

func assertInsideTheBorder(t *testing.T, tile world.Tile) {
	t.Helper()

	lastInside := world.SizeX - liveBootBorder

	if tile.X < liveBootBorder || tile.Y < liveBootBorder || tile.X >= lastInside || tile.Y >= lastInside {
		t.Fatalf("tile %v is in the %d-tile dirt border the level's Pass3 fills", tile, liveBootBorder)
	}
}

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

// liveBootImageSource is the boot source the live session hydrates from: the production
// span plus the level image the save's own seeds rebuild.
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

// liveBootLevelSeeds is the archive's levelseeds entry: level 1 recorded one, so the
// generator re-anchors to it.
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

func liveBootLevelAssets(t *testing.T) gamesave.LevelAssets {
	t.Helper()

	return gamesave.LevelAssets{MegaTiles: liveBootMegaTiles(t), SOL: liveBootSOL(t)}
}

// liveBootMegaTiles rebuilds the .til record from the committed mega-tile table:
// "count,4" then count*4 micro ids, written back as little-endian MegaTiles.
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

// liveBootSOL decodes the committed cathedral SOL record and applies the level type's
// hand patches, the last step of the load's own classification: the rebuild takes the
// PATCHED record, and the sim package may not import the render layer that ports the
// patch table (ADR-017), so the composition root runs it here.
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

func solBytes(values render.SOLData) []byte {
	out := make([]byte, render.MaxTiles)
	for i, entry := range values {
		out[i] = byte(entry)
	}

	return out
}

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
