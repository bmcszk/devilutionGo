package integration_test

// GOAL7 — THE TIMEDEMO BYTE-EQUAL ORACLE (devilGo-uc44, box 5).
//
// Upstream's end-state check is test/timedemo_test.cpp:94-95: boot the committed
// reference save with gbLoadGame, play demo_0.dmo to completion, then assert
// `pfile_compare_hero_demo(0, true).status == HeroCompareResult::Same`
// (pfile.cpp:665-680). That comparison is WHOLE-ENTRY BYTE EQUALITY of the decoded
// archive entries (pfile.cpp:476-524, CompareSaves) — no hashes, no per-field
// tolerance — so this file splits the oracle into its two independent halves and
// judges both with the project's OWN comparator, never a test-side diff:
//
//	Part A — zero-tick equality (TestOracleZeroTickExportIsByteEqual): hydrate a
//	         session from the committed reference save and export it with ZERO ticks
//	         played. CompareSaves walks that export against the reference, so every
//	         entry the port's writer owns must come back byte-for-byte: the whole
//	         import/export path, the light grids included.
//
//	Part B — replay determinism (TestOracleTapeReplayIsByteEqual): play demo_0.dmo
//	         to completion on TWO fresh hydrated sessions, in-process and
//	         sequentially, and compare the two exports WHOLE. This is upstream's own
//	         determinism proof class — the same tape on the same save must save the
//	         same bytes.
//
// A mutation probe (TestOracleProbeOneSeedFlipReddens) keeps Part B honest: the
// same replay with ONE monster's saved RndItemSeed moved by one must NOT compare
// equal, so a Same verdict is a measured fact about the draws rather than a
// tautology. (The contract's suggested aiSeed re-anchor lever exists —
// reanchorForLockstep, driver.go:243-254 — but it is Multiplayer-gated and
// draw-neutral, hence inert for a single-player no-draw replay; see the bean.)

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

// oracleDemoNumber is the demo the committed fixture plays
// (timedemo_test.cpp:64, `const int demoNumber = 0`).
const oracleDemoNumber = 0

// The saved warrior's committed end state, measured by this oracle's first GREEN
// run. The tape is named WarriorLevel1to2 and its warrior is character level 2 with
// 2299 experience, 226 gold, standing on dungeon level 1 with 31 monsters in the
// save's MonsterKillCounts rows — the end-of-demo state of the reference save the
// oracle boots from (see TestOracleTapeReplayFiresNoKill for why the replay itself
// moves none of it today).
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
	oracleOwnerNoCopy = "pfile.cpp:674 CopySaveFile: the demo writer composes a fresh archive " +
		"(the PRE-demo save is committed: internal/persist/testdata/demo_0_boot_spawn_0.sv.hex)"
)

// oracleDiffEntryOwners is the archive entries this oracle still expects to
// differ, each with the reason it is not byte-equal yet. CompareSaves walks
// hero, game, additionalMissiles and one entry per perm level
// (pfile.cpp:473-484); every other entry is absent from both archives and is
// skipped, so this table IS the whole-archive verdict.
//
// It is a NEGATIVE-SPACE instrument in both directions: an entry that differs
// without a row here fails (a new divergence must be recorded, never absorbed),
// and a row whose entry now compares equal fails too (the table must shrink
// deliberately as the owning wave lands). The day it is empty, CompareSaves must
// report Same — upstream's own assertion.
var oracleDiffEntryOwners = map[string]string{
	// The game stream: the reference's monster CONTENT is not re-rollable without
	// the level-generation wave's population pass, and the store stock is the
	// stores feature's. Every differing memory-map key is already pinned by name in
	// demo_0.import_export_diff_keys.tsv (the RNG stream decision, the
	// level-generation bean, the stores feature).
	persist.GameEntryName: oracleOwnerGameStream,

	// The entries pfile_write_hero_demo INHERITS instead of writing: upstream
	// copies the source save first and rewrites only hero and game
	// (pfile.cpp:674-676, `CopySaveFile(gSaveNumber, actualSavePath)` then
	// `SaveWriter saveWriter(actualSavePath)`), so the missile stream and the perm
	// level streams of the source survive verbatim. This port's demo writer composes
	// a fresh archive, so they are absent. Closing them needs the copy mechanic AND
	// the pre-demo source save (spawn_0.sv) as a committed fixture, which this slice
	// does not own — recorded as the oracle's one open entry set.
	"additionalMissiles": oracleOwnerNoCopy,
	"perml00":            oracleOwnerNoCopy,
	"perml01":            oracleOwnerNoCopy,
	"perml02":            oracleOwnerNoCopy,
}

// oracleDiffLine is one CompareSaves diff line (pfile.cpp:505-508): the entry name
// is all this oracle needs from it, and the wording is matched exactly so an
// unexpected comparator message fails instead of being absorbed.
var oracleDiffLine = regexp.MustCompile(
	`^file "([^"]+)" (?:has different content\.|is different size\. Expected: \d+ Actual: \d+)$`)

// TestOracleZeroTickExportIsByteEqual is Part A: the import/export path is
// byte-exact for every entry the port's writer owns.
func TestOracleZeroTickExportIsByteEqual(t *testing.T) {
	// given the committed reference save staged under the name the demo comparison
	// looks for, and a session hydrated from it by the production import
	dir := stageOracleReference(t)
	live := hydrateFromSpan(t, referenceSource(t))

	// when the session exports with ZERO ticks played, through upstream's own demo
	// comparison (pfile.cpp:665-680)
	result := compareOracleDemo(t, dir, live)

	// then the hero entry — the whole import/export path for the hero record, its
	// spell levels and its packed item block — is byte-equal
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

	// then the two archives are byte-equal WHOLE (pfile.cpp:476-524)
	assertArchivesAreByteEqual(t, firstPath, secondPath)

	// and the save both runs produced carries the tape's hero, whose facts are
	// frozen by assertOracleSavedHero
	assertOracleSavedHero(t, first)
}

// TestOracleTapeReplayFiresNoKill pins the MEASURED reason THIS half of the oracle
// (Part B, booted from the POST-demo reference save) moves nothing, so the vacuity
// cannot hide behind a green test.
//
// The replay fires no kill and steps nothing: the tape's 329 recorded presses reach
// a handler and arm a destination, but the hero they arm it for is the reference
// save's PM_QUIT hero, whose CheckNewPath guards (player.cpp:1119, :1192) never
// pass, so the path is never walked, nothing attacks or picks anything up, and no
// damage draw, drop roll or experience award runs. The proof that no state-bearing
// draw happens is the mutant: dropping the per-kill re-anchor (monster.cpp:4013-4015
// SetRndSeed(monster.rndItemSeed)) changes NEITHER the trace nor the archive.
//
// RE-FROZEN (the live-boot wave, bean uc44 box 5). The upstream boot upstream
// actually uses — `gbLoadGame = true` from the PRE-demo save (timedemo_test.cpp:86)
// — now EXISTS as a committed fixture and is replayed by
// liveboot_oracle_test.go's TestLiveBootOracleActsOnTheTape, which measures the
// opposite: the same tape arms destinations, walks the hero and leaves the boot
// tile. So this pin no longer describes the oracle's whole behaviour; it records
// the REFERENCE-BOOT half, whose PM_QUIT hero makes the hero-entry equality
// between two reference-booted runs a determinism claim rather than a fidelity
// claim. It fails the day this boot starts moving the save, which is the signal to
// drop the half (and the entry table's `additionalMissiles`/`perml*` owners) rather
// than to absorb it.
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

// TestOracleProbeOneSeedFlipReddens is the mutation probe: Part B MUST be able to
// fail. The faithful replay and the same replay with ONE monster's saved drop seed
// moved by one must NOT compare equal.
//
// The flipped value is a draw's ANCHOR, not a draw: RndItemSeed is the word the
// per-kill re-anchor reads (monster.cpp:4013, SetRndSeed(monster.rndItemSeed)
// before SpawnLoot), and the registry saves it (loadsave.cpp's monster record), so a
// one-word flip has to surface in the export. This slice's earlier attempt flipped
// the DRAWS instead — the per-kill re-anchor and the kernel's whole seed — and both
// compared Same, which is the measurement TestOracleTapeReplayFiresNoKill records:
// this replay takes no state-bearing draw at all.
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

// flipOneMonstersDropSeed moves one saved monster's drop seed by one and fails when
// the registry carries no monster to move.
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

// oracleEventsOfKind counts the events of one kind the run folded.
func oracleEventsOfKind(k *kernel.Kernel, kind kernel.Kind) int {
	count := 0

	for _, event := range k.Trace() {
		if event.Kind == kind {
			count++
		}
	}

	return count
}

// assertOracleSavedHero pins the facts the saved warrior carries. All four numbers
// are the tape's, and — FINDING — all four arrive from the save the oracle boots
// from (the post-demo reference), not from the replay: TestOracleTapeReplayFiresNoKill
// records why the replay moves none of them. The tape is named WarriorLevel1to2 and
// the warrior IS level 2 with 2299 experience, so when the boot fix lands this
// assertion becomes the XP-delta oracle the contract asks for, without editing.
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

	// the dungeon level word is its own (loadsave.cpp:1268), and the tape plays
	// Cathedral 1 throughout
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

// assertOracleRunsAreIndependent fails when the two replays shared anything: the
// kernel is per-session, so a shared one would make the determinism claim vacuous.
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

// assertOnlyRecordedEntriesDiffer pins the entry-level verdict of Part A: the
// differing set is EXACTLY the recorded table, and the whole-archive status follows
// from it (Difference while the table has rows, Same once it empties — upstream's
// assertion at timedemo_test.cpp:94-95).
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

// assertEveryDiffIsRecorded fails on a differing entry the table does not name.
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

// assertNoRecordedDiffClosed fails on a recorded entry that now compares equal.
func assertNoRecordedDiffClosed(t *testing.T, got map[string]struct{}) {
	t.Helper()

	for _, entry := range sortedOracleEntries(oracleDiffEntryOwners) {
		if _, differs := got[entry]; !differs {
			t.Fatalf("recorded differing entry %q now compares equal: shrink the oracle's table deliberately", entry)
		}
	}
}

// assertOracleEntryEqual pins one archive entry byte for byte and names the first
// differing offset when it is not.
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

// readOracleEntry decodes one archive entry of one save.
func readOracleEntry(t *testing.T, path, entry string) []byte {
	t.Helper()

	data, err := persist.ReadArchiveEntry(persist.LegacySVStore{Path: path, Mode: referenceMode}, entry)
	if err != nil {
		t.Fatalf("read %q of %s: %v", entry, filepath.Base(path), err)
	}

	return data
}

// oracleDiffEntries reads the differing entry names out of a CompareSaves report.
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

// sortedOracleEntries returns a set of entry names in slice order.
func sortedOracleEntries[V any](set map[string]V) []string {
	names := make([]string, 0, len(set))
	for name := range set {
		names = append(names, name)
	}

	slices.Sort(names)

	return names
}

// oracleKillTotal sums the save's MonsterKillCounts rows.
func oracleKillTotal(counts []int32) int {
	total := 0
	for _, count := range counts {
		total += int(count)
	}

	return total
}

// stageOracleReference writes the committed reference archive into a save
// directory under the name pfile_compare_hero_demo looks for (pfile.cpp:667):
// "<prefix><slot>.<ext>" with prefix demo_0_reference_.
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

// compareOracleDemo runs pfile_compare_hero_demo over the zero-tick export
// (persist.CompareHeroDemo): writeActual is upstream's pfile_write_hero(writer,
// true), the hero and game entries of the hydrated session with no ticks played.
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

// assertArchivesAreByteEqual compares two exported archives whole and reports the
// comparator's own report when they differ.
func assertArchivesAreByteEqual(t *testing.T, actual, reference string) {
	t.Helper()

	result := compareArchiveFiles(t, actual, reference)

	if result.Status != persist.DemoSame {
		t.Fatalf("the two replays saved different archives: %v\n%s", result.Status, result.Message)
	}
}

// compareArchiveFiles is CompareSaves over two archive paths in the reference
// tape's mode.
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
