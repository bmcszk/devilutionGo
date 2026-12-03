// The level-up chain capstone (goal3 slice D): one session spawns a pack through
// the placement verb, kills 44 Fallen Ones through the production attack handler,
// dings level 2 on the experience handler, and exports a real .sv archive that the
// project's own comparator and readers agree on.
package integration_test

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/bmcszk/devilutionGo/internal/diablo/controls"
	"github.com/bmcszk/devilutionGo/internal/diablo/enums"
	"github.com/bmcszk/devilutionGo/internal/diablo/gamedata/quests"
	"github.com/bmcszk/devilutionGo/internal/diablo/gamedata/textdat"
	"github.com/bmcszk/devilutionGo/internal/diablo/inputbridge"
	"github.com/bmcszk/devilutionGo/internal/diablo/monsters"
	disave "github.com/bmcszk/devilutionGo/internal/diablo/save"
	"github.com/bmcszk/devilutionGo/internal/diablo/txtdata"
	enginetxtdata "github.com/bmcszk/devilutionGo/internal/engine/txtdata"
	"github.com/bmcszk/devilutionGo/internal/game/entities"
	"github.com/bmcszk/devilutionGo/internal/game/kernel"
	gamemonsters "github.com/bmcszk/devilutionGo/internal/game/monsters"
	"github.com/bmcszk/devilutionGo/internal/game/world"
	"github.com/bmcszk/devilutionGo/internal/persist"
)

const (
	// chainKills is the wave's worked oracle: 44 Fallen One kills.
	chainKills = 44
	// chainExperience and chainLevel are the hand-derived result
	// (Experience.tsv level 1 = 2000; MT_RFALLSP exp 46 at level delta 0).
	chainExperience = 2024
	chainLevel      = 2
	// chainExperiencePath is the committed ladder the award reads.
	chainExperiencePath = "../../internal/testdata/gamedata/experience/Experience.tsv"
	// chainQuestdatPath and chainTextdatPath are the committed quest corpus and
	// the speech-id catalog the quest records project.
	chainQuestdatPath = "../../internal/testdata/gamedata/quests/questdat.tsv"
	chainTextdatPath  = "../../internal/testdata/gamedata/textdat/textdat.tsv"
)

// chainSession is one end-to-end run: the world slice, the monster registry, the
// live hero and a kernel with the three production handlers.
type chainSession struct {
	state   *world.State
	reg     *gamemonsters.Registry
	hero    *entities.Player
	levels  *levelImages
	kernel  *kernel.Kernel
	session *inputbridge.Session
	pass    uint32
}

// TestLevelUpChainExportsComparableSave is the wave's capstone end to end: given
// two sessions from one seed, when each kills 44 Fallen Ones and exports, then the
// hero is level 2 at 2024 experience, the comparison reports ReferenceNotFound for
// a missing reference (pfile.cpp:669) and Same against the other session, the
// project's own readers round-trip level and experience, and a 43-kill export
// differs in the hero entry.
func TestLevelUpChainExportsComparableSave(t *testing.T) {
	// given two independent chain sessions at the same seed
	first, second := newChainSession(t, scenarioSeed), newChainSession(t, scenarioSeed)

	// when each kills the whole pack
	first.killAll(t, chainKills)
	second.killAll(t, chainKills)

	// then both heroes dinged the hand-derived level
	assertHeroProgress(t, first, chainLevel, chainExperience)
	assertHeroProgress(t, second, chainLevel, chainExperience)

	// and the demo comparison ran first, over this session's own writeActual body
	assertComparatorEarlyReturn(t)

	// and then the same body produced the archive the comparison would have written
	firstPath := first.exportTo(t, t.TempDir())
	secondPath := second.exportTo(t, t.TempDir())

	// then the archive is really on disk
	if _, err := os.Stat(firstPath); err != nil {
		t.Fatalf("actual demo archive %s missing: %v", firstPath, err)
	}

	// and two same-seed sessions export byte-equal entries
	assertArchivesSame(t, firstPath, secondPath)

	// and the project's own readers round-trip what the chain produced
	assertHeroEntryRoundsTrip(t, firstPath, chainLevel, chainExperience)
	assertGameHeader(t, firstPath, first)
}

// TestLevelUpChainNegativeControl pins the comparator's discrimination: a 43-kill
// export and a 44-kill export differ, and the difference names the hero entry.
func TestLevelUpChainNegativeControl(t *testing.T) {
	// given two sessions from one seed, one killing 43 monsters and one 44
	short, full := newChainSession(t, scenarioSeed), newChainSession(t, scenarioSeed)
	short.killAll(t, chainKills-1)
	full.killAll(t, chainKills)

	// when both export
	shortPath, fullPath := short.exportTo(t, t.TempDir()), full.exportTo(t, t.TempDir())

	// then the comparison reports a difference
	result, err := persist.CompareSaves(
		persist.LegacySVStore{Path: shortPath, Mode: persist.GameMode{}},
		persist.LegacySVStore{Path: fullPath, Mode: persist.GameMode{}},
		persist.CompareOptions{LevelCount: persist.LevelsDiablo},
	)
	if err != nil {
		t.Fatalf("CompareSaves: %v", err)
	}

	if result.Status != persist.DemoDifference {
		t.Fatalf("status = %s, want Difference", result.Status)
	}

	// and the report names the hero entry the experience moved
	if !strings.Contains(result.Message, `file "hero"`) {
		t.Fatalf("report %q does not name the hero entry", result.Message)
	}
}

// newChainSession boots one chain session on the seed's committed cathedral level,
// descends, and places the pack through the placement verb.
func newChainSession(t *testing.T, seed uint32) *chainSession {
	t.Helper()

	chain := &chainSession{state: world.NewState(), hero: scriptedWarrior(), levels: newLevelImages(t, seed)}
	chain.reg = gamemonsters.NewRegistry(
		gamemonsters.NewTypeTable([]gamemonsters.Type{scriptedMonsterType}), chain.state, diabloOptions())
	chain.state.SetMonsterView(chain.reg)

	gate := world.NewSessionGate(chain.state, chain.state, 0)
	gate.SetPlacementView(chain.reg)
	chain.kernel = kernel.New(gate,
		kernel.NewStreams(seed, gamemonsters.StreamCombat, gamemonsters.StreamPlacement))

	world.RegisterMovement(chain.kernel, chain.state)
	world.RegisterSessionVerbs(chain.kernel, chain.state, chain.levels)
	gamemonsters.RegisterPlacement(chain.kernel, chain.reg, gamemonsters.StreamPlacement)
	gamemonsters.RegisterAttack(chain.kernel, chain.reg, chain.hero, gamemonsters.AttackConfig{
		Stream: gamemonsters.StreamCombat,
		Rnd:    func(*kernel.Streams) kernel.Rnd { return chainLethalRnd() },
	})
	monsters.RegisterExperience(chain.kernel, chain.reg, chain.hero, monsters.ProgressionConfig{
		Ladder: chainLadder(t), Vitals: chainVitals(),
	})

	chain.session = inputbridge.NewSession(chain.kernel)
	chain.descend()
	chain.placePack(t, chainKills)

	return chain
}

// descend loads the seed's dungeon through the descend verb.
func (c *chainSession) descend() {
	c.submit(kernel.Command{Kind: kernel.KindDescend, A: dungeonLevel, B: dungeonLevelType})
}

// placePack places one monster per usable walkable tile until count stand: the
// placement verb, one command each, all settled in one pass.
func (c *chainSession) placePack(t *testing.T, count int) {
	t.Helper()

	placed := 0

	for _, tile := range walkableTiles(c.levels.layout.Image) {
		if placed == count {
			break
		}

		if !c.state.CanPlaceMonster(tile) {
			continue
		}

		c.submit(kernel.Command{
			Kind: kernel.KindPlaceMonster, A: scriptedMonsterTypeIndex, B: int32(tile.X), C: int32(tile.Y),
		})
		placed++
	}

	if placed != count {
		t.Fatalf("placed %d monsters, want %d", placed, count)
	}
}

// killAll attacks the first living monster until count monsters have died.
func (c *chainSession) killAll(t *testing.T, count int) {
	t.Helper()

	killed := 0

	for id := range c.reg.Count() {
		if killed == count {
			break
		}

		if !c.reg.Alive(id) {
			continue
		}

		c.attack(t, id)
		killed++
	}

	if killed != count {
		t.Fatalf("killed %d monsters, want %d", killed, count)
	}
}

// attack submits one plain-id attack through the input bridge's own row and
// settles the tick.
func (c *chainSession) attack(t *testing.T, id int) {
	t.Helper()

	monster, ok := c.reg.At(id)
	if !ok {
		t.Fatalf("At(%d) = false, want the placed monster", id)
	}

	command, ok := inputbridge.MousePathCommand(controls.MousePathInput{
		Cursor: controls.CursorHand, Town: false, Item: -1, Monster: id, Player: -1, Object: -1,
	}, controls.MousePathTarget{
		X: monster.Position.Tile.X, Y: monster.Position.Tile.Y,
	})
	if !ok {
		t.Fatalf("the attack decision for monster %d produced no command", id)
	}

	c.submit(command)
}

// submit queues one command and settles the tick it belongs to.
func (c *chainSession) submit(command kernel.Command) {
	c.session.SubmitDecision(command)
	c.pass++
	c.session.Tick(c.pass)
}

// assertComparatorEarlyReturn runs the demo comparison with this session's own
// writeActual body: with no reference archive present, pfile_compare_hero_demo
// returns the ReferenceNotFound status and never writes the actual
// (pfile.cpp:669-670 returns before the CopySaveFile/pfile_write_hero pair at
// :673-677).
func assertComparatorEarlyReturn(t *testing.T) {
	t.Helper()

	written := false
	writeActual := func(string) error {
		written = true

		return nil
	}

	result, err := persist.CompareHeroDemo(
		persist.SaveNamespace{}, t.TempDir(), 0, 0,
		persist.CompareOptions{LevelCount: persist.LevelsDiablo}, writeActual,
	)
	if err != nil {
		t.Fatalf("CompareHeroDemo: %v", err)
	}

	if result.Status != persist.DemoReferenceNotFound {
		t.Fatalf("CompareHeroDemo status = %s (%q), want ReferenceNotFound with no reference present",
			result.Status, result.Message)
	}

	if written {
		t.Fatal("CompareHeroDemo wrote the actual archive despite the missing reference: pfile.cpp:669 returns first")
	}
}

// exportTo writes this session's archive into dir and returns its path.
func (c *chainSession) exportTo(t *testing.T, dir string) string {
	t.Helper()

	path, err := persist.SaveNamespace{}.SavePath(dir, 0, persist.DemoActualPrefix(0))
	if err != nil {
		t.Fatalf("actual demo path: %v", err)
	}

	request, err := c.saveRequest(t)
	if err != nil {
		t.Fatalf("saveRequest: %v", err)
	}

	if err := persist.WriteHeroDemoArchive(path, persist.GameMode{}, request); err != nil {
		t.Fatalf("WriteHeroDemoArchive: %v", err)
	}

	return path
}

// saveRequest builds the composer's input from this session's live state.
func (c *chainSession) saveRequest(t *testing.T) (persist.SaveGameDataRequest, error) {
	t.Helper()

	live := make([]persist.SessionMonster, 0, c.reg.Count())
	for id := range c.reg.Count() {
		monster, ok := c.reg.At(id)
		if !ok {
			t.Fatalf("At(%d) = false, want the placed monster", id)
		}

		stats, ok := c.reg.Type(id)
		if !ok {
			t.Fatalf("Stats(%d) = false, want the type row", id)
		}

		live = append(live, persist.SessionMonster{
			ID: uint32(id), Monster: *monster,
			Derived: persist.MonsterDerived{Level: int8(stats.Level), Experience: uint16(stats.Experience)},
		})
	}

	heroTile := c.state.Hero()

	request, err := persist.SaveRequestFromSession(persist.SessionState{
		Mode: persist.GameMode{},
		Header: persist.GameHeader{
			CurrLevel: dungeonLevel, LevelType: dungeonLevelType,
			ViewX: int32(heroTile.X), ViewY: int32(heroTile.Y),
		},
		Hero:           persist.PackPlayer(*c.hero, c.hero.Level, persist.PackEnv{}).Encode(),
		LevelSeed:      scenarioSeed,
		LevelType:      dungeonLevelType,
		HeroTile:       heroTile,
		KillCounts:     c.killCounts(),
		Monsters:       live,
		Grid:           c.state.Grid(),
		DroppedItems:   &persist.DroppedItems{},
		UniqueItemFlag: make([]bool, persist.UniqueItemFlagSlots),
		Quests:         chainQuests(t),
		Player:         persist.ComposePlayerBlock(*c.hero, persist.PlayerBlockEnv{}),
	})
	if err != nil {
		return persist.SaveGameDataRequest{}, fmt.Errorf("build save request: %w", err)
	}

	return request, nil
}

// killCounts is the registry's MonsterKillCounts in type order.
func (c *chainSession) killCounts() []int32 {
	return []int32{c.registryKillCount(0)}
}

// registryKillCount is MonsterKillCounts for one type.
func (c *chainSession) registryKillCount(typeIndex int) int32 { return c.reg.KillCount(typeIndex) }

// assertHeroProgress pins the hero's level and experience.
func assertHeroProgress(t *testing.T, chain *chainSession, level int, experience uint32) {
	t.Helper()

	if int(chain.hero.Level) != level || chain.hero.Experience != experience {
		t.Fatalf("hero = (level %d, %d xp), want (%d, %d)",
			chain.hero.Level, chain.hero.Experience, level, experience)
	}
}

// assertArchivesSame pins that two archives' entries are byte-equal.
func assertArchivesSame(t *testing.T, first, second string) {
	t.Helper()

	result, err := persist.CompareSaves(
		persist.LegacySVStore{Path: first, Mode: persist.GameMode{}},
		persist.LegacySVStore{Path: second, Mode: persist.GameMode{}},
		persist.CompareOptions{LevelCount: persist.LevelsDiablo},
	)
	if err != nil {
		t.Fatalf("CompareSaves: %v", err)
	}

	if result.Status != persist.DemoSame {
		t.Fatalf("two same-seed exports compare %s (%q), want Same", result.Status, result.Message)
	}
}

// assertHeroEntryRoundsTrip decodes the exported hero entry through the project's
// own reader and pins the level and experience it carries.
func assertHeroEntryRoundsTrip(t *testing.T, path string, level int, experience uint32) {
	t.Helper()

	hero, _, err := persist.LegacySVStore{Path: path, Mode: persist.GameMode{}}.Read()
	if err != nil {
		t.Fatalf("read exported archive: %v", err)
	}

	decoded, err := persist.DecodePlayerPack(hero.Pack)
	if err != nil {
		t.Fatalf("DecodePlayerPack: %v", err)
	}

	if int(decoded.Level) != level || decoded.Exp != experience {
		t.Fatalf("exported hero = (level %d, %d xp), want (%d, %d)",
			decoded.Level, decoded.Exp, level, experience)
	}
}

// assertGameHeader decodes the exported game stream's header and pins the level it
// froze and the active monster count the registry holds.
func assertGameHeader(t *testing.T, path string, chain *chainSession) {
	t.Helper()

	_, game, err := persist.LegacySVStore{Path: path, Mode: persist.GameMode{}}.Read()
	if err != nil {
		t.Fatalf("read exported archive: %v", err)
	}

	header, _, err := persist.DecodeGameHeader(game)
	if err != nil {
		t.Fatalf("DecodeGameHeader: %v", err)
	}

	if header.CurrLevel != dungeonLevel || header.LevelType != dungeonLevelType {
		t.Fatalf("exported header level = (%d,%d), want (%d,%d)",
			header.CurrLevel, header.LevelType, dungeonLevel, dungeonLevelType)
	}

	if int(header.ActiveMonsters) != chain.reg.Count() {
		t.Fatalf("exported ActiveMonsters = %d, want the registry's %d",
			header.ActiveMonsters, chain.reg.Count())
	}
}

// chainLadder loads the committed Experience.tsv ladder.
func chainLadder(t *testing.T) txtdata.ExperienceThresholds {
	t.Helper()

	data, err := os.ReadFile(filepath.Join(chainExperiencePath))
	if err != nil {
		t.Fatalf("read committed Experience.tsv: %v", err)
	}

	tbl, err := enginetxtdata.Parse(data)
	if err != nil {
		t.Fatalf("parse committed Experience.tsv: %v", err)
	}

	ladder, err := txtdata.LoadExperienceThresholds(tbl)
	if err != nil {
		t.Fatalf("txtdata.LoadExperienceThresholds: %v", err)
	}

	return ladder
}

// chainVitals is the warrior row's level-up inputs (lvlLife 2, lvlMana 1 in whole
// points ⇒ 128/64 raw, plus the four committed maxima).
func chainVitals() monsters.ClassVitals {
	return monsters.ClassVitals{
		LvlLife: 128, LvlMana: 64,
		MaxStr: 250, MaxMag: 50, MaxDex: 60, MaxVit: 100,
	}
}

// chainQuests is the shareware quest constant this session exports: the same
// sixteen records the reference census measured (every quest QUEST_NOTAVAIL,
// the two var2 = 2 marks on Q_ROCK and Q_SKELKING, var1 = 1 on Q_LTBANNER).
func chainQuests(t *testing.T) []persist.QuestSave {
	t.Helper()

	rows, err := quests.ParseQuestdat(readChainFixture(t, chainQuestdatPath))
	if err != nil {
		t.Fatalf("ParseQuestdat: %v", err)
	}

	msg, err := textdat.ParseTextdat(readChainFixture(t, chainTextdatPath))
	if err != nil {
		t.Fatalf("ParseTextdat: %v", err)
	}

	records, err := disave.QuestRecords(enums.SimFlags{Spawn: true}, rows, msg, persist.QuestsDiablo)
	if err != nil {
		t.Fatalf("QuestRecords: %v", err)
	}

	return persist.QuestSavesFromRecords(records)
}

// readChainFixture reads one committed corpus file.
func readChainFixture(t *testing.T, path string) []byte {
	t.Helper()

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read committed fixture %s: %v", path, err)
	}

	return data
}

// chainLethalRnd lands a lethal blow on every attack: hit roll 0, damage roll 2 of
// 1..3 (three whole ⇒ 192 raw) and a critical roll 50 that does not double.
func chainLethalRnd() kernel.Rnd {
	draw := 0

	return func(int) int {
		value := []int{0, 2, 50}[draw%3]
		draw++

		return value
	}
}
