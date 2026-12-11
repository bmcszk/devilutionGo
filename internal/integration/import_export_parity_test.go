package integration_test

// Slice 1c: THE PIN — import equals export.
//
// The wave's oracle is byte-equality of the IMPORT: decode the reference game
// stream through the project's own readers, hydrate a live session from it,
// export with ZERO ticks of play, and diff that export against the reference with
// the project's own detail diff (pfile.cpp:307-470). The differing-key set must be
// exactly the committed list MINUS the keys this wave owns.
//
// The committed list (demo_0.import_export_diff_keys.tsv) SHRINKS deliberately as
// waves land, so the test reads it at runtime and fails on any row that vanished
// without the list being updated — the same negative-space instrument slice D uses
// (drops_parity_test.go:74-98). Slice D's own list (demo_0.parity_diff_keys.tsv)
// measures a FROM-SCRATCH session and is read by that test alone.

import (
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/bmcszk/devilutionGo/internal/diablo/gamesave"
	"github.com/bmcszk/devilutionGo/internal/game/entities"
	"github.com/bmcszk/devilutionGo/internal/game/items"
	"github.com/bmcszk/devilutionGo/internal/game/kernel"
	"github.com/bmcszk/devilutionGo/internal/game/monsters"
	"github.com/bmcszk/devilutionGo/internal/game/session"
	"github.com/bmcszk/devilutionGo/internal/game/world"
	"github.com/bmcszk/devilutionGo/internal/persist"
)

// importDiffKeysPath is THIS pin's committed expectation: the fields that still
// differ after a zero-tick export of the reference-imported session. It is the
// slice-D list's sibling, not a replacement — that pin compares a from-scratch
// session, this one a loaded one.
const importDiffKeysPath = "../../internal/testdata/demo/demo_0.import_export_diff_keys.tsv"

// loadedPrefixes are the memory-map key prefixes this wave's import owns: after a
// zero-tick export they must be ABSENT from the diff. They are the bean's list,
// by name.
var loadedPrefixes = []string{
	"game.player._pGold", "game.player._pLevel", "game.player._pNextExper",
	"game.player._pExperience", "game.player._pNumInv", "game.player.InvGrid",
	"game.player.item.", "game.player._pHitPoints", "game.player._pMaxHP",
	"game.player._pHPBase", "game.player._pMaxHPBase", "game.player._pMana",
	"game.player._pManaBase", "game.player._pMaxMana", "game.player._pMaxManaBase",
	"game.player._pIMinDam", "game.player._pIMaxDam", "game.player._pIAC",
	"game.player._pStrength", "game.player._pDexterity", "game.player._pBaseStr",
	"game.player._pBaseDex", "game.player._pBaseVit", "game.player._pLvlVisited",
	"game.player.pDungMsgs", "game.player.pOriginalCathedral", "game.player._pName",
	"game.player._pInvincible", "game.player._pAblSpells", "game.player._pRSpell",
	"game.player._pSBkSpell", "game.player._pSpell", "game.player._pSplHotKey",
	// plrlevel, the dungeon level: its own word, not the character level
	// (loadsave.cpp:1268 against :1377).
	"game.player.level",
	"game.PremiumItems.", "game.AvailableItems", "game.ItemCount",
	"game.UniqueItemFlags",
	// The stream's last two words (loadsave.cpp:2925-2926): the automap toggle and
	// the zoom. A save carries them, so the import supplies them.
	"game.AutoMapScale", "game.AutomapActive",
	// The light-restore slice's three grids: dPreLight and AutomapView are the
	// stream's, dLight is the hydrate's recompute (loadsave.cpp:2640-2652). The
	// lane export still passes no Lights/AutomapView, so the tape pin owns them
	// there; here the zero-tick round trip must carry all three.
	"game.dLight", "game.dPreLight", "game.AutomapView",
}

// pinSession is the live session the pin hydrates and exports.
type pinSession struct {
	state    *world.State
	registry *monsters.Registry
	floor    *items.Registry
	view     *session.Session
	kernel   *kernel.Kernel
	hero     *entities.Player
	// premiumCount and premiumLevel are the reference census's own smith
	// counters, carried so the export states the save's values instead of a
	// blank (the stores feature owns generating a live stock).
	premiumCount, premiumLevel int32
	// premiumItems is the smith's stock the save carries, verbatim.
	premiumItems [][]byte
	// words are the player block's derived words, kept so the export writes the
	// block it was loaded from instead of re-deriving them.
	words persist.PlayerBlockWords
	// automapActive and autoMapScale are the stream's last two words, kept here
	// for the same reason: the export states the save's values (loadsave.cpp:2925-2926).
	automapActive bool
	autoMapScale  int32
}

// fixedSpanSource is the LoadSource the pin hydrates from.
type fixedSpanSource struct {
	loaded session.Loaded
}

// TestImportEqualsExportZeroTicks is the pin.
func TestImportEqualsExportZeroTicks(t *testing.T) {
	// given the reference game stream decoded by the production import
	reference := referenceStreamEntry(t)
	source := referenceSource(t)

	// and that session hydrated from it, with ZERO ticks played
	live := hydrateFromSpan(t, source)
	actual := live.exportedGameEntry(t)

	// when the project's own detail diff walks both streams
	diffs, err := persist.DetailDiffEntry(persist.EntryDetail{
		Entry: persist.GameEntryName, MemMapDir: parityMemMapDir, Mode: referenceMode,
	}, reference, actual)
	if err != nil {
		t.Fatalf("DetailDiffEntry: %v", err)
	}

	// then no key this wave owns is still differing
	for _, key := range sortedDiffKeysOf(diffs) {
		if ownedByImport(key) {
			t.Fatalf("key %q still differs after a zero-tick import: the wave's own field moved", key)
		}
	}

	// and the differing set is EXACTLY this pin's committed list: a row that
	// closed without the list being updated fails here, and so does a row that
	// appeared
	assertImportDiffKeys(t, diffs, readDiffKeyFile(t, importDiffKeysPath))
}

// TestImportExportIsDeterministic pins the determinism contract on the export
// side: two hydrates from the same bytes export byte-identical streams.
func TestImportExportIsDeterministic(t *testing.T) {
	// given two hydrates from the same decoded save
	source := referenceSource(t)

	// when both export with zero ticks played
	first := hydrateFromSpan(t, source).exportedGameEntry(t)
	second := hydrateFromSpan(t, source).exportedGameEntry(t)

	// then the two exports agree byte for byte
	if len(first) != len(second) {
		t.Fatalf("export lengths %d and %d differ", len(first), len(second))
	}

	for i := range first {
		if first[i] != second[i] {
			t.Fatalf("exports differ at byte %d", i)
		}
	}
}

// assertImportDiffKeys pins the found-diff map against this pin's committed rows,
// in both directions and with the counts.
func assertImportDiffKeys(t *testing.T, got, want map[string]int) {
	t.Helper()

	assertNoForeignKeys(t, got, want)
	assertNoClosedKeys(t, got, want)
}

// assertNoForeignKeys fails on a differing key the committed list does not name.
func assertNoForeignKeys(t *testing.T, got, want map[string]int) {
	t.Helper()

	for _, key := range sortedDiffKeysOf(got) {
		expected, ok := want[key]
		if !ok {
			t.Fatalf("diff %q is not in the committed list: record or explain it deliberately", key)
		}

		if got[key] != expected {
			t.Fatalf("diff %q count = %d, want the committed %d", key, got[key], expected)
		}
	}
}

// assertNoClosedKeys fails on a committed row that closed without the list being
// updated.
func assertNoClosedKeys(t *testing.T, got, want map[string]int) {
	t.Helper()

	for _, key := range sortedDiffKeysOf(want) {
		if _, ok := got[key]; !ok {
			t.Fatalf("committed diff %q is gone: the field compares equal now", key)
		}
	}
}

// hydrateFromSpan builds a fresh session, hydrates it from the production import
// and returns it.
func hydrateFromSpan(t *testing.T, source gamesave.Source) *pinSession {
	t.Helper()

	loaded, ok := source.Loaded()
	if !ok {
		t.Fatal("the production import could not decode the reference save")
	}

	span := source.Span()
	state := world.NewState()
	floor := items.NewRegistry(state)
	registry := monsters.NewRegistry(nil, state, monsters.Options{Capacity: entities.MaxMonsters})

	state.SetMonsterView(registry)

	live := &pinSession{
		state: state, registry: registry, floor: floor, kernel: kernel.New(nil, nil),
		hero: loaded.Hero, words: span.Words,
		premiumCount: span.PremiumCount, premiumLevel: span.PremiumLevel, premiumItems: span.PremiumItems,
		automapActive: span.AutomapActive, autoMapScale: span.AutoMapScale,
		view: &session.Session{State: state, Monsters: registry, Floor: floor, Hero: loaded.Hero},
	}

	session.RegisterHydrate(live.kernel, live.view, fixedSpanSource{loaded: loaded})
	live.kernel.Submit(kernel.Command{Kind: kernel.KindHydrateSession})
	live.kernel.Pass(1)

	return live
}

// Loaded implements session.LoadSource.
func (s fixedSpanSource) Loaded() (session.Loaded, bool) { return s.loaded, true }

// exportedGameEntry exports the hydrated session with zero ticks played and
// returns the game entry the way the memory map describes it.
func (p *pinSession) exportedGameEntry(t *testing.T) []byte {
	t.Helper()

	path := p.exportArchive(t)

	entry, err := persist.ReadArchiveEntry(
		persist.LegacySVStore{Path: path, Mode: referenceMode}, persist.GameEntryName)
	if err != nil {
		t.Fatalf("read exported game entry: %v", err)
	}

	return entry
}

// exportArchive writes the hydrated session's archive with zero ticks played and
// returns its PATH: the goal7 oracle compares whole archives (pfile.cpp:476-524)
// and so reads the file this writer produced.
func (p *pinSession) exportArchive(t *testing.T) string {
	t.Helper()

	request := p.saveRequest(t)

	path, err := persist.SaveNamespace{Spawn: true}.SavePath(t.TempDir(), 0, persist.DemoActualPrefix(0))
	if err != nil {
		t.Fatalf("actual archive path: %v", err)
	}

	if err := persist.WriteHeroDemoArchive(path, request.Mode, request); err != nil {
		t.Fatalf("WriteHeroDemoArchive: %v", err)
	}

	return path
}

// saveRequest builds the composer's input from the hydrated session: the loaded
// state's own blocks, plus the words and counters the save carried.
func (p *pinSession) saveRequest(t *testing.T) persist.SaveGameDataRequest {
	t.Helper()

	level, levelType, _ := p.state.Level()
	heroTile := p.state.Hero()

	request, err := persist.SaveRequestFromSession(persist.SessionState{
		Mode: referenceMode,
		Header: persist.GameHeader{
			Spawn: true, CurrLevel: uint32(level), LevelType: uint32(levelType),
			ViewX: int32(heroTile.X), ViewY: int32(heroTile.Y),
		},
		Hero:           persist.PlayerRecord{Player: *p.hero, Words: p.words, Mode: referenceMode},
		LevelSeed:      p.state.LoadedLevelSeed(),
		LevelType:      int32(levelType),
		HeroTile:       heroTile,
		KillCounts:     p.state.KillCounts(),
		Monsters:       p.sessionMonsters(),
		Grid:           p.state.Grid(),
		Lights:         p.state.Lights(),
		AutomapView:    p.state.AutomapViewGrid(),
		DroppedItems:   p.droppedItems(),
		UniqueItemFlag: make([]bool, persist.UniqueItemFlagSlots),
		Quests:         chainQuests(t),
		PremiumCount:   p.premiumCount,
		PremiumLevel:   p.premiumLevel,
		PremiumItems:   p.premiumItems,
		AutomapActive:  p.automapActive,
		AutoMapScaleX:  p.autoMapScale,
	})
	if err != nil {
		t.Fatalf("SaveRequestFromSession: %v", err)
	}

	return request
}

// sessionMonsters freezes the registry's live monsters in id order.
func (p *pinSession) sessionMonsters() []persist.SessionMonster {
	live := make([]persist.SessionMonster, 0, p.registry.Count())

	for id := range p.registry.Count() {
		monster, ok := p.registry.At(id)
		if !ok {
			continue
		}

		live = append(live, persist.SessionMonster{ID: uint32(id), Monster: *monster})
	}

	return live
}

// droppedItems projects the live floor onto the save's dropped-item block.
func (p *pinSession) droppedItems() *persist.DroppedItems {
	block := persist.DroppedItems{ActiveCount: p.floor.Count()}

	for _, index := range p.floor.ActiveIndexes()[:block.ActiveCount] {
		item, ok := p.floor.At(index)
		if !ok {
			continue
		}

		block.Records = append(block.Records, persist.ItemSaveFromEntities(item).Encode(referenceMode))
	}

	return &block
}

// readDiffKeyFile reads one committed diff-key list: one "<key>\t<count>" per
// line, comments and blanks skipped.
func readDiffKeyFile(t *testing.T, path string) map[string]int {
	t.Helper()

	body, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read committed diff keys %s: %v", path, err)
	}

	keys := make(map[string]int)

	for _, line := range strings.Split(string(body), "\n") {
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		key, value := parseDiffKeyRow(t, line)
		keys[key] = value
	}

	if len(keys) == 0 {
		t.Fatalf("committed diff key list %s is empty", path)
	}

	return keys
}

// parseDiffKeyRow parses one "<key>\t<count>" row.
func parseDiffKeyRow(t *testing.T, line string) (string, int) {
	t.Helper()

	key, count, ok := strings.Cut(line, "\t")
	if !ok {
		t.Fatalf("committed diff key row %q is not <key>/<count>", line)
	}

	value, err := strconv.Atoi(count)
	if err != nil {
		t.Fatalf("committed diff key row %q count: %v", line, err)
	}

	return key, value
}

// ownedByImport reports whether a memory-map key is one this wave's import owns.
func ownedByImport(key string) bool {
	for _, prefix := range loadedPrefixes {
		if key == prefix || strings.HasPrefix(key, prefix) {
			return true
		}
	}

	return false
}

// sortedDiffKeysOf returns the found diff keys in sorted order.
func sortedDiffKeysOf(diffs map[string]int) []string {
	keys := make([]string, 0, len(diffs))
	for key := range diffs {
		keys = append(keys, key)
	}

	slices.Sort(keys)

	return keys
}
