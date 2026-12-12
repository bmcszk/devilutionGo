package integration_test

// The PRE-demo save upstream's timedemo boots from, decoded through the production
// span decoder. The census constants below are measured from the decoded stream:
// they are pins, so a change to them is a re-measurement, not an edit.

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/bmcszk/devilutionGo/internal/diablo/gamesave"
	"github.com/bmcszk/devilutionGo/internal/game/entities"
	"github.com/bmcszk/devilutionGo/internal/game/session"
	"github.com/bmcszk/devilutionGo/internal/game/testsupport"
	"github.com/bmcszk/devilutionGo/internal/game/world"
	"github.com/bmcszk/devilutionGo/internal/persist"
)

const (
	// The committed xxd dump of test/fixtures/timedemo/WarriorLevel1to2/spawn_0.sv
	// and the committed entry table of that archive.
	liveBootHexPath     = "../../internal/persist/testdata/demo_0_boot_spawn_0.sv.hex"
	liveBootEntriesPath = "../../internal/persist/testdata/demo_0_boot_spawn_0.entries.tsv"
	// The pinned upstream file's own size and digest, from the dump's provenance header.
	liveBootArchiveBytes  = 574799
	liveBootArchiveSHA256 = "7a16077788921e9866f8762b76133d68fb973ae9183a488d96f399aed051cd43"

	// The entry-name probe walks levels 0..16; the fixtures themselves carry 0..2.
	liveBootProbedLevels = 17
	// The probe catalogue: the fixed names plus one per probed level, prefix and kind.
	liveBootLevelNamesCapacity = 6 + 2*4*liveBootProbedLevels

	// PM_QUIT, the menu-quit stance the reference save's hero is in and the boot
	// save's hero must not be, or the tape plays a hero that never steps.
	pmQuit entities.Mode = 11
)

// The boot hero's measured census: a warrior at character level 1 with no
// experience, so the tape's own play is what carries it to level 2.
const (
	liveBootHeroLevel     = 1
	liveBootHeroExp       = 0
	liveBootHeroGold      = 100
	liveBootHeroPlrLevel  = 1
	liveBootHeroName      = "timedemo"
	liveBootHeroTileX     = 77
	liveBootHeroTileY     = 46
	liveBootMonsterCount  = 118
	liveBootFloorItems    = 11
	liveBootLevelSeed     = 1900345647
	liveBootPremiumCount  = 6
	liveBootPremiumLevel  = 1
	liveBootAutoMapScale  = 50
	liveBootAutomapActive = false
)

// The replay's own end state, measured through the chain this wave landed: the
// tape's clicks reach ONE monster over the boot save's level image (the reference
// hero reaches thirty-one), and that kill's award is 360 experience.
const (
	liveBootKills       = 1
	liveBootReplayedExp = 360
)

// liveBootCell is one occupied cell of a save grid: the value the grid stores
// (an id plus one, or a signed dMonster id) and the tile it occupies.
// Both grids are row-outer [y*SizeX+x], the save's own order
// (loadsave.cpp:2871-2888).
type liveBootCell struct {
	tile  world.Tile
	value int
}

// liveBootEntry is one row of the committed boot-archive table.
type liveBootEntry struct {
	name    string
	encoded int
	decoded int
}

// TestLiveBootFixtureIsThePreDemoSave is the fixture gate: the pinned bytes, the
// entry table, and a hero that is LIVE rather than in the reference's PM_QUIT stance.
func TestLiveBootFixtureIsThePreDemoSave(t *testing.T) {
	// given the committed boot dump
	raw := liveBootArchive(t)

	// when the game stream is decoded through the production import
	source := liveBootSource(t)

	loaded, ok := source.Loaded()
	if !ok {
		t.Fatal("the production import could not decode the boot save")
	}

	// then it is the pinned upstream file, byte for byte
	assertLiveBootBytes(t, raw)

	// and its entry table is the committed one, in both directions
	assertLiveBootEntries(t, raw)

	// and the hero is LIVE: the stand stance, not PM_QUIT
	assertLiveBootHeroStance(t, loaded.Hero)

	// and the measured census holds
	assertLiveBootHeroCensus(t, loaded.Hero)

	// and nothing is killed yet: the demo is what kills
	assertLiveBootWorldCensus(t, loaded)

	// and the stream's closing words are the pre-demo ones (the demo opens the automap)
	assertLiveBootStreamWords(t, source.Span())
}

// liveBootWorld hydrates the boot save into a world state: the session the
// level-image gates read.
func liveBootWorld(t *testing.T) *world.State {
	t.Helper()

	loaded, ok := liveBootSource(t).Loaded()
	if !ok {
		t.Fatal("the production import could not decode the boot save")
	}

	state := world.NewState()
	if !state.RestoreLoadedState(loaded.World) {
		t.Fatal("the hydrate refused the boot save's world image")
	}

	return state
}

// liveBootMonsterCells is the save's dMonster grid, occupied cells only
// (loadsave.cpp:2886-2888).
func liveBootMonsterCells(t *testing.T) []liveBootCell {
	t.Helper()

	cells := liveBootSource(t).Span().MonsterCells

	return occupiedCells("dMonster", len(cells), func(i int) int { return int(cells[i]) })
}

// liveBootItemCells is the save's dItem grid, occupied cells only
// (loadsave.cpp:2871-2874).
func liveBootItemCells(t *testing.T) []liveBootCell {
	t.Helper()

	cells := liveBootSource(t).Span().ItemCells

	return occupiedCells("dItem", len(cells), func(i int) int { return int(cells[i]) })
}

// occupiedCells collects the non-zero cells of one row-outer grid.
func occupiedCells(name string, count int, at func(index int) int) []liveBootCell {
	if count != world.SizeX*world.SizeY {
		panic("integration: " + name + " grid is not one level image")
	}

	cells := make([]liveBootCell, 0, count)

	for i := range count {
		if value := at(i); value != 0 {
			cells = append(cells, liveBootCell{tile: world.Tile{X: i % world.SizeX, Y: i / world.SizeX}, value: value})
		}
	}

	return cells
}

// liveBootSource decodes the boot archive's game stream into the import source the
// live-boot oracle hydrates from: the production span plus the level image the
// save's own seeds rebuild (liveBootImageSource).
func liveBootSource(t *testing.T) gamesave.Source {
	t.Helper()

	return liveBootImageSource(t)
}

// liveBootStreamEntry returns the boot archive's codec-decoded game entry.
func liveBootStreamEntry(t *testing.T) []byte {
	t.Helper()

	store := liveBootStore(t)

	entry, err := persist.ReadArchiveEntry(store, persist.GameEntryName)
	if err != nil {
		t.Fatalf("read boot game entry: %v", err)
	}

	return entry
}

func liveBootStore(t *testing.T) persist.LegacySVStore {
	t.Helper()

	path := filepath.Join(t.TempDir(), "boot_single_0.sv")
	if err := os.WriteFile(path, liveBootArchive(t), 0o600); err != nil {
		t.Fatalf("stage boot archive: %v", err)
	}

	return persist.LegacySVStore{Path: path, Mode: referenceMode}
}

func liveBootArchive(t *testing.T) []byte {
	t.Helper()

	dump, err := os.ReadFile(liveBootHexPath)
	if err != nil {
		t.Fatalf("read committed boot dump: %v", err)
	}

	raw, err := testsupport.DecodeXXD(dump)
	if err != nil {
		t.Fatalf("decode committed boot dump: %v", err)
	}

	return raw
}

func assertLiveBootBytes(t *testing.T, raw []byte) {
	t.Helper()

	if len(raw) != liveBootArchiveBytes {
		t.Fatalf("boot archive = %d bytes, want the pinned %d", len(raw), liveBootArchiveBytes)
	}

	sum := sha256.Sum256(raw)
	if got := hex.EncodeToString(sum[:]); got != liveBootArchiveSHA256 {
		t.Fatalf("boot archive sha256 = %s, want the pinned %s", got, liveBootArchiveSHA256)
	}
}

// assertLiveBootEntries pins every committed row and refuses an unrecorded entry.
func assertLiveBootEntries(t *testing.T, raw []byte) {
	t.Helper()

	store := persist.LegacySVStore{Path: stageLiveBoot(t, raw), Mode: referenceMode}
	want := readLiveBootEntries(t)

	for _, entry := range want {
		assertLiveBootEntrySize(t, store, entry)
	}

	assertNoUnrecordedLiveBootEntry(t, store, want)
}

func assertLiveBootEntrySize(t *testing.T, store persist.LegacySVStore, want liveBootEntry) {
	t.Helper()

	encoded, err := store.ReadEntry(want.name)
	if err != nil {
		t.Fatalf("read boot entry %q: %v", want.name, err)
	}

	if len(encoded) != want.encoded {
		t.Fatalf("boot entry %q encoded = %d bytes, want %d", want.name, len(encoded), want.encoded)
	}

	decoded, err := persist.ReadArchiveEntry(store, want.name)
	if err != nil {
		t.Fatalf("decode boot entry %q: %v", want.name, err)
	}

	if len(decoded) != want.decoded {
		t.Fatalf("boot entry %q decoded = %d bytes, want %d", want.name, len(decoded), want.decoded)
	}
}

// assertNoUnrecordedLiveBootEntry fails on an entry the table does not record: the
// archive has no (listfile), so every name upstream's writers can emit is probed.
func assertNoUnrecordedLiveBootEntry(t *testing.T, store persist.LegacySVStore, want []liveBootEntry) {
	t.Helper()

	recorded := make(map[string]struct{}, len(want))
	for _, entry := range want {
		recorded[entry.name] = struct{}{}
	}

	for _, name := range liveBootCandidateNames() {
		if _, ok := recorded[name]; ok {
			continue
		}

		if _, err := store.ReadEntry(name); err == nil {
			t.Fatalf("boot archive carries the unrecorded entry %q: measure and commit its row", name)
		}
	}
}

func liveBootCandidateNames() []string {
	names := make([]string, 0, liveBootLevelNamesCapacity)
	names = append(names,
		persist.HeroEntryName, persist.GameEntryName, persist.AdditionalMissilesEntryName,
		persist.HotkeysEntryName, persist.HeroItemsEntryName, persist.LevelSeedsEntryName)

	for _, prefix := range []string{"perm", "temp"} {
		for _, kind := range []string{"l", "t", "h", "d"} {
			for level := range liveBootProbedLevels {
				names = append(names, prefix+kind+leftPad2(level))
			}
		}
	}

	return names
}

func leftPad2(n int) string {
	if n < 10 {
		return "0" + strconv.Itoa(n)
	}

	return strconv.Itoa(n)
}

func stageLiveBoot(t *testing.T, raw []byte) string {
	t.Helper()

	path := filepath.Join(t.TempDir(), "boot_single_0.sv")
	if err := os.WriteFile(path, raw, 0o600); err != nil {
		t.Fatalf("stage boot archive: %v", err)
	}

	return path
}

func readLiveBootEntries(t *testing.T) []liveBootEntry {
	t.Helper()

	data, err := os.ReadFile(liveBootEntriesPath)
	if err != nil {
		t.Fatalf("read committed boot entry table: %v", err)
	}

	var entries []liveBootEntry

	for i, line := range strings.Split(string(data), "\n") {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}

		entries = append(entries, parseLiveBootEntry(t, i+1, trimmed))
	}

	if len(entries) == 0 {
		t.Fatal("the committed boot entry table is empty")
	}

	return entries
}

func parseLiveBootEntry(t *testing.T, lineNo int, line string) liveBootEntry {
	t.Helper()

	fields := strings.Split(line, "\t")
	if len(fields) != 3 {
		t.Fatalf("boot entry table line %d: %d fields, want 3: %q", lineNo, len(fields), line)
	}

	encoded, err := strconv.Atoi(fields[1])
	if err != nil {
		t.Fatalf("boot entry table line %d: encoded size: %v", lineNo, err)
	}

	decoded, err := strconv.Atoi(fields[2])
	if err != nil {
		t.Fatalf("boot entry table line %d: decoded size: %v", lineNo, err)
	}

	return liveBootEntry{name: fields[0], encoded: encoded, decoded: decoded}
}

// assertLiveBootHeroStance pins the live stance: ENTRY_LOAD's InitPlayer skip does
// not reach this hero, so it is armed and standing, never the menu-quit stance.
func assertLiveBootHeroStance(t *testing.T, hero *entities.Player) {
	t.Helper()

	if hero == nil {
		t.Fatal("the boot save carries no hero entity")
	}

	if hero.Mode == pmQuit {
		t.Fatalf("the boot hero is in PM_QUIT (%d): that is the reference's stance, the tape could not move it", hero.Mode)
	}

	if hero.Mode != entities.ModeStand {
		t.Fatalf("the boot hero's mode = %d, want PM_STAND (%d): the save parks it standing",
			hero.Mode, entities.ModeStand)
	}

	if hero.DestAction != -1 {
		t.Fatalf("the boot hero's DestAction = %d, want ACTION_NONE (-1)", hero.DestAction)
	}
}

func assertLiveBootHeroCensus(t *testing.T, hero *entities.Player) {
	t.Helper()

	measured := []struct {
		name string
		got  int
		want int
	}{
		{"character level", int(hero.Level), liveBootHeroLevel},
		{"experience", int(hero.Experience), liveBootHeroExp},
		{"gold", hero.Gold, liveBootHeroGold},
		{"dungeon level", int(hero.PlrLevel), liveBootHeroPlrLevel},
		{"tile x", hero.Position.Tile.X, liveBootHeroTileX},
		{"tile y", hero.Position.Tile.Y, liveBootHeroTileY},
	}

	for _, fact := range measured {
		if fact.got != fact.want {
			t.Fatalf("the boot hero's %s = %d, want the measured %d", fact.name, fact.got, fact.want)
		}
	}

	if name := string(hero.Name[:]); !strings.HasPrefix(name, liveBootHeroName) {
		t.Fatalf("the boot hero's name = %q, want the fixture's %q", name, liveBootHeroName)
	}
}

// assertLiveBootWorldCensus pins the save's starting point: every kill the reference
// counts is a kill the tape still has to make.
func assertLiveBootWorldCensus(t *testing.T, loaded session.Loaded) {
	t.Helper()

	if got := len(loaded.Monsters.Monsters); got != liveBootMonsterCount {
		t.Fatalf("the boot save's monster count = %d, want the measured %d", got, liveBootMonsterCount)
	}

	if got := len(loaded.Floor.Items); got != liveBootFloorItems {
		t.Fatalf("the boot save's floor items = %d, want the measured %d", got, liveBootFloorItems)
	}

	if killed := oracleKillTotal(loaded.Monsters.KillCounts); killed != 0 {
		t.Fatalf("the boot save's monster-kill total = %d, want 0: the demo is what kills", killed)
	}

	if got := int(loaded.World.LevelSeed); got != liveBootLevelSeed {
		t.Fatalf("the boot save's level seed = %d, want the measured %d", got, liveBootLevelSeed)
	}
}

// assertLiveBootStreamWords pins the closing words: automap off here, on in the
// reference, which is one measured proof the tape moves the save.
func assertLiveBootStreamWords(t *testing.T, span gamesave.GameSpan) {
	t.Helper()

	measured := []struct {
		name string
		got  int
		want int
	}{
		{"PremiumCount", int(span.PremiumCount), liveBootPremiumCount},
		{"PremiumLevel", int(span.PremiumLevel), liveBootPremiumLevel},
		{"AutoMapScale", int(span.AutoMapScale), liveBootAutoMapScale},
	}

	for _, word := range measured {
		if word.got != word.want {
			t.Fatalf("the boot stream's %s = %d, want the measured %d", word.name, word.got, word.want)
		}
	}

	if span.AutomapActive != liveBootAutomapActive {
		t.Fatalf("the boot stream's AutomapActive = %v, want the measured %v",
			span.AutomapActive, liveBootAutomapActive)
	}
}
