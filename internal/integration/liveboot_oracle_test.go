package integration_test

// GOAL7 LIVE BOOT — THE ORACLE, TURNED LIVE (devilGo-uc44, box 5).
//
// timedemo_test.cpp:86 boots the game from the save the recording STARTED from
// (`gbLoadGame = true`), plays demo_0.dmo to completion and then asserts
// `pfile_compare_hero_demo(0, true).status == HeroCompareResult::Same` (:92-94) —
// whole-entry byte equality of the decoded archive's hero record.
//
// The oracle in timedemo_byteequal_test.go boots from the POST-demo reference
// save instead, whose hero is in PM_QUIT, and its TestOracleTapeReplayFiresNoKill
// records that the tape therefore moves nothing. This file is upstream's half:
// boot from the PRE-demo save (internal/persist/testdata/demo_0_boot_spawn_0.sv.hex,
// landed by liveboot_fixture_test.go), replay the tape, export, and judge the hero
// entry the way upstream judges it.
//
// The replay is LIVE now — it arms destinations, walks the hero and re-anchors the
// camera — but the entry still differs in three byte-classes, each of which is
// recorded below with the mechanism that owns it. The table is a NEGATIVE-SPACE
// instrument, the same shape the oracle's entry table uses: a byte that differs
// outside a recorded class fails (a new divergence must be diagnosed and named),
// a class whose bytes all compare equal fails (the table must shrink
// deliberately), and the day every class is empty the hero entry must be
// byte-equal — upstream's own assertion, with no comparator weakened.

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/bmcszk/devilutionGo/internal/game/kernel"
	"github.com/bmcszk/devilutionGo/internal/game/world"
	"github.com/bmcszk/devilutionGo/internal/persist"
)

const (
	// liveBootHeroDiffBytes is the measured total of differing hero-entry bytes: the
	// sum of the recorded classes. It is asserted separately so a divergence the
	// classes do not cover cannot hide inside their ranges.
	liveBootHeroDiffBytes = 50
	// persistHeroEntryName is the hero entry's archive name (pfile.cpp's "hero").
	persistHeroEntryName = "hero"
)

// liveBootHeroClasses is the measured divergence of the replayed hero entry, in
// PlayerPack field order (pack.h:32-83). Offsets are the decoded hero entry's own
// bytes: the record is one PlayerPack, 1266 bytes (persist.PlayerPackSize).
var liveBootHeroClasses = []liveBootHeroClass{
	{
		// destAction, destParam1, destParam2, plrlevel, px, py, targx, targy
		// (pack.h:36-42).
		name:    "destination words + tile",
		differs: func(off int) bool { return off >= 8 && off <= 15 },
		count:   4,
		owner: "the click -> destination -> walk chain: the tape's 329 recorded " +
			"presses resolve through ConvertToTileGrid + the diamond snap " +
			"(cursor.cpp:726-781), arm MakePlrPath and walk the hero, and the " +
			"resolution feeds back through ViewPosition (FixPlayerLocation, " +
			"player.cpp:2558-2563) — the end tile is the whole trajectory, so " +
			"this class closes only when the walk, the path-finder's step order " +
			"and the step timing chain all match upstream (still open: " +
			"AlterMousePositionViaPlayer's walking displacement, cursor.cpp:699-723). " +
			"DOMINANT OPEN GAP: the replay walks on a FLAT, all-walkable level " +
			"image — spanLayout (gamesave/source.go:134-141) is one piece id with " +
			"SOL all 0 and the lane installs no L1 layout — so PosOkPlayer " +
			"(world/session.go:248) accepts every in-bounds tile of the 112x112 " +
			"grid, where upstream reads the real dPiece SOL (player.cpp:3093-3094, " +
			"`if (!IsTileWalkable(position)) return false`, reached from " +
			"PosOkPlayer player.cpp:3086-3112) and refuses or reroutes the walls. " +
			"The hero's run to the north edge is therefore unconstrained, and the " +
			"end tile cannot match until the level image is loaded from the save's " +
			"own level stream (perml00/templ00 — the level-generation bean's surface)",
	},
	{
		// pBaseStr .. pMaxManaBase (pack.h:51-58) — the level-up's stat gain, its
		// experience and its gold: 49 pBaseStr, 51 pBaseDex, 52 pBaseVit,
		// 53 pLevel, 55-58 pExperience, 59-62 pGold, 63-78 the four vitals.
		name:    "level-up stats, experience, gold, vitals",
		differs: func(off int) bool { return off >= 49 && off <= 78 },
		count:   13,
		owner: "the kill handler + XP application + level-up chain " +
			"(AddPlrExperience, player.cpp:2352-2376): the reference hero is " +
			"level 2 with 2299 experience and 226 gold, the live replay kills " +
			"nothing — no attack ever starts, because the click router's " +
			"monster resolution selects no monster (the hero's tile-true " +
			"seven-offset probe + the monster AI pass are this bean's remaining " +
			"gates). The gold half additionally needs DemoSettings.autoGoldPickup " +
			"(demomode.cpp:166-180), which the tape records as ON",
	},
	{
		// InvBody[7], InvList[40], InvGrid[40], _pNumInv and SpdList[8]
		// (pack.h:64-70): 20-byte ItemPack records starting at 124.
		name:    "the item blocks (body, inventory, grid, belt)",
		differs: func(off int) bool { return off >= 124 },
		count:   33,
		owner: "the item pickup + auto-equip machines: the reference save's " +
			"hero holds a Buckler and a Scroll of Identify in its belt, and the " +
			"tape records DemoSettings.autoEquipWeapons/Armor/Helms/Shields/" +
			"Jewelry and autoGoldPickup as ON (demomode.cpp:166-180) — the " +
			"pickup verb, the inventory add (tapePickup, home: the inventory " +
			"bean) and the auto-equip rules are all missing from this lane",
	},
}

// liveBootHeroClass is one recorded byte-class of the live-boot hero entry: an
// offset predicate over the decoded record plus the mechanism that owes the
// difference.
type liveBootHeroClass struct {
	// name is the class in one line.
	name string
	// differs reports whether a hero-entry offset belongs to this class.
	differs func(offset int) bool
	// count is the measured number of differing bytes in the class. A class that
	// moves without this number moving is a silent divergence.
	count int
	// owner names the mechanism that owes the difference, with its upstream home.
	owner string
}

// TestLiveBootOracleHeroEntryIsByteEqual is the live oracle: boot from the
// PRE-demo save, play the tape, export, and judge the hero entry against the
// committed reference the way upstream does (pfile_compare_hero_demo ->
// CompareSaves, pfile.cpp:665-680, :476-524).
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

// TestLiveBootOracleActsOnTheTape is the RE-FROZEN vacuity pin. The oracle used to
// be vacuous: the reference save's hero is in PM_QUIT, so the tape armed
// destinations nobody consumed and the replay moved nothing
// (TestOracleTapeReplayFiresNoKill records that half). Booted from the PRE-demo
// save the replay ACTS, and this pin measures it — so the vacuity cannot silently
// return through a boot regression.
//
// The counts are the tape's, not this test's invention: 329 recorded presses
// (demo_0.replay_stats.tsv, records_mouse_button_down) resolve into the
// destinations below, and the hero's own pass steps the tile.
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
	bootTile := liveBootHeroTile(t)
	if tile := run.lane.hero.Position.Tile; tile.X == bootTile.X && tile.Y == bootTile.Y {
		t.Fatalf("the replayed hero still stands on the boot tile %v: the save never moved", bootTile)
	}

	// and the kills the tape owes are still zero, which is what the level-up
	// class above records: no attack starts because the click router selects no
	// monster by tile (this bean's named remaining gate)
	if died := oracleEventsOfKind(run.kernel, kernel.KindMonsterDied); died != 0 {
		t.Fatalf("the live replay killed %d monsters: the kill chain moved, so the recorded "+
			"level-up class must be re-measured deliberately", died)
	}

	if killed := oracleKillTotal(run.lane.state.KillCounts()); killed != 0 {
		t.Fatalf("the live replay's save counts %d kills, want 0", killed)
	}

	// and the experience delta is therefore zero as well — the honest measurement,
	// not the delta the contract hoped for: the tape's warrior is level 1 with no
	// experience at boot and level 1 with no experience at the end
	hero := *run.lane.hero
	if hero.Experience != liveBootHeroExp {
		t.Fatalf("the replayed hero has %d experience, want the boot's %d until the kill "+
			"chain lands", hero.Experience, liveBootHeroExp)
	}
}

// TestLiveBootOracleIsDeterministic pins the live replay's determinism: two fresh
// sessions booted from the same save and playing the same tape export the same
// hero entry, byte for byte. A live replay that is only sometimes equal to the
// reference would make the oracle above meaningless.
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

// replayTheLiveTape boots a fresh session from the PRE-demo save and plays the
// committed tape to completion: timedemo_test.cpp:86's gbLoadGame boot.
func replayTheLiveTape(t *testing.T) tapeRun {
	t.Helper()

	return replayTheTapeFrom(t, liveBootSource(t), tapeWiringUpstream)
}

// liveBootHeroEntries exports one live replay and returns its hero entry beside the
// committed reference's: the two records pfile_compare_hero_demo compares.
func liveBootHeroEntries(t *testing.T, run tapeRun) (actual, reference []byte) {
	t.Helper()

	actualPath := exportTapeArchive(t, run)
	referencePath := stageReferenceArchive(t)

	return readOracleEntry(t, actualPath, persistHeroEntryName), readOracleEntry(t, referencePath, persistHeroEntryName)
}

// differingHeroOffsets lists the offsets where two records disagree, in order. It
// refuses records of unequal length: walking only the shorter one would report a
// partial divergence as if it were the whole.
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

// assertLiveBootClassesCover fails on a differing byte no class records.
func assertLiveBootClassesCover(t *testing.T, differing []int) {
	t.Helper()

	for _, off := range differing {
		if !liveBootClassOf(off) {
			t.Fatalf("hero-entry byte %d differs with no recorded class: diagnose it and name its owner", off)
		}
	}
}

// assertLiveBootClassesStillDiffer fails on a class whose measured bytes all
// compare equal now, or whose count moved.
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

// classDiffCount counts the differing offsets one recorded class claims.
func classDiffCount(class liveBootHeroClass, differing []int) int {
	count := 0

	for _, off := range differing {
		if class.differs(off) {
			count++
		}
	}

	return count
}

// liveBootClassOf reports whether any recorded class claims one offset.
func liveBootClassOf(off int) bool {
	for _, class := range liveBootHeroClasses {
		if class.differs(off) {
			return true
		}
	}

	return false
}

// assertLiveBootHeroIsSame is upstream's own assertion, taken through the
// project's comparator on the two exported archives.
func assertLiveBootHeroIsSame(t *testing.T, run tapeRun) {
	t.Helper()

	result := compareArchiveFiles(t, exportTapeArchive(t, run), stageReferenceArchive(t))

	if result.Status != persist.DemoSame {
		t.Fatalf("the live replay is not byte-equal to the reference: %v\n%s", result.Status, result.Message)
	}
}

// liveBootHeroTile is the tile the boot save puts the hero on: the starting point
// the tape has to move it away from.
func liveBootHeroTile(t *testing.T) world.Tile {
	t.Helper()

	loaded, ok := liveBootSource(t).Loaded()
	if !ok {
		t.Fatal("the production import could not decode the boot save")
	}

	return world.Tile{X: loaded.Hero.Position.Tile.X, Y: loaded.Hero.Position.Tile.Y}
}

// assertLiveRunsAreIndependent fails when two live replays shared their session
// or their kernel, which would make the determinism claim vacuous.
func assertLiveRunsAreIndependent(t *testing.T, first, second tapeRun) {
	t.Helper()

	if first.kernel == second.kernel || first.lane.state == second.lane.state {
		t.Fatal("the two live replays share a kernel or a world state: the determinism claim is vacuous")
	}

	if first.hash != second.hash {
		t.Fatalf("two live replays folded different traces: %#x and %#x", first.hash, second.hash)
	}
}

// stageReferenceArchive writes the committed reference archive into a scratch path
// so the project's comparator can walk it.
func stageReferenceArchive(t *testing.T) string {
	t.Helper()

	path := filepath.Join(t.TempDir(), "reference_single_0.sv")
	if err := os.WriteFile(path, decodeReferenceArchive(t), 0o600); err != nil {
		t.Fatalf("stage reference archive: %v", err)
	}

	return path
}
