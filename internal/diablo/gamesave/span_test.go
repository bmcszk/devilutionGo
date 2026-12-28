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
	"github.com/bmcszk/devilutionGo/internal/engine"
	"github.com/bmcszk/devilutionGo/internal/game/entities"
	"github.com/bmcszk/devilutionGo/internal/game/session"
	"github.com/bmcszk/devilutionGo/internal/game/testsupport"
	"github.com/bmcszk/devilutionGo/internal/game/world"
	"github.com/bmcszk/devilutionGo/internal/light"
	"github.com/bmcszk/devilutionGo/internal/persist"
)

const (
	// referenceSaveDump is the committed reference archive, as an xxd dump.
	referenceSaveDump = "../../persist/testdata/demo_0_reference_spawn_0.sv.hex"
	// bootSaveDump is the PRE-demo save the timedemo boots from.
	bootSaveDump = "../../persist/testdata/demo_0_boot_spawn_0.sv.hex"
	// censusPath is the census the fixture pipeline measured from that archive.
	censusPath = "../../testdata/demo/demo_0.reference_census.tsv"
	// itemsPath is the item/quest census of the same archive.
	itemsPath = "../../testdata/demo/demo_0.reference_items.tsv"

	bootLiveMonsters      = 118
	bootKills             = 0
	referenceLiveMonsters = 88
	referenceKills        = 31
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

// TestReadGameSpanDecodesTheObjectBlock pins the object block layout: the
// ActiveObjects/AvailableObjects tables and the SaveObject records.
func TestReadGameSpanDecodesTheObjectBlock(t *testing.T) {
	// given the committed boot game stream
	entry := readEntryOfDump(t, bootSaveDump)

	// when the span is decoded
	boot, err := gamesave.ReadGameSpan(entry, referenceMode)
	if err != nil {
		t.Fatalf("ReadGameSpan: %v", err)
	}

	// then the object block carries one record per active object and the fixed tables
	if got, want := len(boot.ObjectRecords), int(boot.Header.ActiveObjects); got != want {
		t.Fatalf("boot object records = %d, want the header's %d", got, want)
	}
	if len(boot.ActiveObjectIDs) != persist.MaxObjects || len(boot.AvailableObjectIDs) != persist.MaxObjects {
		t.Fatalf("object id tables = %d/%d, want %d each",
			len(boot.ActiveObjectIDs), len(boot.AvailableObjectIDs), persist.MaxObjects)
	}
	if boot.ActiveObjectIDs[0] != 0 || boot.ActiveObjectIDs[1] != 126 {
		t.Fatalf("boot active object ids lead = %d,%d, want 0,126",
			boot.ActiveObjectIDs[0], boot.ActiveObjectIDs[1])
	}
}

// TestReadGameSpanDecodesTheObjectRecord pins one slot's decoded fields across
// the boot and operated reference streams.
func TestReadGameSpanDecodesTheObjectRecord(t *testing.T) {
	// given the committed boot and reference game streams
	bootEntry := readEntryOfDump(t, bootSaveDump)
	refEntry := readReferenceEntry(t)

	// when both spans are decoded
	boot, err := gamesave.ReadGameSpan(bootEntry, referenceMode)
	if err != nil {
		t.Fatalf("boot ReadGameSpan: %v", err)
	}
	ref, err := gamesave.ReadGameSpan(refEntry, referenceMode)
	if err != nil {
		t.Fatalf("reference ReadGameSpan: %v", err)
	}

	// then the record for slot 126 is the save's sarcophagus and its reference operated state
	assertSarcophagusRecord(t, boot.ObjectRecords[1])
	assertOperatedRecord(t, ref.ObjectRecords[1])
}

// TestSourceLoadedCarriesTheSaveObjectSlots pins the Loaded projection's object slots.
func TestSourceLoadedCarriesTheSaveObjectSlots(t *testing.T) {
	// given the committed reference stream
	source := readReferenceSource(t)

	// when the source projects its session value
	loaded, ok := source.Loaded()
	if !ok {
		t.Fatal("the reference source could not project its object block")
	}

	// then slot 126 carries the operated sarcophagus and the active list is the header's count
	if got, want := len(loaded.Objects.ActiveIDs), int(source.Span().Header.ActiveObjects); got != want {
		t.Fatalf("active object ids = %d, want the header's %d", got, want)
	}
	obj := loaded.Objects.Objects[126]
	if obj.Otype != 48 || obj.SelectionRegion != 0 || obj.AnimFrame != 5 || obj.AnimDelay != 3 {
		t.Fatalf("loaded slot 126 = %+v, want the operated sarcophagus", obj)
	}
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

// TestSourceLoadedCarriesTheSavesOwnMonsters pins the monster block against the save's own dMonster grid.
func TestSourceLoadedCarriesTheSavesOwnMonsters(t *testing.T) {
	cases := []struct {
		name string
		dump string
		live int
		// standing is true for a save that is a STANDING snapshot, whose every
		// positive cell names a monster on that cell; the reference save is
		// mid-walk, so its in-flight monsters stand off their own cells.
		standing bool
		kills    int
	}{
		{"the pre-demo boot save", bootSaveDump, bootLiveMonsters, true, bootKills},
		{"the reference save", referenceSaveDump, referenceLiveMonsters, false, referenceKills},
	}

	// when each committed save is decoded through the production source
	for _, tc := range cases {
		// then its monster block carries the save's own peers and its kill table
		t.Run(tc.name, func(t *testing.T) {
			if tc.standing {
				assertLoadedStandingMonsterBlock(t, tc.dump, tc.live, tc.kills)

				return
			}

			assertLoadedMonsterBlock(t, tc.dump, tc.live, tc.kills)
		})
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

// assertLoadedStandingMonsterBlock is assertLoadedMonsterBlock plus the grid
// cross-check a STANDING snapshot can answer: every positive dMonster cell names
// the monster standing on it.
func assertLoadedStandingMonsterBlock(t *testing.T, dump string, live, kills int) {
	t.Helper()

	loaded, span := assertLoadedMonsterBlock(t, dump, live, kills)

	assertCellsNameTheirMonsters(t, loaded.Monsters.Monsters, span.MonsterCells)
}

// assertLoadedMonsterBlock pins one save's monster block — the record count the
// header names, the measured live count and the kill table's total — and returns
// the projection with its span for a caller that also crosses the grids.
func assertLoadedMonsterBlock(t *testing.T, dump string, live, kills int) (session.Loaded, gamesave.GameSpan) {
	t.Helper()

	// given one committed save decoded through the production source
	source := readSourceOfDump(t, dump)
	span := source.Span()

	loaded, ok := source.Loaded()
	if !ok {
		t.Fatal("the source could not project its own stream")
	}

	// then the record count is the header's own
	if got := len(loaded.Monsters.Monsters); got != int(span.Header.ActiveMonsters) {
		t.Fatalf("monster set holds %d, want the header's %d", got, span.Header.ActiveMonsters)
	}

	// and the live count and the kill table are the save's measured ones
	if got := liveMonsters(loaded.Monsters.Monsters); got != live {
		t.Fatalf("the save carries %d live monsters, want the measured %d", got, live)
	}

	if got := sumKills(loaded.Monsters.KillCounts); got != kills {
		t.Fatalf("the kill table sums to %d, want the measured %d", got, kills)
	}

	return loaded, span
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

	return readEntryOfDump(t, referenceSaveDump)
}

// readSourceOfDump decodes one committed dump into the production source.
func readSourceOfDump(t *testing.T, dump string) gamesave.Source {
	t.Helper()

	source, err := gamesave.NewSource(readEntryOfDump(t, dump), referenceMode)
	if err != nil {
		t.Fatalf("gamesave.NewSource: %v", err)
	}

	return source
}

// readEntryOfDump stages one committed dump as an archive and reads its game entry.
func readEntryOfDump(t *testing.T, dump string) []byte {
	t.Helper()

	dumpBytes, err := os.ReadFile(dump)
	if err != nil {
		t.Fatalf("read committed dump %s: %v", dump, err)
	}

	raw, err := testsupport.DecodeXXD(dumpBytes)
	if err != nil {
		t.Fatalf("decode committed dump %s: %v", dump, err)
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

// liveMonsters counts the records that carry life.
func liveMonsters(monsters []entities.Monster) int {
	live := 0

	for i := range monsters {
		if monsters[i].HitPoints > 0 {
			live++
		}
	}

	return live
}

// assertCellsNameTheirMonsters pins that every positive dMonster cell names the monster standing on it.
func assertCellsNameTheirMonsters(t *testing.T, monsters []entities.Monster, cells []int32) {
	t.Helper()

	occupied := 0

	for cell, value := range cells {
		if value <= 0 {
			continue
		}

		occupied++

		assertCellNamesItsMonster(t, monsters, cell, int(value)-1)
	}

	if occupied == 0 {
		t.Fatal("the save's dMonster names no monster: the grid block decoded to nothing")
	}
}

// assertCellNamesItsMonster checks one occupied cell against its record's tile.
func assertCellNamesItsMonster(t *testing.T, monsters []entities.Monster, cell, id int) {
	t.Helper()

	if id >= len(monsters) {
		t.Fatalf("the save's dMonster cell %d names monster %d, past the block's %d", cell, id, len(monsters))
	}

	tile := monsters[id].Position.Tile
	if tile != (engine.Point{X: cell % world.SizeX, Y: cell / world.SizeX}) {
		t.Fatalf("the save's dMonster cell %d names monster %d standing at %v", cell, id, tile)
	}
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

func assertSarcophagusRecord(t *testing.T, got entities.Object) {
	t.Helper()
	if got.Otype != 48 || got.Position.X != 42 || got.Position.Y != 72 {
		t.Fatalf("boot slot 126 type/position = %+v, want sarcophagus at (42,72)", got)
	}
	if got.SelectionRegion != 3 || got.RndSeed != 96073384 || got.Var1 != 9 || got.Var2 != 5 || !got.SolidFlag {
		t.Fatalf("boot slot 126 state = %+v, want selection 3 rnd 96073384 var1 9 var2 5 solid", got)
	}
}

func assertOperatedRecord(t *testing.T, got entities.Object) {
	t.Helper()
	if got.SelectionRegion != 0 || got.AnimFrame != 5 || got.AnimDelay != 3 {
		t.Fatalf("reference slot 126 object = %+v, want selection 0 frame 5 delay 3", got)
	}
}
