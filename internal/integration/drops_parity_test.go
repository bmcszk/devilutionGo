// Slice D: the negative-space parity pin.
//
// The wave cannot claim byte equality against the reference archive (C1-C4 own the
// fields that still differ), so the honest oracle is the SET of memory-map keys
// that differ: the project's own detail diff (pfile.cpp:307-470) over the compared
// "game" entry, pinned as a committed list. A later wave that closes a field marks
// the pin RED until the list is updated deliberately, and a regression that moves a
// field this wave owns marks it RED the same way.
package integration_test

import (
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/bmcszk/devilutionGo/internal/diablo/controls"
	"github.com/bmcszk/devilutionGo/internal/diablo/gamedata/itemgen"
	"github.com/bmcszk/devilutionGo/internal/diablo/inputbridge"
	diabloitems "github.com/bmcszk/devilutionGo/internal/diablo/items"
	dmonsters "github.com/bmcszk/devilutionGo/internal/diablo/monsters"
	enginetxtdata "github.com/bmcszk/devilutionGo/internal/engine/txtdata"
	"github.com/bmcszk/devilutionGo/internal/game/entities"
	gameitems "github.com/bmcszk/devilutionGo/internal/game/items"
	"github.com/bmcszk/devilutionGo/internal/game/kernel"
	gamemonsters "github.com/bmcszk/devilutionGo/internal/game/monsters"
	"github.com/bmcszk/devilutionGo/internal/game/testsupport"
	"github.com/bmcszk/devilutionGo/internal/game/world"
	"github.com/bmcszk/devilutionGo/internal/persist"
)

const (
	// parityMemMapDir is the committed copy of upstream's memory-map descriptors.
	parityMemMapDir = "../../internal/persist/testdata/memory_map"
	// parityReferenceHex is the committed xxd dump of the reference archive.
	parityReferenceHex = "../../internal/persist/testdata/demo_0_reference_spawn_0.sv.hex"
	// parityDiffKeysPath is this pin's committed expectation: the differing
	// memory-map keys, one "<key>\t<count>" row each.
	parityDiffKeysPath = "../../internal/testdata/demo/demo_0.parity_diff_keys.tsv"
	// parityKillTicks bounds the attacks one kill may take.
	parityKillTicks = 200
)

// censusKillOrder is the seven census types in the corpus's own type-table order,
// with the kill counts the census measured (total_kills 31). The census carries no
// kill ORDER — the -23 XP delta is the wave log's named open measurement — so the
// order here is scripted: type-table order, one type at a time.
var censusKillOrder = []struct {
	Type  string
	Kills int
}{
	{"MT_NZOMBIE", 5},
	{"MT_GZOMBIE", 1},
	{"MT_RFALLSP", 3},
	{"MT_WSKELAX", 5},
	{"MT_RFALLSD", 4},
	{"MT_NSCAV", 7},
	{"MT_WSKELSD", 6},
}

// parityMatchedSections are the game stream's sections this wave projects from live
// state and that the reference agrees on byte for byte: the sixteen quest records
// (InitQuests under shareware, quests.cpp:105-118). A key under one of them means a
// regression in the wave's own projection — the negative-space pin's positive half.
var parityMatchedSections = []string{"game.quests."}

// dropsParitySession is one end-to-end run of the census pack through the
// production kill path, with the live loot session wired exactly as the lane wires
// it (diabloitems.Session over the floor registry and the loot stream).
type dropsParitySession struct {
	state  *world.State
	reg    *gamemonsters.Registry
	hero   *entities.Player
	floor  *gameitems.Registry
	loot   *diabloitems.Session
	kernel *kernel.Kernel
	levels *levelImages
	pass   uint32
	types  *gamemonsters.TypeTable
}

// TestDropsParityDiffIsTheRecordedDeviations is slice D's pin. Given a session that
// places and kills the census's seven types through the production kill path (the
// placement verb, the attack handler, the death flow's reseed and drop decision),
// when it exports and the project's own detail diff walks the "game" entry against
// the reference archive, then the differing-key set is exactly the committed list.
func TestDropsParityDiffIsTheRecordedDeviations(t *testing.T) {
	// given a session that killed the census pack
	session := newDropsParitySession(t)
	session.killCensusPack(t)

	// and its exported archive beside the reference's
	actual := session.exportedGameEntry(t)

	// when the detail diff walks the entry
	diffs, err := persist.DetailDiffEntry(persist.EntryDetail{
		Entry: persist.GameEntryName, MemMapDir: parityMemMapDir, Mode: persist.GameMode{Spawn: true},
	}, referenceGameEntry(t), actual)
	if err != nil {
		t.Fatalf("DetailDiffEntry: %v", err)
	}

	// then the differing keys are exactly the recorded set
	assertDiffKeys(t, diffs, committedDiffKeys(t))

	// and the sections this wave projects from live state compare equal
	assertSectionsMatch(t, diffs)
}

// TestVanillaLCGIsTheMonsterSeedGenerator is R8's hand-off probe: it pins the
// GENERATOR a monster's two seed words come from, on hand-picked seeds.
//
// The reference archive cannot answer R8 byte for byte — its monster block is not
// decodable into per-row seed words (the committed census TSV carries the kill
// table and the header scalars, no monster seed column) — so this is a
// generator-LAW probe, NOT a reference-derived comparison: the seeds below are
// arbitrary test constants, picked to exercise both sign branches of
// AdvanceRndSeed. The oracle is the Borland step itself, hand-derived, never Go
// output. Given such a seed, re-seeding the kernel's vanilla stream to it and
// spawning one monster must reproduce the pair
// (rndItemSeed, aiSeed) = (abs(LCG(seed)), abs(LCG^2(seed))) — the two
// AdvanceRndSeed calls InitMonster makes (monster.cpp:227-228) — and the very
// same values a fresh placement at the same seed yields.
func TestVanillaLCGIsTheMonsterSeedGenerator(t *testing.T) {
	for _, tc := range []struct {
		name string
		// seed is the first word of this row's hand-picked pair; the two following
		// words are hand-derived from the Borland step (state*0x015A4E35+1), never
		// from Go output.
		seed     uint32
		wantItem uint32
		wantAI   uint32
	}{
		// 2588 → 2901319629 → 2099874674; the first word is int32 -1393647667, so
		// its magnitude 1393647667 is the item seed and the second word stands.
		{name: "a negative first word", seed: 2588, wantItem: 1393647667, wantAI: 2099874674},
		// 12345 → 1002789326 → 3785644967 = int32 -509322329, so the magnitude
		// 509322329 is the second seed (AdvanceRndSeed's abs, random.cpp:89-94).
		{name: "a negative second word", seed: 12345, wantItem: 1002789326, wantAI: 509322329},
		// 777 → 454516446 → 4073342967 = int32 -221624329 → 221624329.
		{name: "another negative second word", seed: 777, wantItem: 454516446, wantAI: 221624329},
	} {
		t.Run(tc.name, func(t *testing.T) {
			// when one monster spawns off a book re-anchored to that hand-picked seed
			monster := spawnOnReseeded(t, tc.seed)

			// then the two seed words are the LCG's words one and two of the
			// stream the reseed anchored
			assertSeedWords(t, monster, tc.seed, tc.wantItem, tc.wantAI)
		})
	}
}

// paritySpawnType is the one-frame, one-hit-point type the R8 probe spawns: the
// stand sequence is a single frame at a single tick, so InitMonster's two animation
// draws pass GenerateRnd(0) (answered 0 WITHOUT advancing, random.cpp:97-98) and the
// seed words sit at a known position in the stream.
func paritySpawnType() gamemonsters.Type {
	return gamemonsters.Type{
		ID: "MT_ONE", Name: "One", MinHP: 1, MaxHP: 1,
		Animation: gamemonsters.Animation{
			Frames: [6]int8{1, 1, 1, 1, 1, 1}, Rate: [6]int8{1, 1, 1, 1, 1, 1},
		},
	}
}

// paritySpawnOptions is the hit-point rule the probe spawns through: one fixed whole
// hit point, so the roll is still spent (GenerateRnd(1)) but the value never varies.
func paritySpawnOptions() gamemonsters.Options {
	return gamemonsters.Options{
		Capacity: 4, HitPointsShift: 6,
		RollHP: func(gamemonsters.Type, kernel.Rnd) int { return 1 << 6 },
	}
}

// assertSectionsMatch pins the positive half: no recorded diff may fall inside a
// section this wave owns and that compares equal today.
func assertSectionsMatch(t *testing.T, diffs map[string]int) {
	t.Helper()

	for key := range diffs {
		for _, section := range parityMatchedSections {
			if strings.HasPrefix(key, section) {
				t.Fatalf("diff %q is inside a section that compares equal today: the wave's own "+
					"projection moved", key)
			}
		}
	}
}

// assertDiffKeys pins the found-diff map against the committed rows.
func assertDiffKeys(t *testing.T, got, want map[string]int) {
	t.Helper()

	found := make([]string, 0, len(got))
	for key := range got {
		found = append(found, key)
	}

	slices.Sort(found)

	for _, key := range found {
		if got[key] != want[key] {
			t.Fatalf("diff %q count = %d, want the committed %d (found: %v)",
				key, got[key], want[key], found)
		}
	}

	for key := range want {
		if _, ok := got[key]; !ok {
			t.Fatalf("committed diff %q is gone: the field compares equal now (found: %v)", key, found)
		}
	}
}

// committedDiffKeys reads the pin's expected rows: one "<key>\t<count>" per line.
func committedDiffKeys(t *testing.T) map[string]int {
	t.Helper()

	body, err := os.ReadFile(parityDiffKeysPath)
	if err != nil {
		t.Fatalf("read committed diff keys: %v", err)
	}

	keys := make(map[string]int)

	for _, line := range strings.Split(strings.TrimRight(string(body), "\n"), "\n") {
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		key, value := diffKeyRow(t, line)
		keys[key] = value
	}

	if len(keys) == 0 {
		t.Fatal("committed diff key list is empty")
	}

	return keys
}

// diffKeyRow parses one committed "<key>\\t<count>" row.
func diffKeyRow(t *testing.T, line string) (string, int) {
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

// newDropsParitySession assembles the session: the committed monstdat types, the
// committed drop corpus, the floor registry, the loot session over the "world"
// stream, and the production verbs (descend, placement, attack).
func newDropsParitySession(t *testing.T) *dropsParitySession {
	t.Helper()

	state := world.NewState()
	levels := newLevelImages(t, scenarioSeed)
	hero := scriptedWarrior()
	floor := gameitems.NewRegistry(state)
	types := loadParityTypes(t)

	streams := kernel.NewStreams(scenarioSeed, gamemonsters.StreamCombat,
		gamemonsters.StreamPlacement, gameitems.StreamLoot)

	loot := diabloitems.NewSession(diabloitems.SessionConfig{
		Floor: floor, Streams: streams, Corpus: loadParityCorpus(t),
		// The reference tape is shareware (gbIsSpawn, timedemo_test.cpp:66).
		Env:   diabloitems.DropEnv{Spawn: true},
		Level: func() int { return dungeonLevel },
		Hero:  itemgen.HeroStats{MaxManaBase: hero.MaxManaBase, MaxHPBase: hero.MaxHPBase},
	})

	opts := dmonsters.Options(dmonsters.AttackConfig{
		BaseMeleeToHit: warriorBaseMeleeToHit,
		Reseed:         loot.Reseed,
		Loot:           loot.Loot,
	})

	reg := gamemonsters.NewRegistry(types, state, opts)
	state.SetMonsterView(reg)

	gate := world.NewSessionGate(state, state, 0)
	gate.SetPlacementView(reg)

	k := kernel.New(gate, streams)
	world.RegisterMovement(k, state)
	world.RegisterSessionVerbs(k, state, levels)
	gamemonsters.RegisterPlacement(k, reg, gamemonsters.StreamPlacement)
	gamemonsters.RegisterAttack(k, reg, hero, gamemonsters.AttackConfig{
		Stream: gamemonsters.StreamCombat,
		Rnd:    func(*kernel.Streams) kernel.Rnd { return chainLethalRnd() },
	})

	session := &dropsParitySession{
		state: state, reg: reg, hero: hero, floor: floor, loot: loot,
		kernel: k, levels: levels, types: types,
	}

	session.submit(kernel.Command{Kind: kernel.KindDescend, A: dungeonLevel, B: dungeonLevelType})

	return session
}

// killCensusPack places and kills one census type at a time, on the layout's own
// walkable tiles in tile order.
func (s *dropsParitySession) killCensusPack(t *testing.T) {
	t.Helper()

	for _, row := range censusKillOrder {
		typeIndex, ok := s.types.IndexOf(row.Type)
		if !ok {
			t.Fatalf("committed monstdat has no %s row", row.Type)
		}

		for range row.Kills {
			id := s.placeOne(t, typeIndex)
			s.kill(t, id)
		}
	}

	if err := s.loot.Err(); err != nil {
		t.Fatalf("loot session: %v", err)
	}
}

// placeOne places one monster of typeIndex on the next walkable free tile.
func (s *dropsParitySession) placeOne(t *testing.T, typeIndex int) int {
	t.Helper()

	tiles := walkableTiles(s.levels.layout.Image)

	for _, tile := range tiles {
		if !s.state.CanPlaceMonster(tile) {
			continue
		}

		before := s.reg.Count()

		s.submit(kernel.Command{
			Kind: kernel.KindPlaceMonster, A: int32(typeIndex), B: int32(tile.X), C: int32(tile.Y),
		})

		if s.reg.Count() == before+1 {
			ids := s.reg.ActiveIDs()

			return ids[len(ids)-1]
		}
	}

	t.Fatalf("no walkable tile could host a %d monster", typeIndex)

	return 0
}

// kill attacks id until it dies, through the production attack handler.
func (s *dropsParitySession) kill(t *testing.T, id int) {
	t.Helper()

	for range parityKillTicks {
		if !s.reg.Alive(id) {
			return
		}

		monster, ok := s.reg.At(id)
		if !ok {
			t.Fatalf("At(%d) = false", id)
		}

		command, ok := inputbridge.MousePathCommand(controls.MousePathInput{
			Cursor: controls.CursorHand, Town: false, Item: -1, Monster: id, Player: -1, Object: -1,
		}, controls.MousePathTarget{X: monster.Position.Tile.X, Y: monster.Position.Tile.Y})
		if !ok {
			t.Fatalf("no attack command for monster %d", id)
		}

		s.submit(command)
	}

	t.Fatalf("the hero did not kill monster %d in %d attacks", id, parityKillTicks)
}

// submit queues one command and settles the tick it belongs to.
func (s *dropsParitySession) submit(command kernel.Command) {
	s.kernel.Submit(command)
	s.pass++
	s.kernel.Pass(s.pass)
}

// exportedGameEntry writes the session's archive in the reference tape's mode and
// returns the game entry in the form the memory map describes (ReadArchive
// decodes an encoded entry and passes a plaintext one through, pfile.cpp:613-630).
func (s *dropsParitySession) exportedGameEntry(t *testing.T) []byte {
	t.Helper()

	// The hero the save freezes stands on the session's own dungeon level, which
	// is plrlevel's live source (loadsave.cpp:1270). It is NOT the character
	// level: the scripted warrior's _pLevel is 1 forever, so writing one word into
	// both slots would put the character level into the dungeon-level slot.
	hero := *s.hero
	hero.PlrLevel = uint8(dungeonLevel)

	request, err := persist.SaveRequestFromSession(persist.SessionState{
		Mode: persist.GameMode{Spawn: true},
		Header: persist.GameHeader{
			Spawn: true, CurrLevel: dungeonLevel, LevelType: dungeonLevelType,
			ViewX: int32(s.state.Hero().X), ViewY: int32(s.state.Hero().Y),
		},
		Hero:           persist.PlayerRecord{Player: hero, Mode: persist.GameMode{Spawn: true}},
		LevelSeed:      scenarioSeed,
		LevelType:      dungeonLevelType,
		HeroTile:       s.state.Hero(),
		KillCounts:     s.killCounts(),
		Monsters:       s.sessionMonsters(),
		Grid:           s.state.Grid(),
		DroppedItems:   s.droppedItems(),
		UniqueItemFlag: s.uniqueFlags(),
		Quests:         chainQuests(t),
		PremiumCount:   6,
		PremiumLevel:   1,
	})
	if err != nil {
		t.Fatalf("SaveRequestFromSession: %v", err)
	}

	path, err := persist.SaveNamespace{Spawn: true}.SavePath(t.TempDir(), 0, persist.DemoActualPrefix(0))
	if err != nil {
		t.Fatalf("actual archive path: %v", err)
	}

	if err := persist.WriteHeroDemoArchive(path, request.Mode, request); err != nil {
		t.Fatalf("WriteHeroDemoArchive: %v", err)
	}

	entry, err := persist.ReadArchiveEntry(
		persist.LegacySVStore{Path: path, Mode: request.Mode}, persist.GameEntryName)
	if err != nil {
		t.Fatalf("read exported game entry: %v", err)
	}

	return entry
}

// droppedItems projects the live floor onto the save's dropped-item block.
func (s *dropsParitySession) droppedItems() *persist.DroppedItems {
	block := persist.DroppedItems{ActiveCount: s.floor.Count()}

	for _, index := range s.floor.ActiveIndexes()[:block.ActiveCount] {
		item, ok := s.floor.At(index)
		if !ok {
			continue
		}

		block.Records = append(block.Records, persist.ItemSaveFromEntities(item).Encode(persist.GameMode{Spawn: true}))
	}

	return &block
}

// uniqueFlags is the 128-slot array over the uniques the kills dropped.
func (s *dropsParitySession) uniqueFlags() []bool {
	flags := make([]bool, persist.UniqueItemFlagSlots)

	for id := range s.loot.Uniques() {
		if id >= 0 && id < len(flags) {
			flags[id] = true
		}
	}

	return flags
}

// killCounts is MonsterKillCounts in type order.
func (s *dropsParitySession) killCounts() []int32 {
	counts := make([]int32, s.types.Len())
	for index := range counts {
		counts[index] = s.reg.KillCount(index)
	}

	return counts
}

// sessionMonsters freezes the live monster set in registry order.
func (s *dropsParitySession) sessionMonsters() []persist.SessionMonster {
	live := make([]persist.SessionMonster, 0, s.reg.Count())

	for id := range s.reg.Count() {
		monster, ok := s.reg.At(id)
		if !ok {
			continue
		}

		stats, ok := s.reg.Type(id)
		if !ok {
			continue
		}

		live = append(live, persist.SessionMonster{
			ID: uint32(id), Monster: *monster,
			Derived: persist.MonsterDerived{Level: int8(stats.Level), Experience: uint16(stats.Experience)},
		})
	}

	return live
}

// referenceGameEntry decodes the committed reference archive and returns its game
// entry.
func referenceGameEntry(t *testing.T) []byte {
	t.Helper()

	dump, err := os.ReadFile(parityReferenceHex)
	if err != nil {
		t.Fatalf("read committed reference dump: %v", err)
	}

	raw, err := testsupport.DecodeXXD(dump)
	if err != nil {
		t.Fatalf("decode committed reference dump: %v", err)
	}

	path := filepath.Join(t.TempDir(), "demo_0_reference_single_0.sv")
	if err := os.WriteFile(path, raw, 0o600); err != nil {
		t.Fatalf("write reference archive: %v", err)
	}

	entry, err := persist.ReadArchiveEntry(
		persist.LegacySVStore{Path: path, Mode: persist.GameMode{Spawn: true}}, persist.GameEntryName)
	if err != nil {
		t.Fatalf("read reference game entry: %v", err)
	}

	return entry
}

// loadParityTypes parses the committed monstdat table.
func loadParityTypes(t *testing.T) *gamemonsters.TypeTable {
	t.Helper()

	table, err := enginetxtdata.Parse(readParityFixture(t, "monstdat", "monstdat.tsv"))
	if err != nil {
		t.Fatalf("parse committed monstdat: %v", err)
	}

	types, err := dmonsters.LoadTypeTable(table)
	if err != nil {
		t.Fatalf("load committed monstdat: %v", err)
	}

	return types
}

// loadParityCorpus loads the committed drop corpus the loot session rolls against.
func loadParityCorpus(t *testing.T) diabloitems.Corpus {
	t.Helper()

	corpus, err := diabloitems.LoadCorpus(func(dir, name string) ([]byte, error) {
		return readParityFixture(t, dir, name), nil
	})
	if err != nil {
		t.Fatalf("LoadCorpus: %v", err)
	}

	return corpus
}

// readParityFixture reads one committed gamedata fixture; a missing file fails.
func readParityFixture(t *testing.T, dir, name string) []byte {
	t.Helper()

	body, err := os.ReadFile(filepath.Join("..", "..", "internal", "testdata", "gamedata", dir, name))
	if err != nil {
		t.Fatalf("read committed %s/%s: %v", dir, name, err)
	}

	return body
}

// spawnOnReseeded re-seeds a fresh book to seed and spawns the probe type off it, the
// way a load chain or a census replay re-anchors the generator.
func spawnOnReseeded(t *testing.T, seed uint32) entities.Monster {
	t.Helper()

	streams := kernel.NewStreams(0)
	if !streams.Reseed(kernel.VanillaStream, seed) {
		t.Fatal("Reseed(vanilla) = false")
	}

	var monster entities.Monster

	gamemonsters.Spawn(&monster, paritySpawnType(), 0, world.Tile{X: 20, Y: 20},
		kernel.StreamRnd(streams, kernel.VanillaStream),
		kernel.StreamNext(streams, kernel.VanillaStream), paritySpawnOptions())

	return monster
}

// assertSeedWords pins a spawned monster's two seed words against the LCG law.
func assertSeedWords(t *testing.T, monster entities.Monster, seed, wantItem, wantAI uint32) {
	t.Helper()

	if monster.RndItemSeed != wantItem {
		t.Fatalf("rndItemSeed = %d, want abs(LCG(%d)) = %d", monster.RndItemSeed, seed, wantItem)
	}

	if monster.AiSeed != wantAI {
		t.Fatalf("aiSeed = %d, want abs(LCG^2(%d)) = %d", monster.AiSeed, seed, wantAI)
	}
}
