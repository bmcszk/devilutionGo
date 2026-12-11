package gamesave_test

// The production import's own oracle: the committed reference game stream decoded
// into the session value the hydrate verb takes, checked against the census the
// fixture pipeline measured once (internal/testdata/demo/demo_0.reference_*.tsv,
// read at runtime — never a typed literal).

import (
	"encoding/binary"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/bmcszk/devilutionGo/internal/diablo/gamesave"
	"github.com/bmcszk/devilutionGo/internal/game/session"
	"github.com/bmcszk/devilutionGo/internal/game/testsupport"
	"github.com/bmcszk/devilutionGo/internal/game/world"
	"github.com/bmcszk/devilutionGo/internal/light"
	"github.com/bmcszk/devilutionGo/internal/persist"
)

const (
	// referenceSaveDump is the committed reference archive, as an xxd dump.
	referenceSaveDump = "../../persist/testdata/demo_0_reference_spawn_0.sv.hex"
	// censusPath is the census the fixture pipeline measured from that archive.
	censusPath = "../../testdata/demo/demo_0.reference_census.tsv"
	// itemsPath is the item/quest census of the same archive.
	itemsPath = "../../testdata/demo/demo_0.reference_items.tsv"
)

// referenceMode is the archive's mode: shareware Diablo (gbIsSpawn,
// timedemo_test.cpp:66).
var referenceMode = persist.GameMode{Spawn: true}

// censusHeader is the reference census's header rows.
var censusHeader = censusSelector{kind: "header"}

// censusPlayerGame is the item census's game-stream player rows.
var censusPlayerGame = censusSelector{kind: "player", block: "game"}

// censusSelector names one census table's rows: the kind, and the block when the
// file carries several block families.
type censusSelector struct {
	kind, block string
}

// censusRow is one census line: the committed TSVs carry two shapes, a
// "<kind>\t<key>\t<value...>" scalar row (demo_0.reference_census.tsv) and a
// "<kind>\t<block>\t<key>\t<value...>" row (demo_0.reference_items.tsv).
type censusRow struct {
	kind, block, key string
	values           []string
}

// TestReadGameSpanCarriesTheReferenceCensus pins the span against the census: the
// header's counters, the kill table's total and the hero's own load-state words,
// every expectation read from the committed TSVs at runtime.
//
// given the committed reference stream, when it is decoded, then the span carries
// the census.
func TestReadGameSpanCarriesTheReferenceCensus(t *testing.T) {
	// given the committed reference stream and its census
	span := readReferenceSpan(t)
	census := readCensus(t, censusPath, censusHeader)

	// when its blocks are walked
	header := span.Header

	// then the header's counters are the census's
	for _, scalar := range []struct {
		key  string
		got  int
		want int
	}{
		{"currlevel", int(header.CurrLevel), census["currlevel"]},
		{"level_type", int(header.LevelType), census["level_type"]},
		{"active_monsters", int(header.ActiveMonsters), census["active_monsters"]},
		{"dropped_items", int(header.ActiveItems), census["dropped_items"]},
	} {
		if scalar.got != scalar.want {
			t.Fatalf("%s = %d, want the census's %d", scalar.key, scalar.got, scalar.want)
		}
	}

	// and the monster block holds one record per active monster
	if got := len(span.MonsterRecords); got != int(header.ActiveMonsters) {
		t.Fatalf("decoded %d monster records, want the header's %d", got, header.ActiveMonsters)
	}

	// and the floor block holds one record per active item
	if got := len(span.DroppedItems.Records); got != int(header.ActiveItems) {
		t.Fatalf("decoded %d dropped-item records, want the header's %d", got, header.ActiveItems)
	}

	// and the kill table sums to the census's total
	if got, want := sumKills(span.KillCounts), census["total_kills"]; got != want {
		t.Fatalf("kill table sums to %d, want the census's %d", got, want)
	}

	// and the hero's own words are the item census's
	assertHeroCensus(t, span)
}

// TestReadGameSpanRejectsATownStream pins the one layout this walk does not
// describe: a town stream carries no monster block and no dungeon grids
// (loadsave.cpp:2845, :2885), so the decoder refuses it instead of mis-slicing.
func TestReadGameSpanRejectsATownStream(t *testing.T) {
	// given the reference stream with its level type forced to DTYPE_TOWN
	// (the header is big-endian; offset 16 is LevelType)
	town := append([]byte(nil), readReferenceEntry(t)...)
	binary.BigEndian.PutUint32(town[headerLevelTypeOffset():], 0)

	if got := int(binary.BigEndian.Uint32(town[headerLevelTypeOffset():])); got != 0 {
		t.Fatalf("probe header level type = %d, want 0", got)
	}

	// when it is decoded
	_, err := gamesave.ReadGameSpan(town, referenceMode)

	// then the town layout is refused
	if err == nil {
		t.Fatal("a town stream decoded as a dungeon stream")
	}
}

// TestReadGameSpanRejectsATruncatedStream pins the length guards: a stream cut
// short of a block it claims reports an error instead of reading zeros.
func TestReadGameSpanRejectsATruncatedStream(t *testing.T) {
	// given the reference stream cut to its header plus a few bytes
	entry := readReferenceEntry(t)

	// when it is decoded
	_, err := gamesave.ReadGameSpan(entry[:persist.GameHeaderSize+16], referenceMode)

	// then the short stream is reported
	if err == nil {
		t.Fatal("a truncated stream decoded without an error")
	}
}

// TestSourceLoadedServesTheThreeLayers pins the LoadSource projection: the world
// half, the monster set and the floor, plus the hero entity the export reads.
func TestSourceLoadedServesTheThreeLayers(t *testing.T) {
	// given the committed reference stream
	source := readReferenceSource(t)

	// when the source is asked for the session value
	loaded, ok := source.Loaded()

	// then it serves the census's sets
	if !ok {
		t.Fatal("the reference source could not project its own stream")
	}

	if got, want := len(loaded.Monsters.Monsters), int(source.Span().Header.ActiveMonsters); got != want {
		t.Fatalf("monster set holds %d, want the header's %d", got, want)
	}

	if got, want := len(loaded.Floor.Items), int(source.Span().Header.ActiveItems); got != want {
		t.Fatalf("floor holds %d, want the header's %d", got, want)
	}

	// and the world half carries the save's level and hero tile
	if loaded.World.Level != int(source.Span().Header.CurrLevel) {
		t.Fatalf("loaded level = %d, want the header's %d", loaded.World.Level, source.Span().Header.CurrLevel)
	}

	if loaded.World.HeroTile != spanHeroTile(source.Span()) {
		t.Fatalf("loaded hero tile = %v, want the block's %v", loaded.World.HeroTile, spanHeroTile(source.Span()))
	}

	// and the hero entity is the block's
	if loaded.Hero == nil || loaded.Hero.Gold != source.Span().Player.Gold {
		t.Fatalf("loaded hero = %v, want the block's gold %d", loaded.Hero, source.Span().Player.Gold)
	}
}

// TestSourceLoadedCarriesTheSaveLightGrids pins the two grids the vision wave
// deferred: the reference stream's dPreLight image and its AutomapView reach the
// world state a hydrate writes, and dLight is the load's RECOMPUTE — dPreLight
// with the hero's light cone painted (loadsave.cpp:2650-2652, painted by
// ProcessLightList at :2674) — which for this save reproduces the stream's own
// dLight bytes exactly (the save carries no second light that paints a cell;
// recorded in the wave log).
func TestSourceLoadedCarriesTheSaveLightGrids(t *testing.T) {
	// given the committed reference stream
	source := readReferenceSource(t)
	span := source.Span()

	// and its decoded session value
	loaded, ok := source.Loaded()
	if !ok {
		t.Fatal("the reference source could not project its own stream")
	}

	// when a fresh world state hydrates from it
	state := world.NewState()
	if !state.RestoreLoadedState(loaded.World) {
		t.Fatal("the hydrate refused the decoded reference save")
	}

	// then the light and automap grids are the stream's, and dLight its recompute
	assertSaveCarriesLightGrids(t, span)
	assertRestoredPreLights(t, state.Lights(), span.PreLights)
	assertRestoredAutomapView(t, state, span.AutomapView)
	assertRecomputedDLight(t, state.Lights(), span.DLight)
}

// TestSourceLoadedIsDeterministic pins the purity contract: two projections of
// the same bytes are equal.
func TestSourceLoadedIsDeterministic(t *testing.T) {
	// given one source over the committed stream
	source := readReferenceSource(t)

	// when it is asked twice
	first, firstOK := source.Loaded()
	second, secondOK := source.Loaded()

	// then both answers agree
	if !firstOK || !secondOK {
		t.Fatalf("the source refused its own stream: first %v, second %v", firstOK, secondOK)
	}

	assertSameProjection(t, first, second)
}

// assertSameProjection compares two projections of one stream field by field.
func assertSameProjection(t *testing.T, first, second session.Loaded) {
	t.Helper()

	if first.World.Level != second.World.Level || first.World.HeroTile != second.World.HeroTile {
		t.Fatal("two projections of the same bytes disagree about the world half")
	}

	if first.World.LevelSeed != second.World.LevelSeed {
		t.Fatal("two projections of the same bytes disagree about the level seed")
	}

	if len(first.Monsters.Monsters) != len(second.Monsters.Monsters) {
		t.Fatal("two projections of the same bytes disagree about the monster count")
	}

	if first.Monsters.Monsters[0].RndItemSeed != second.Monsters.Monsters[0].RndItemSeed {
		t.Fatal("two projections of the same bytes disagree about the monsters")
	}

	if *first.Hero != *second.Hero {
		t.Fatal("two projections of the same bytes disagree about the hero")
	}
}

// readReferenceSpan decodes the committed reference stream.
func readReferenceSpan(t *testing.T) gamesave.GameSpan {
	t.Helper()

	span, err := gamesave.ReadGameSpan(readReferenceEntry(t), referenceMode)
	if err != nil {
		t.Fatalf("gamesave.ReadGameSpan: %v", err)
	}

	return span
}

// readReferenceSource decodes the committed reference stream into a source.
func readReferenceSource(t *testing.T) gamesave.Source {
	t.Helper()

	source, err := gamesave.NewSource(readReferenceEntry(t), referenceMode)
	if err != nil {
		t.Fatalf("gamesave.NewSource: %v", err)
	}

	return source
}

// readReferenceEntry reads the committed archive's game entry.
func readReferenceEntry(t *testing.T) []byte {
	t.Helper()

	dump, err := os.ReadFile(referenceSaveDump)
	if err != nil {
		t.Fatalf("read committed reference dump: %v", err)
	}

	raw, err := testsupport.DecodeXXD(dump)
	if err != nil {
		t.Fatalf("decode committed reference dump: %v", err)
	}

	path := filepath.Join(t.TempDir(), "reference_single_0.sv")
	if err := os.WriteFile(path, raw, 0o600); err != nil {
		t.Fatalf("write reference archive: %v", err)
	}

	entry, err := persist.ReadArchiveEntry(persist.LegacySVStore{Path: path, Mode: referenceMode}, persist.GameEntryName)
	if err != nil {
		t.Fatalf("read reference game entry: %v", err)
	}

	return entry
}

// spanHeroTile is where the block says the hero stands.
func spanHeroTile(span gamesave.GameSpan) world.Tile {
	return world.Tile{X: span.Player.Position.Tile.X, Y: span.Player.Position.Tile.Y}
}

// sumKills totals MonsterKillCounts.
func sumKills(counts []int32) int {
	total := 0
	for _, count := range counts {
		total += int(count)
	}

	return total
}

// assertHeroCensus pins the hero's load-state words against the item census.
func assertHeroCensus(t *testing.T, span gamesave.GameSpan) {
	t.Helper()

	census := readCensus(t, itemsPath, censusPlayerGame)

	for _, scalar := range []struct {
		key  string
		got  int
		want int
	}{
		{"_pGold", span.Player.Gold, census["_pGold"]},
		{"Level", int(span.Player.Level), census["Level"]},
		{"_pExperience", int(span.Player.Experience), census["_pExperience"]},
		{"_pNumInv", span.Player.NumInv, census["_pNumInv"]},
	} {
		if scalar.want == 0 && scalar.key != "_pGold" {
			continue
		}

		if scalar.got != scalar.want {
			t.Fatalf("%s = %d, want the census's %d", scalar.key, scalar.got, scalar.want)
		}
	}
}

// headerLevelTypeOffset is the byte offset of the header's dungeon_type in the
// encoded image: magic 4, setlevel 1, setlvl 4, currlevel 4 (loadsave.cpp:2765-2790,
// GameHeader.Encode's own order).
func headerLevelTypeOffset() int {
	return 4 + 1 + 4 + 4
}

// parseCensusLine splits one line into its kind, block, key and value columns. A
// three-column line has no block column, so its block is empty and its key is the
// second column.
func parseCensusLine(t *testing.T, line string) censusRow {
	t.Helper()

	columns := strings.Split(line, "\t")
	if len(columns) < 3 {
		t.Fatalf("census row %q is not <kind>/<key>/<value...>", line)
	}

	if len(columns) == 3 {
		return censusRow{kind: columns[0], key: columns[1], values: columns[2:]}
	}

	return censusRow{kind: columns[0], block: columns[1], key: columns[2], values: columns[3:]}
}

// readCensus parses the committed TSV into the rows whose kind and block columns
// spell the selector, keyed by the row's field name. A scalar row's value is its
// last column; a row whose last columns are not a single integer is kept with no
// scalar (the item rows are images, not numbers).
func readCensus(t *testing.T, path string, selector censusSelector) map[string]int {
	t.Helper()

	body, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read census %s: %v", path, err)
	}

	parsed := parseCensusRows(t, string(body))
	rows, found := censusScalars(parsed, selector)

	if found == 0 {
		t.Fatalf("census %s holds no row matching %+v", path, selector)
	}

	return rows
}

// censusScalars keeps the selector's scalar rows, keyed by field name, and reports
// how many rows of the selector the file held at all.
func censusScalars(parsed []censusRow, selector censusSelector) (map[string]int, int) {
	rows := make(map[string]int)
	found := 0

	for _, row := range parsed {
		if row.kind != selector.kind || (selector.block != "" && row.block != selector.block) {
			continue
		}

		found++

		value, err := strconv.Atoi(row.values[0])
		if err != nil {
			continue
		}

		rows[row.key] = value
	}

	return rows, found
}

// parseCensusRows parses a census TSV's data lines.
func parseCensusRows(t *testing.T, body string) []censusRow {
	t.Helper()

	rows := make([]censusRow, 0, len(strings.Split(body, "\n")))

	for _, line := range strings.Split(body, "\n") {
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		columns := strings.Split(line, "\t")
		if len(columns) < 3 {
			t.Fatalf("census row %q is not <kind>/<key>/<value...>", line)
		}

		rows = append(rows, parseCensusLine(t, line))
	}

	return rows
}

// assertSaveCarriesLightGrids pins the span's two decoded grid widths.
func assertSaveCarriesLightGrids(t *testing.T, span gamesave.GameSpan) {
	t.Helper()

	if got, want := len(span.PreLights), world.SizeX*world.SizeY; got != want {
		t.Fatalf("span dPreLight is %d cells, want %d", got, want)
	}

	if got, want := len(span.AutomapView), world.AutomapWidth*world.AutomapHeight; got != want {
		t.Fatalf("span AutomapView is %d cells, want %d", got, want)
	}
}

// assertRestoredPreLights pins the hydrated dPreLight against the stream's own
// row-outer image.
func assertRestoredPreLights(t *testing.T, lights *world.Lights, preLights []uint8) {
	t.Helper()

	for y := range world.SizeY {
		for x := range world.SizeX {
			if got, want := lights.Pre[x][y], preLights[y*world.SizeX+x]; got != want {
				t.Fatalf("dPreLight(%d,%d) = %d, want the save's %d", x, y, got, want)
			}
		}
	}
}

// assertRestoredAutomapView pins the hydrated explored map against the stream's
// image, with MAP_EXP_OLD rewritten to MAP_EXP_SELF (loadsave.cpp:2645).
func assertRestoredAutomapView(t *testing.T, state *world.State, automap []uint8) {
	t.Helper()

	for y := range world.AutomapHeight {
		for x := range world.AutomapWidth {
			want := loadedAutomapByte(automap[y*world.AutomapWidth+x])
			if got := state.AutomapView(x, y); got != want {
				t.Fatalf("AutomapView(%d,%d) = %d, want the save's %d", x, y, got, want)
			}
		}
	}
}

// loadedAutomapByte rewrites the vanilla MAP_EXP_OLD mark to MAP_EXP_SELF
// (loadsave.cpp:2645).
func loadedAutomapByte(saved uint8) uint8 {
	if saved == uint8(light.ExpOld) {
		return uint8(light.ExpSelf)
	}

	return saved
}

// assertRecomputedDLight pins the hydrated dLight against the stream's own bytes:
// for this save the load's recompute (dPreLight plus the hero's cone) IS the
// stream's image.
func assertRecomputedDLight(t *testing.T, lights *world.Lights, dLight []uint8) {
	t.Helper()

	for y := range world.SizeY {
		for x := range world.SizeX {
			if got, want := lights.Current[x][y], dLight[y*world.SizeX+x]; got != want {
				t.Fatalf("dLight(%d,%d) = %d, want the load's recompute %d", x, y, got, want)
			}
		}
	}
}
