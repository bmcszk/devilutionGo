package integration_test

import (
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/bmcszk/devilutionGo/internal/game/kernel"
	"github.com/bmcszk/devilutionGo/internal/persist"
)

// oracleDemoNumber is the demo the committed fixture plays.
const oracleDemoNumber = 0

// The saved warrior's committed end state: character level 2 with 2299 experience,
// 226 gold, on dungeon level 1 with 31 kill rows.
const (
	oracleHeroLevel        = 2
	oracleHeroExperience   = 2299
	oracleHeroGold         = 226
	oracleHeroDungeonLevel = 1
	oracleHeroName         = "timedemo"
	oracleLoadedKillTotal  = 31
)

const (
	// oracleOwnerGameStream is the game entry's recorded reason.
	oracleOwnerGameStream = "the RNG stream decision + level-generation bean + stores feature " +
		"(demo_0.import_export_diff_keys.tsv)"
	// oracleOwnerNoCopy is the absent-entries reason.
	oracleOwnerNoCopy = "the demo writer composes a fresh archive instead of copying the source save " +
		"(the PRE-demo save is committed: internal/persist/testdata/demo_0_boot_spawn_0.sv.hex)"
)

// oracleDiffEntryOwners is the negative-space instrument: an entry that differs
// without a row here fails, and a row whose entry now compares equal fails too. The
// day it is empty, CompareSaves must report Same.
var oracleDiffEntryOwners = map[string]string{
	persist.GameEntryName: oracleOwnerGameStream,
	"additionalMissiles":  oracleOwnerNoCopy,
	"perml00":             oracleOwnerNoCopy,
	"perml01":             oracleOwnerNoCopy,
	"perml02":             oracleOwnerNoCopy,
}

// oracleDiffLine is one CompareSaves diff line; the entry name is all this oracle
// needs from it, and the wording is matched exactly so an unexpected comparator
// message fails instead of being absorbed.
var oracleDiffLine = regexp.MustCompile(
	`^file "([^"]+)" (?:has different content\.|is different size\. Expected: \d+ Actual: \d+)$`)

// TestOracleZeroTickExportIsByteEqual is Part A: the import/export path is
// byte-exact for every entry the port's writer owns.
func TestOracleZeroTickExportIsByteEqual(t *testing.T) {
	// given the committed reference save staged under the name the demo comparison
	// looks for, and a session hydrated from it by the production import
	dir := stageOracleReference(t)
	live := hydrateFromSpan(t, referenceSource(t))

	// when the session exports with ZERO ticks played, through the project's own demo
	// comparison
	result := compareOracleDemo(t, dir, live)

	// then the hero entry — the record, its spell levels and its packed item block —
	// is byte-equal
	assertOracleEntryEqual(t, dir, persist.HeroEntryName)

	// and the only entries still differing are the recorded ones, each with a
	// named owner, in both directions
	assertOnlyRecordedEntriesDiffer(t, result)
}

// TestOracleTapeReplayIsByteEqual is Part B: the replay determinism oracle.
func TestOracleTapeReplayIsByteEqual(t *testing.T) {
	// given two FRESH sessions, each hydrated from the same reference save by its
	// own kernel, its own grids and its own registries
	first := replayTheTape(t)
	second := replayTheTape(t)

	assertOracleRunsAreIndependent(t, first, second)

	// when both play the committed tape to completion and export
	firstPath := exportTapeArchive(t, first)
	secondPath := exportTapeArchive(t, second)

	// then the two archives are byte-equal WHOLE
	assertArchivesAreByteEqual(t, firstPath, secondPath)

	// and the save both runs produced carries the tape's hero, whose facts are
	// frozen by assertOracleSavedHero
	assertOracleSavedHero(t, first)
}

// TestOracleTapeReplayFiresNoKill pins the measured reason the reference-boot half
// moves nothing, so the vacuity cannot hide behind a green test: the hero the tape
// arms destinations for is the reference save's PM_QUIT hero, whose CheckNewPath
// guards never pass, so no damage draw, drop roll or experience award runs.
//
// It records the REFERENCE-BOOT half only; the live-boot oracle
// (liveboot_oracle_test.go's TestLiveBootOracleActsOnTheTape) measures the other
// boot, where the same tape acts. It fails the day this boot starts moving the save,
// which is the signal to drop the half and the entry table's missile/perm owners.
func TestOracleTapeReplayFiresNoKill(t *testing.T) {
	// given the committed tape replayed from the reference save, and the same tape
	// replayed with the per-kill re-anchor left out
	run := replayTheTape(t)
	mutant := replayTheTapeWired(t, tapeWiringNoKillReseed)

	// when the faithful run's trace is walked
	died := oracleEventsOfKind(run.kernel, kernel.KindMonsterDied)
	// then it killed nothing: no death event left it
	if died != 0 {
		t.Fatalf("the replay fired %d monster-death events: the tape now acts, so Part B is no longer vacuous", died)
	}

	// and the kill draw's own mutant is inert: it folded the same trace
	if mutant.hash != run.hash {
		t.Fatalf("the no-reseed mutant folded %#x, want the faithful %#x: a draw now reaches the trace",
			mutant.hash, run.hash)
	}

	// and exports the same archive, byte for byte
	assertArchivesAreByteEqual(t, exportTapeArchive(t, mutant), exportTapeArchive(t, run))
}

// TestOracleProbeOneSeedFlipReddens is the mutation probe: Part B must be able to
// fail. The flipped value is RndItemSeed, the anchor the per-kill re-anchor reads,
// so a one-word flip has to surface in the export.
func TestOracleProbeOneSeedFlipReddens(t *testing.T) {
	// given the faithful replay and the same replay with one monster's drop seed
	// moved by one
	faithful := replayTheTape(t)
	probe := replayTheTape(t)

	flipOneMonstersDropSeed(t, probe)

	// when both archives are compared whole
	result := compareArchiveFiles(t, exportTapeArchive(t, probe), exportTapeArchive(t, faithful))

	// then the comparison reds: the oracle reads the monsters, not their names
	if result.Status == persist.DemoSame {
		t.Fatal("the one-seed probe compared Same: the whole-archive comparison does not read the saved monsters")
	}

	// and the divergence is the game stream, which carries the monster block
	differing := oracleDiffEntries(t, result.Message)
	if _, named := differing[persist.GameEntryName]; !named {
		t.Fatalf("the probe's divergence is not in the game stream: %v", result.Message)
	}
}

func flipOneMonstersDropSeed(t *testing.T, run tapeRun) {
	t.Helper()

	for id := range run.lane.registry.Count() {
		monster, ok := run.lane.registry.At(id)
		if !ok {
			continue
		}

		monster.RndItemSeed++

		return
	}

	t.Fatal("the replay's registry carries no monster whose drop seed can move")
}

func oracleEventsOfKind(k *kernel.Kernel, kind kernel.Kind) int {
	count := 0

	for _, event := range k.Trace() {
		if event.Kind == kind {
			count++
		}
	}

	return count
}

// assertOracleSavedHero pins the facts the saved warrior carries. All of them arrive
// from the save the oracle boots from, not from the replay
// (TestOracleTapeReplayFiresNoKill records why).
func assertOracleSavedHero(t *testing.T, run tapeRun) {
	t.Helper()

	hero := *run.lane.hero

	if hero.Level != oracleHeroLevel {
		t.Fatalf("the saved hero's character level = %d, want %d: the tape levels the warrior", hero.Level, oracleHeroLevel)
	}

	if hero.Experience != oracleHeroExperience {
		t.Fatalf("the saved hero's experience = %d, want the tape's %d", hero.Experience, oracleHeroExperience)
	}

	if hero.Gold != oracleHeroGold {
		t.Fatalf("the saved hero's gold = %d, want the tape's %d", hero.Gold, oracleHeroGold)
	}

	// the dungeon level word is its own, and the tape plays Cathedral 1 throughout
	if hero.PlrLevel != oracleHeroDungeonLevel {
		t.Fatalf("the saved hero's dungeon level = %d, want %d", hero.PlrLevel, oracleHeroDungeonLevel)
	}

	if name := string(hero.Name[:]); !strings.HasPrefix(name, oracleHeroName) {
		t.Fatalf("the saved hero's name = %q, want the fixture's %q", name, oracleHeroName)
	}

	if killed := oracleKillTotal(run.lane.state.KillCounts()); killed != oracleLoadedKillTotal {
		t.Fatalf("the save's monster-kill total = %d, want the loaded save's %d", killed, oracleLoadedKillTotal)
	}
}

// assertOracleRunsAreIndependent fails when the two replays shared their kernel or
// their world state, which would make the determinism claim vacuous.
func assertOracleRunsAreIndependent(t *testing.T, first, second tapeRun) {
	t.Helper()

	if first.kernel == second.kernel {
		t.Fatal("the two replays share one kernel: the determinism claim is vacuous")
	}

	if first.lane.state == second.lane.state {
		t.Fatal("the two replays share one world state: the determinism claim is vacuous")
	}

	// and both folded the committed trace, so both really played the tape
	for _, run := range []tapeRun{first, second} {
		if run.hash != tapePinTraceHash {
			t.Fatalf("trace hash = %#x, want the committed %#x", run.hash, tapePinTraceHash)
		}

		if run.stats.Ticks != tapePinPasses {
			t.Fatalf("replay passes = %d, want the tape's %d", run.stats.Ticks, tapePinPasses)
		}
	}
}

// assertOnlyRecordedEntriesDiffer pins Part A's entry verdict: the differing set is
// exactly the recorded table, and the whole-archive status follows from it.
func assertOnlyRecordedEntriesDiffer(t *testing.T, result persist.HeroCompareResult) {
	t.Helper()

	got := oracleDiffEntries(t, result.Message)

	assertEveryDiffIsRecorded(t, got)
	assertNoRecordedDiffClosed(t, got)

	wantStatus := persist.DemoDifference
	if len(oracleDiffEntryOwners) == 0 {
		wantStatus = persist.DemoSame
	}

	if result.Status != wantStatus {
		t.Fatalf("whole-archive CompareSaves status = %v, want %v with %d recorded entries",
			result.Status, wantStatus, len(oracleDiffEntryOwners))
	}
}

func assertEveryDiffIsRecorded(t *testing.T, got map[string]struct{}) {
	t.Helper()

	for _, entry := range sortedOracleEntries(got) {
		owner, recorded := oracleDiffEntryOwners[entry]
		if !recorded {
			t.Fatalf("entry %q differs with no recorded owner: a new divergence must be diagnosed and named", entry)
		}

		if owner == "" {
			t.Fatalf("entry %q has an empty owner: every recorded deviation names its home", entry)
		}
	}
}

func assertNoRecordedDiffClosed(t *testing.T, got map[string]struct{}) {
	t.Helper()

	for _, entry := range sortedOracleEntries(oracleDiffEntryOwners) {
		if _, differs := got[entry]; !differs {
			t.Fatalf("recorded differing entry %q now compares equal: shrink the oracle's table deliberately", entry)
		}
	}
}

func assertOracleEntryEqual(t *testing.T, dir, entry string) {
	t.Helper()

	ns := persist.SaveNamespace{Spawn: true}

	reference, err := ns.SavePath(dir, 0, persist.DemoReferencePrefix(oracleDemoNumber))
	if err != nil {
		t.Fatalf("reference path: %v", err)
	}

	actual, err := ns.SavePath(dir, 0, persist.DemoActualPrefix(oracleDemoNumber))
	if err != nil {
		t.Fatalf("actual path: %v", err)
	}

	referenceData := readOracleEntry(t, reference, entry)
	actualData := readOracleEntry(t, actual, entry)

	if len(referenceData) != len(actualData) {
		t.Fatalf("entry %q is %d bytes, want the reference's %d", entry, len(actualData), len(referenceData))
	}

	for i := range referenceData {
		if referenceData[i] != actualData[i] {
			t.Fatalf("entry %q differs at byte %d: actual %#02x, reference %#02x",
				entry, i, actualData[i], referenceData[i])
		}
	}
}

func readOracleEntry(t *testing.T, path, entry string) []byte {
	t.Helper()

	data, err := persist.ReadArchiveEntry(persist.LegacySVStore{Path: path, Mode: referenceMode}, entry)
	if err != nil {
		t.Fatalf("read %q of %s: %v", entry, filepath.Base(path), err)
	}

	return data
}

func oracleDiffEntries(t *testing.T, message string) map[string]struct{} {
	t.Helper()

	entries := make(map[string]struct{})

	for _, line := range strings.Split(message, "\n") {
		if line == "" {
			continue
		}

		match := oracleDiffLine.FindStringSubmatch(line)
		if match == nil {
			t.Fatalf("unexpected comparator line %q: the oracle reads entry names only", line)
		}

		entries[match[1]] = struct{}{}
	}

	return entries
}

func sortedOracleEntries[V any](set map[string]V) []string {
	names := make([]string, 0, len(set))
	for name := range set {
		names = append(names, name)
	}

	slices.Sort(names)

	return names
}

func oracleKillTotal(counts []int32) int {
	total := 0
	for _, count := range counts {
		total += int(count)
	}

	return total
}

func stageOracleReference(t *testing.T) string {
	t.Helper()

	dir := t.TempDir()

	path, err := persist.SaveNamespace{Spawn: true}.SavePath(dir, 0, persist.DemoReferencePrefix(oracleDemoNumber))
	if err != nil {
		t.Fatalf("reference path: %v", err)
	}

	if err := os.WriteFile(path, decodeReferenceArchive(t), 0o600); err != nil {
		t.Fatalf("stage reference archive: %v", err)
	}

	return dir
}

// compareOracleDemo runs the project's demo comparison over the zero-tick export.
func compareOracleDemo(t *testing.T, dir string, live *pinSession) persist.HeroCompareResult {
	t.Helper()

	result, err := persist.CompareHeroDemo(
		persist.SaveNamespace{Spawn: true}, dir, 0, oracleDemoNumber,
		persist.CompareOptions{LevelCount: persist.LevelsDiablo},
		func(path string) error {
			return persist.WriteHeroDemoArchive(path, referenceMode, live.saveRequest(t))
		},
	)
	if err != nil {
		t.Fatalf("CompareHeroDemo: %v", err)
	}

	return result
}

func assertArchivesAreByteEqual(t *testing.T, actual, reference string) {
	t.Helper()

	result := compareArchiveFiles(t, actual, reference)

	if result.Status != persist.DemoSame {
		t.Fatalf("the two replays saved different archives: %v\n%s", result.Status, result.Message)
	}
}

func compareArchiveFiles(t *testing.T, actual, reference string) persist.HeroCompareResult {
	t.Helper()

	result, err := persist.CompareSaves(
		persist.LegacySVStore{Path: actual, Mode: referenceMode},
		persist.LegacySVStore{Path: reference, Mode: referenceMode},
		persist.CompareOptions{LevelCount: persist.LevelsDiablo},
	)
	if err != nil {
		t.Fatalf("CompareSaves: %v", err)
	}

	return result
}
