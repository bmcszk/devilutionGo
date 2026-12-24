package levels_test

import (
	"encoding/binary"
	"encoding/csv"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/bmcszk/devilutionGo/internal/diablo/gamedata/monstdat"
	"github.com/bmcszk/devilutionGo/internal/diablo/gamedata/objdat"
	"github.com/bmcszk/devilutionGo/internal/diablo/gamesave"
	diabloitems "github.com/bmcszk/devilutionGo/internal/diablo/items"
	"github.com/bmcszk/devilutionGo/internal/diablo/levels"
	"github.com/bmcszk/devilutionGo/internal/game/entities"
	gameitems "github.com/bmcszk/devilutionGo/internal/game/items"
	"github.com/bmcszk/devilutionGo/internal/game/kernel"
	"github.com/bmcszk/devilutionGo/internal/game/session"
	"github.com/bmcszk/devilutionGo/internal/game/testsupport"
	"github.com/bmcszk/devilutionGo/internal/game/world"
	"github.com/bmcszk/devilutionGo/internal/persist"
	"github.com/bmcszk/devilutionGo/internal/render"
)

const (
	bootDumpPath   = "../../persist/testdata/demo_0_boot_spawn_0.sv.hex"
	gamedataDir    = "../../testdata/gamedata"
	l1MegaTilePath = "../../testdata/drlg/assets/l1.til.csv"
	l1SOLPath      = "../../testdata/render/tiles/sol/l1.sol.hex"
)

func TestLoadReplayMatchesTheBootSave(t *testing.T) {
	// given the committed PRE-demo boot save and its decoded tables
	source := bootSource(t)
	loaded, ok := source.Loaded()
	if !ok {
		t.Fatal("boot save did not decode")
	}
	req := loadReplayRequest(t, source, loaded, loadReplayTables(t))

	// when the upstream load consumer chain replays from the save's dungeon seed
	streams := kernel.NewStreams(0xdeadbeef)
	result, err := levels.ReplayLoad(req, streams)
	if err != nil {
		t.Fatalf("ReplayLoad: %v", err)
	}

	// then every generated monster and item matches the save and is deterministic
	assertNoSkippedReplay(t, result)
	assertReplayThemes(t, result.Themes)
	assertReplayMonsters(t, result.Monsters, loaded.Monsters.Monsters)
	assertReplayItems(t, result.Items, loaded.Floor)
	assertReplayDeterministic(t, req, result.EndState)
	if result.EndState != 0x6fa244cc {
		t.Fatalf("EndState = %#x, want the measured 0x6fa244cc", result.EndState)
	}
}

func loadReplayRequest(
	t *testing.T,
	source gamesave.Source,
	loaded session.Loaded,
	tables levels.LoadReplayTables,
) levels.LoadReplayRequest {
	t.Helper()
	_ = source
	return levels.LoadReplayRequest{
		Level: loaded.World.Level, LevelType: loaded.World.LevelType,
		Seed:   source.Span().DungeonSeeds[loaded.World.Level],
		Layout: loaded.World.Lay, Tables: tables, Spawn: true,
	}
}

func assertNoSkippedReplay(t *testing.T, result levels.LoadReplayResult) {
	t.Helper()
	if len(result.Skipped) != 0 {
		t.Fatalf("replay skipped: %v", result.Skipped)
	}
}

func assertReplayThemes(t *testing.T, themes []levels.LoadReplayTheme) {
	t.Helper()
	want := []levels.LoadReplayTheme{
		{TTVal: 2, TType: 0},
		{TTVal: 8, TType: 3},
		{TTVal: 15, TType: 5},
		{TTVal: 17, TType: 5},
		{TTVal: 18, TType: 4},
	}
	if len(themes) != len(want) {
		t.Fatalf("themes = %v, want %v", themes, want)
	}
	for i := range want {
		if themes[i] != want[i] {
			t.Fatalf("theme %d = %v, want %v", i, themes[i], want[i])
		}
	}
}

func assertReplayMonsters(t *testing.T, got []levels.LoadReplayMonster, want []entities.Monster) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("generated %d monsters, save has %d", len(got), len(want))
	}
	for i := range want {
		assertReplayMonster(t, i, got[i], want[i])
	}
}

func assertReplayMonster(t *testing.T, i int, got levels.LoadReplayMonster, want entities.Monster) {
	t.Helper()
	if got.TypeIndex != int(want.LevelType) || got.MaxHitPoints != want.MaxHitPoints ||
		got.RndItemSeed != want.RndItemSeed {
		t.Fatalf("monster %d = (type %d hp %d seed %08x), save = (type %d hp %d seed %08x)",
			i, got.TypeIndex, got.MaxHitPoints, got.RndItemSeed,
			want.LevelType, want.MaxHitPoints, want.RndItemSeed)
	}
}

func assertReplayItems(t *testing.T, got []levels.LoadReplayItem, want gameitems.LoadedFloor) {
	t.Helper()
	if len(got) != len(want.Items) {
		t.Fatalf("generated %d items, save has %d", len(got), len(want.Items))
	}
	for i := range want.Items {
		assertReplayItem(t, i, got[i], want.Items[i], want.Tiles[i])
	}
}

func assertReplayItem(t *testing.T, i int, got levels.LoadReplayItem, want entities.Item, tile world.Tile) {
	t.Helper()
	if got.Seed != want.Seed || got.IDidx != int(want.IDidx) ||
		got.X != tile.X || got.Y != tile.Y || got.CreateInfo != int(want.CreateInfo) {
		t.Fatalf("item %d = (seed %08x idx %d pos {%d,%d} create %#x), save = (seed %08x idx %d pos {%d,%d} create %#x)",
			i, got.Seed, got.IDidx, got.X, got.Y, got.CreateInfo,
			want.Seed, want.IDidx, tile.X, tile.Y, want.CreateInfo)
	}
}

func assertReplayDeterministic(t *testing.T, req levels.LoadReplayRequest, endState uint32) {
	t.Helper()
	probe := kernel.NewStreams(0xdeadbeef)
	second, err := levels.ReplayLoad(req, probe)
	if err != nil {
		t.Fatalf("second ReplayLoad: %v", err)
	}
	if second.EndState != endState {
		t.Fatalf("EndState = %#x then %#x", endState, second.EndState)
	}
}

func bootSource(t *testing.T) gamesave.Source {
	t.Helper()
	raw, err := os.ReadFile(bootDumpPath)
	if err != nil {
		t.Fatalf("read boot dump: %v", err)
	}
	raw, err = testsupport.DecodeXXD(raw)
	if err != nil {
		t.Fatalf("decode boot dump: %v", err)
	}
	mode := persist.GameMode{Spawn: true}
	store := persist.LegacySVStore{Path: writeBootArchive(t, raw), Mode: mode}
	entry, err := persist.ReadArchiveEntry(store, persist.GameEntryName)
	if err != nil {
		t.Fatalf("read game entry: %v", err)
	}
	seedEntry, err := persist.ReadArchiveEntry(store, persist.LevelSeedsEntryName)
	if err != nil {
		t.Fatalf("read levelseeds: %v", err)
	}
	seeds, err := persist.DecodeLevelSeeds(seedEntry, mode)
	if err != nil {
		t.Fatalf("decode levelseeds: %v", err)
	}
	source, err := gamesave.NewImageSource(entry, mode, seeds, levels.Quests{}, loadBootAssets(t))
	if err != nil {
		t.Fatalf("NewImageSource: %v", err)
	}
	return source
}

func writeBootArchive(t *testing.T, raw []byte) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "boot_single_0.sv")
	if err := os.WriteFile(path, raw, 0o600); err != nil {
		t.Fatalf("write boot archive: %v", err)
	}
	return path
}

func loadBootAssets(t *testing.T) gamesave.LevelAssets {
	t.Helper()
	records := readCSV(t, l1MegaTilePath)
	count, err := strconv.Atoi(records[0][0])
	if err != nil {
		t.Fatalf("mega tile count: %v", err)
	}
	out := make([]byte, 0, count*8)
	for _, field := range records[1] {
		micro, err := strconv.ParseUint(field, 10, 16)
		if err != nil {
			t.Fatalf("micro id %q: %v", field, err)
		}
		out = binary.LittleEndian.AppendUint16(out, uint16(micro))
	}
	return gamesave.LevelAssets{MegaTiles: out, SOL: loadBootSOL(t)}
}

func loadBootSOL(t *testing.T) []byte {
	t.Helper()
	dump, err := os.ReadFile(l1SOLPath)
	if err != nil {
		t.Fatalf("read sol: %v", err)
	}
	sol, err := testsupport.DecodeXXD(dump)
	if err != nil {
		t.Fatalf("decode sol: %v", err)
	}
	values, err := render.LoadSOLData(sol)
	if err != nil {
		t.Fatalf("LoadSOLData: %v", err)
	}
	patched := render.ApplySOLHandPatches(values, render.LevelCathedral)
	out := make([]byte, render.MaxTiles)
	for i, entry := range patched {
		out[i] = byte(entry)
	}
	return out
}

func readCSV(t *testing.T, path string) [][]string {
	t.Helper()
	body, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	reader := csv.NewReader(strings.NewReader(string(body)))
	reader.FieldsPerRecord = -1
	rows, err := reader.ReadAll()
	if err != nil {
		t.Fatalf("parse %s: %v", path, err)
	}
	return rows
}

func readFixture(t *testing.T, dir, name string) []byte {
	t.Helper()
	body, err := os.ReadFile(filepath.Join(gamedataDir, dir, name))
	if err != nil {
		t.Fatalf("read %s/%s: %v", dir, name, err)
	}
	return body
}

func loadReplayTables(t *testing.T) levels.LoadReplayTables {
	t.Helper()
	rows, err := monstdat.ParseMonstdat(readFixture(t, "monstdat", "monstdat.tsv"))
	if err != nil {
		t.Fatalf("ParseMonstdat: %v", err)
	}
	objects, err := objdat.ParseObjdat(readFixture(t, "objdat", "objdat.tsv"))
	if err != nil {
		t.Fatalf("ParseObjdat: %v", err)
	}
	corpus, err := diabloitems.LoadCorpus(func(dir, name string) ([]byte, error) {
		return readFixture(t, dir, name), nil
	})
	if err != nil {
		t.Fatalf("LoadCorpus: %v", err)
	}
	return levels.LoadReplayTables{
		Monsters: rows, Objects: objects,
		Items: corpus.Pool.Items, Uniques: corpus.Pool.Uniques,
		Prefixes: corpus.Pool.Prefixes, Suffixes: corpus.Pool.Suffixes, Spells: corpus.Pool.Spells,
	}
}
