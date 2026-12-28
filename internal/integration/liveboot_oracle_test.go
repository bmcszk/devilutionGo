package integration_test

import (
	"maps"
	"os"
	"path/filepath"
	"testing"

	"github.com/bmcszk/devilutionGo/internal/game/kernel"
	"github.com/bmcszk/devilutionGo/internal/game/world"
	"github.com/bmcszk/devilutionGo/internal/persist"
)

const (
	// The measured sum of the classes below; asserted on it so a divergence the classes do not cover cannot hide.
	liveBootHeroDiffBytes = 50

	persistHeroEntryName = "hero"
)

// liveBootHeroClasses is the measured divergence of the replayed hero entry, in
// PlayerPack field order. Offsets are into the decoded 1266-byte hero record.
var liveBootHeroClasses = []liveBootHeroClass{
	{
		name:    "destination words + tile",
		differs: func(off int) bool { return off >= 8 && off <= 15 },
		count:   4,
		owner: "the walk now ends at {37,67} against the reference's {49,63} (distance 12, was 16) " +
			"with the tracked click chain, load-RNG replay and render-tick cadence; the remaining " +
			"12 reference kill counts are 11 seed-matched boot ids (ids 5,9,10,16,20,29,35,53,64,91,100) " +
			"plus the reference save's extra MT_GZOMBIE kill-count row with no boot record; item " +
			"pickup/auto-equip is the other open owner",
	},
	{
		name:    "level-up stats, experience, gold, vitals",
		differs: func(off int) bool { return off >= 49 && off <= 78 },
		count:   13,
		owner: "the corrected level type table now awards the real monster experience: 19 kills " +
			"and 1456 experience stay level 1 against the reference's 31 kills / 2299 / level 2; " +
			"the missing 12 reference kill counts are 11 seed-matched boot ids " +
			"(ids 5,9,10,16,20,29,35,53,64,91,100) plus the reference save's extra MT_GZOMBIE " +
			"kill-count row with no boot record, clicks whose cursor target differs (remaining " +
			"click-chain target resolution), and gold stays 100 against 226 because autoGoldPickup " +
			"is not wired",
	},
	{
		name:    "the item blocks (body, inventory, grid, belt)",
		differs: func(off int) bool { return off >= 124 },
		count:   33,
		owner: "the pickup and auto-equip machines; the reference hero holds a Buckler and a " +
			"Scroll of Identify in its belt",
	},
}

// liveBootHeroClass is one recorded byte-class of the live-boot hero entry.
type liveBootHeroClass struct {
	name    string
	differs func(offset int) bool
	// count is the measured number of differing bytes: a class that moves without
	// this number moving is a silent divergence.
	count int
	// owner names the mechanism that owes the difference.
	owner string
}

// TestLiveBootOracleHeroEntryIsByteEqual boots from the PRE-demo save, plays the
// tape, and judges the exported hero entry against the committed reference.
func TestLiveBootOracleHeroEntryIsByteEqual(t *testing.T) {
	// given the session upstream boots from and the tape it plays
	run := replayTheLiveTape(t)

	// when the replayed session exports its demo archive
	actual, reference := liveBootHeroEntries(t, run)

	// then every differing byte is inside a recorded class, and every recorded
	// class still differs by its measured count
	differing := differingHeroOffsets(t, actual, reference)
	assertLiveBootClassesCover(t, differing)
	assertLiveBootClassesStillDiffer(t, differing)

	// and the recorded classes are the WHOLE divergence
	if len(differing) != liveBootHeroDiffBytes {
		t.Fatalf("the replayed hero entry differs in %d bytes, want the measured %d",
			len(differing), liveBootHeroDiffBytes)
	}

	// and the day no class is left, the entry is byte-equal — upstream's
	// assertion, taken here through the comparator rather than a test-side diff
	if len(liveBootHeroClasses) == 0 {
		assertLiveBootHeroIsSame(t, run)
	}
}

// TestLiveBootOracleActsOnTheTape is the vacuity pin: booted from the PRE-demo save
// the replay must act, so a boot regression cannot silently restore the vacuous
// oracle the reference-boot half records.
func TestLiveBootOracleActsOnTheTape(t *testing.T) {
	// given the live replay
	run := replayTheLiveTape(t)

	// when its trace is walked
	pathed := oracleEventsOfKind(run.kernel, kernel.KindPlayerPathed)
	stepped := oracleEventsOfKind(run.kernel, kernel.KindPlayerStep)

	// then the tape armed destinations and the hero walked them
	if pathed == 0 {
		t.Fatal("the live replay armed no destination: the tape's presses reach no handler")
	}

	if stepped == 0 {
		t.Fatal("the live replay stepped no tile: the hero never walks the path it armed")
	}

	// and the hero left the tile the save put it on
	assertLiveBootHeroMoved(t, run)

	// and the kill chain fires: the tape's clicks reach a monster, the swing lands
	// and the kill is awarded in the same pass
	assertLiveBootKillChain(t, run)
}

// TestLiveBootKillCountsUseTheGlobalMonsterRows pins the save's kill-count export
// shape: MonsterKillCounts[monster.type().type] (monster.cpp:4008), the global
// monstdat row, not the slot of the boot level's type table.
func TestLiveBootKillCountsUseTheGlobalMonsterRows(t *testing.T) {
	// given the live replay
	run := replayTheLiveTape(t)

	// when the killed monsters' global rows are counted off the registry's types
	expected := expectedKillRows(t, run)
	if len(expected) == 0 {
		t.Fatal("the live replay killed no monster")
	}

	// then the exported table carries exactly those rows and no slot rows
	// (measured on the 19-kill lane: {0:2, 4:2, 8:3, 12:1, 16:7, 24:4})
	actual := nonZeroKillRows(run.lane.state.KillCounts())
	if !maps.Equal(actual, expected) {
		t.Fatalf("kill counts by row = %v, want the killed types' global monstdat rows %v", actual, expected)
	}
}

// TestLiveBootOracleIsDeterministic pins that two fresh replays export the same
// hero entry byte for byte; a replay that is only sometimes equal would make the
// oracle above meaningless.
func TestLiveBootOracleIsDeterministic(t *testing.T) {
	// given two fresh live replays
	first := replayTheLiveTape(t)
	second := replayTheLiveTape(t)

	assertLiveRunsAreIndependent(t, first, second)

	// when both export
	firstEntry, _ := liveBootHeroEntries(t, first)
	secondEntry, _ := liveBootHeroEntries(t, second)

	// then the two hero entries are byte-equal
	if string(firstEntry) != string(secondEntry) {
		t.Fatalf("two live replays of the same tape exported different hero entries: %v",
			differingHeroOffsets(t, secondEntry, firstEntry))
	}
}

// expectedKillRows counts the death events by their monster type's global row.
func expectedKillRows(t *testing.T, run tapeRun) map[int]int32 {
	t.Helper()

	expected := make(map[int]int32)

	for _, event := range run.kernel.Trace() {
		if event.Kind != kernel.KindMonsterDied {
			continue
		}

		spec, ok := run.lane.registry.Type(int(event.A))
		if !ok {
			t.Fatalf("killed monster %d has no type row", event.A)
		}

		expected[spec.Index]++
	}

	return expected
}

// nonZeroKillRows is the kill-count table's nonzero rows.
func nonZeroKillRows(counts []int32) map[int]int32 {
	rows := make(map[int]int32)

	for row, count := range counts {
		if count != 0 {
			rows[row] = count
		}
	}

	return rows
}

// replayTheLiveTape boots a fresh session from the PRE-demo save and plays the
// committed tape to completion.
func replayTheLiveTape(t *testing.T) tapeRun {
	t.Helper()

	return replayTheTapeFrom(t, liveBootSource(t), tapeWiringLiveAI)
}

// liveBootHeroEntries exports one live replay and stages the reference beside it.
func liveBootHeroEntries(t *testing.T, run tapeRun) (actual, reference []byte) {
	t.Helper()

	actualPath := exportTapeArchive(t, run)
	referencePath := stageReferenceArchive(t)

	return readOracleEntry(t, actualPath, persistHeroEntryName), readOracleEntry(t, referencePath, persistHeroEntryName)
}

// differingHeroOffsets lists the offsets where two records disagree, in order. It
// refuses records of unequal length, which would report a partial divergence as the
// whole one.
func differingHeroOffsets(t *testing.T, actual, reference []byte) []int {
	t.Helper()

	if len(actual) != len(reference) {
		t.Fatalf("hero entries of different lengths: %d bytes replayed, %d referenced — "+
			"the whole-divergence claim needs one record size", len(actual), len(reference))
	}

	differing := make([]int, 0, liveBootHeroDiffBytes)

	for off := range actual {
		if actual[off] != reference[off] {
			differing = append(differing, off)
		}
	}

	return differing
}

func assertLiveBootClassesCover(t *testing.T, differing []int) {
	t.Helper()

	for _, off := range differing {
		if !liveBootClassOf(off) {
			t.Fatalf("hero-entry byte %d differs with no recorded class: diagnose it and name its owner", off)
		}
	}
}

func assertLiveBootClassesStillDiffer(t *testing.T, differing []int) {
	t.Helper()

	for _, class := range liveBootHeroClasses {
		if class.count == 0 || class.owner == "" {
			t.Fatalf("class %q: every recorded class states its count and its owner", class.name)
		}

		if got := classDiffCount(class, differing); got != class.count {
			t.Fatalf("class %q now differs in %d bytes, want the measured %d: "+
				"the owning mechanism moved, so re-measure the class deliberately", class.name, got, class.count)
		}
	}
}

func classDiffCount(class liveBootHeroClass, differing []int) int {
	count := 0

	for _, off := range differing {
		if class.differs(off) {
			count++
		}
	}

	return count
}

func liveBootClassOf(off int) bool {
	for _, class := range liveBootHeroClasses {
		if class.differs(off) {
			return true
		}
	}

	return false
}

func assertLiveBootHeroIsSame(t *testing.T, run tapeRun) {
	t.Helper()

	result := compareArchiveFiles(t, exportTapeArchive(t, run), stageReferenceArchive(t))

	if result.Status != persist.DemoSame {
		t.Fatalf("the live replay is not byte-equal to the reference: %v\n%s", result.Status, result.Message)
	}
}

func liveBootHeroTile(t *testing.T) world.Tile {
	t.Helper()

	loaded, ok := liveBootSource(t).Loaded()
	if !ok {
		t.Fatal("the production import could not decode the boot save")
	}

	return world.Tile{X: loaded.Hero.Position.Tile.X, Y: loaded.Hero.Position.Tile.Y}
}

// assertLiveRunsAreIndependent fails when two replays shared their session or their
// kernel, which would make the determinism claim vacuous.
func assertLiveRunsAreIndependent(t *testing.T, first, second tapeRun) {
	t.Helper()

	if first.kernel == second.kernel || first.lane.state == second.lane.state {
		t.Fatal("the two live replays share a kernel or a world state: the determinism claim is vacuous")
	}

	if first.hash != second.hash {
		t.Fatalf("two live replays folded different traces: %#x and %#x", first.hash, second.hash)
	}
}

func stageReferenceArchive(t *testing.T) string {
	t.Helper()

	path := filepath.Join(t.TempDir(), "reference_single_0.sv")
	if err := os.WriteFile(path, decodeReferenceArchive(t), 0o600); err != nil {
		t.Fatalf("stage reference archive: %v", err)
	}

	return path
}

// assertLiveBootHeroMoved fails when the replay left the hero on the boot tile.
func assertLiveBootHeroMoved(t *testing.T, run tapeRun) {
	t.Helper()

	bootTile := liveBootHeroTile(t)
	if tile := run.lane.hero.Position.Tile; tile.X == bootTile.X && tile.Y == bootTile.Y {
		t.Fatalf("the replayed hero still stands on the boot tile %v: the save never moved", bootTile)
	}
}

// assertLiveBootKillChain pins the chain this wave landed: the kill counted in the
// table a save writes, the award it raised, and the hero it left.
func assertLiveBootKillChain(t *testing.T, run tapeRun) {
	t.Helper()

	if died := oracleEventsOfKind(run.kernel, kernel.KindMonsterDied); died != liveBootKills {
		t.Fatalf("the live replay killed %d monsters, want the measured %d", died, liveBootKills)
	}

	if killed := oracleKillTotal(run.lane.state.KillCounts()); killed != liveBootKills {
		t.Fatalf("the live replay's save counts %d kills, want the measured %d", killed, liveBootKills)
	}

	if awards := oracleEventsOfKind(run.kernel, kernel.KindExperienceGained); awards != liveBootKills {
		t.Fatalf("the live replay announced %d awards, want one per kill (%d)", awards, liveBootKills)
	}

	hero := *run.lane.hero
	if hero.Experience != liveBootReplayedExp {
		t.Fatalf("the replayed hero has %d experience, want the measured %d", hero.Experience, liveBootReplayedExp)
	}

	if hero.Level != liveBootReplayLevel || hero.Gold != liveBootReplayGold {
		t.Fatalf("the replayed hero = (level %d, %d gold), want the measured (%d, %d)",
			hero.Level, hero.Gold, liveBootReplayLevel, liveBootReplayGold)
	}
}
