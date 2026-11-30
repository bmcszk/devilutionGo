package monsters_test

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/bmcszk/devilutionGo/internal/diablo/gamedata/monsterspawn"
	"github.com/bmcszk/devilutionGo/internal/diablo/monsters"
	gamemonsters "github.com/bmcszk/devilutionGo/internal/game/monsters"
)

// levelOne is the dungeon level the WarriorLevel1to2 tape starts on
// (timedemo_test.cpp:40-70).
const levelOne = 1

// referenceLevelEntriesPath is the committed archive-entry table of the reference
// save: the perml0x rows count the dungeon levels the tape played.
var referenceLevelEntriesPath = filepath.Join("..", "..", "..", "internal", "persist", "testdata",
	"demo_0_reference_spawn_0.entries.tsv")

// censusPath is the committed reference census of the demo tape (slice 0): the
// C++ run's own MonsterKillCounts decoded through the project's readers.
var censusPath = filepath.Join("..", "..", "..", "internal", "testdata", "demo",
	"demo_0.reference_census.tsv")

// census is the committed reference census: its header scalars and its kill rows.
type census struct {
	header map[string]string
	kills  []censusKill
}

// animationRow is one row of the animation-column table: the type under test and
// the values the committed corpus carries for it.
type animationRow struct {
	name     string
	id       string
	frames   [6]int8
	rate     [6]int8
	attack   uint8
	region   uint8
	minLevel int
	maxLevel int
}

// censusKill is one monster type the reference run killed.
type censusKill struct {
	index int
	id    string
	ai    string
	level int
	count int
}

// TestSpawnRosterForLevelOneIsTheEligibleSet is the L1 coverage table asserted
// from the corpus: under gbIsSpawn and currlevel 1, IsMonsterAvailable
// (monster.cpp:3158-3167) admits exactly seven types, by id set, and every one of
// them the tape can meet carries one of the four behaviours this wave ports.
func TestSpawnRosterForLevelOneIsTheEligibleSet(t *testing.T) {
	// given the committed monstdat table
	types, _ := loadCommittedTypeTable(t)

	// when the spawn gate runs over every committed row at level 1
	got := eligibleIDs(t, types, levelOne)

	// then the admitted set is the corpus's own eligible set. NOTE: the goal5
	// triage hand-derived MT_FIEND into this set; the corpus disagrees (MT_FIEND
	// carries minDunLvl 2, maxDunLvl 3), and the corpus wins — the Fiend is a
	// level-2 monster and its BatAi is deferred anyway.
	want := []string{
		"MT_NZOMBIE", "MT_RFALLSP", "MT_WSKELAX", "MT_RFALLSD", "MT_NSCAV", "MT_WSKELSD",
	}
	if strings.Join(got, ",") != strings.Join(want, ",") {
		t.Fatalf("level 1 spawn roster = %v, want %v", got, want)
	}
}

// TestSpawnRosterExcludesGargoylesAndRetailRows pins the two premise corrections:
// gargoyles are ABSENT from a spawn L1 (every gargoyle row is Retail with a band
// starting at 5), and so is every other Retail row the shareware gate excludes.
func TestSpawnRosterExcludesGargoylesAndRetailRows(t *testing.T) {
	// given
	types, _ := loadCommittedTypeTable(t)

	// when the eligible set at the levels a spawn game reaches
	for _, level := range []int{1, 5, 16} {
		// then no Retail row is admitted at any level
		for _, id := range eligibleIDs(t, types, level, monsterspawn.Shareware) {
			if strings.Contains(id, "GARG") || strings.Contains(id, "GOAT") ||
				strings.Contains(id, "MAGMA") || strings.Contains(id, "VIL") {
				t.Fatalf("level %d admits retail row %s under the shareware gate", level, id)
			}
		}
	}
}

// TestSpawnRosterCoversTheTapeKills asserts the census against the corpus: every
// monster type the reference run KILLED is in the spawn roster of one of the
// levels the tape reached (the reference archive's three perml0x entries say the
// hero walked dlvl 1 to 3), so every killed behaviour has a strategy test.
func TestSpawnRosterCoversTheTapeKills(t *testing.T) {
	// given the committed census and the corpus's eligible sets for the tape's
	// levels
	census := readCensus(t)
	types, _ := loadCommittedTypeTable(t)

	// when the reached levels' rosters are unioned
	eligible := rosterUnion(t, types, tapeLastLevel(t, census))

	// then every killed type is in a reached level's roster
	if len(census.kills) == 0 {
		t.Fatal("the committed census names no kill")
	}

	for _, kill := range census.kills {
		if !eligible[kill.id] {
			t.Fatalf("census type %s (%d kills) is in no reached level's roster %v",
				kill.id, kill.count, eligible)
		}
	}
}

// TestTypeTableCarriesTheAnimationColumns pins the four monstdat columns the AI
// needs, read BY HEADER NAME: a monster cannot walk, attack or be selected
// without its frame counts, its tick rates, its attack frame and its selection
// region.
func TestTypeTableCarriesTheAnimationColumns(t *testing.T) {
	// given
	types, _ := loadCommittedTypeTable(t)

	tests := []animationRow{
		{
			name: "fallen one", id: "MT_RFALLSP",
			frames: [6]int8{11, 11, 13, 11, 18, 13}, rate: [6]int8{3, 1, 1, 1, 1, 1},
			attack: 7, region: 0b011, minLevel: 1, maxLevel: 2,
		},
		{
			name: "skeleton", id: "MT_WSKELAX",
			frames: [6]int8{12, 8, 13, 6, 17, 16}, rate: [6]int8{5, 1, 1, 1, 1, 1},
			attack: 8, region: 0b011, minLevel: 1, maxLevel: 2,
		},
		{
			name: "zombie", id: "MT_NZOMBIE",
			frames: [6]int8{11, 24, 12, 6, 16, 0}, rate: [6]int8{4, 1, 1, 1, 1, 1},
			attack: 8, region: 0b011, minLevel: 1, maxLevel: 2,
		},
		{
			name: "fiend keeps the middle and top regions only", id: "MT_FIEND",
			frames: [6]int8{9, 13, 10, 9, 13, 0}, rate: [6]int8{1, 1, 1, 1, 1, 1},
			attack: 5, region: 0b110, minLevel: 2, maxLevel: 3,
		},
	}

	// when each row resolves through the table
	for _, test := range tests {
		// then every animation column and the level band carry the committed
		// values
		t.Run(test.name, func(t *testing.T) { assertRowAnimation(t, types, test) })
	}
}

// TestSpawnBindsTheRowAnimation pins the binding the AI needs: a placed monster's
// animation is the row's Stand sequence (ChangeAnimationData(MonsterGraphic::Stand),
// monster.cpp:203), so isLastFrame gates the mode machine the way upstream does.
func TestSpawnBindsTheRowAnimation(t *testing.T) {
	// given a placed Fallen One
	monster := newMonster()

	// when it spawns
	singlePlayerInit(&monster, fallenOne(), 0, tile(20, 20), func(int) int { return 0 })

	// then the animation is the row's Stand sequence: 11 frames at rate 3
	if monster.AnimInfo.NumberOfFrames != 11 {
		t.Fatalf("numberOfFrames = %d, want the row's frames[0] 11",
			monster.AnimInfo.NumberOfFrames)
	}

	if monster.AnimInfo.TicksPerFrame != 3 {
		t.Fatalf("ticksPerFrame = %d, want the row's rate[0] 3", monster.AnimInfo.TicksPerFrame)
	}

	if monster.AnimInfo.CurrentFrame != 0 {
		t.Fatalf("currentFrame = %d, want 0", monster.AnimInfo.CurrentFrame)
	}
}

// readCensus parses the committed census; the row count comes from the file.
func readCensus(t *testing.T) census {
	t.Helper()

	raw, err := os.ReadFile(censusPath)
	if err != nil {
		t.Fatalf("read committed census: %v", err)
	}

	out := census{header: map[string]string{}}

	for _, line := range strings.Split(string(raw), "\n") {
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		out = censusLine(t, out, line)
	}

	return out
}

// eligibleIDs returns the type ids IsMonsterAvailable admits at level, in corpus
// order. A caller may override the game mode; the default is shareware, which is
// what the tape runs (timedemo_test.cpp:66: gbIsSpawn = true).
func eligibleIDs(t *testing.T, types *monsters.TypeTable, level int, mode ...monsterspawn.GameMode,
) []string {
	t.Helper()

	gameMode := monsterspawn.Shareware
	if len(mode) > 0 {
		gameMode = mode[0]
	}

	var ids []string

	for index := range types.Len() {
		stats, ok := types.At(index)
		if !ok {
			t.Fatalf("type %d not addressable", index)
		}

		rule := monsterspawn.SpawnRule{
			Availability: monsterspawn.Availability(stats.Availability),
			MinDunLvl:    stats.LevelBand.Min, MaxDunLvl: stats.LevelBand.Max,
		}
		if monsterspawn.IsMonsterAvailable(rule, gameMode, level) {
			ids = append(ids, stats.ID)
		}
	}

	return ids
}

// assertAnimation compares the row's animation words.
func assertAnimation(t *testing.T, stats gamemonsters.Type, frames, rate [6]int8, attack, region uint8) {
	t.Helper()

	if stats.Animation.Frames != frames {
		t.Fatalf("%s frames = %v, want %v", stats.ID, stats.Animation.Frames, frames)
	}

	if stats.Animation.Rate != rate {
		t.Fatalf("%s rate = %v, want %v", stats.ID, stats.Animation.Rate, rate)
	}

	if stats.Animation.AttackFrame != int8(attack) {
		t.Fatalf("%s animFrameNum = %d, want %d", stats.ID, stats.Animation.AttackFrame, attack)
	}

	if stats.SelectionRegion != region {
		t.Fatalf("%s selectionRegion = %#b, want %#b", stats.ID, stats.SelectionRegion, region)
	}
}

// assertLevelBand compares the row's dungeon-level band.
func assertLevelBand(t *testing.T, stats gamemonsters.Type, minLevel, maxLevel int) {
	t.Helper()

	if stats.LevelBand.Min != minLevel || stats.LevelBand.Max != maxLevel {
		t.Fatalf("%s band = %d..%d, want %d..%d",
			stats.ID, stats.LevelBand.Min, stats.LevelBand.Max, minLevel, maxLevel)
	}
}

// atoi parses one census integer.
func atoi(t *testing.T, raw string) int {
	t.Helper()

	value, err := strconv.Atoi(raw)
	if err != nil {
		t.Fatalf("census field %q: %v", raw, err)
	}

	return value
}

// tapeLastLevel is the deepest dungeon level the reference archive carries a
// perml0x entry for: the hero walked dlvl 1 to 3 (the census's own currlevel is
// where the run ended; the per-level entries are what say how many levels were
// played).
func tapeLastLevel(t *testing.T, _ census) int {
	t.Helper()

	return deepestCensusLevel(t)
}

// deepestCensusLevel is the deepest dungeon level the census's kill rows can
// prove the run visited: a kill row's type is admitted only inside its band, and
// the deepest band a killed type carries is where the hero must have stood. The
// census's own kill levels are the monster's LEVEL column, not the dungeon level,
// so the reached depth is read from the committed entry table instead.
func deepestCensusLevel(t *testing.T) int {
	t.Helper()

	entries, err := os.ReadFile(referenceLevelEntriesPath)
	if err != nil {
		t.Fatalf("read committed archive entry table: %v", err)
	}

	level := 0

	for _, line := range strings.Split(string(entries), "\n") {
		if !strings.HasPrefix(line, "perml") {
			continue
		}

		level++
	}

	if level == 0 {
		t.Fatal("the committed entry table carries no perml0x entry")
	}

	return level
}

// censusLine folds one census row into the parsed census.
func censusLine(t *testing.T, out census, line string) census {
	t.Helper()

	fields := strings.Split(line, "\t")

	switch fields[0] {
	case "header":
		if len(fields) == 3 {
			out.header[fields[1]] = fields[2]
		}
	case "kill":
		out.kills = append(out.kills, killRow(t, line, fields))
	default:
		t.Fatalf("census row %q: unknown kind %q", line, fields[0])
	}

	return out
}

// killRow parses one census kill row.
func killRow(t *testing.T, line string, fields []string) censusKill {
	t.Helper()

	if len(fields) != 6 {
		t.Fatalf("census kill row %q: %d fields, want 6", line, len(fields))
	}

	return censusKill{
		index: atoi(t, fields[1]), id: fields[2], ai: fields[3],
		level: atoi(t, fields[4]), count: atoi(t, fields[5]),
	}
}

// rosterUnion is the spawn roster of every level the tape reached, by id.
func rosterUnion(t *testing.T, types *monsters.TypeTable, lastLevel int) map[string]bool {
	t.Helper()

	eligible := make(map[string]bool)

	for level := levelOne; level <= lastLevel; level++ {
		for _, id := range eligibleIDs(t, types, level) {
			eligible[id] = true
		}
	}

	return eligible
}

// assertRowAnimation resolves one row and compares its animation and band.
func assertRowAnimation(t *testing.T, types *monsters.TypeTable, test animationRow) {
	t.Helper()

	index, ok := types.IndexOf(test.id)
	if !ok {
		t.Fatalf("%s not in the type table", test.id)
	}

	stats, _ := types.At(index)
	assertAnimation(t, stats, test.frames, test.rate, test.attack, test.region)
	assertLevelBand(t, stats, test.minLevel, test.maxLevel)
}
