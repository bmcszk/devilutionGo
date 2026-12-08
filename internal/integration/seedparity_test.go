// The M1 seed-parity gate (devilGo-451a, AC-2): the scripted descend/loot walk
// runs on every committed DRLG seed, each on its own seed's dungeon, and the
// per-seed nine-stage StateHash trail is frozen as the parity expectation.
// tools/probe/seeds.txt (devilGo-vsx3) is the provenance of the seed list: it is
// the one list the fixture generator ran with, so every seed here carries a
// committed l1-main and l1-dpiece corpus under internal/testdata/drlg.
package integration_test

import (
	"fmt"
	"slices"
	"testing"

	dtest "github.com/bmcszk/devilutionGo/internal/diablo/testsupport"
	"github.com/bmcszk/devilutionGo/internal/game/world"
)

// committedSeeds is the AC-2 corpus, in the order tools/probe/seeds.txt pins it.
var committedSeeds = []uint32{
	2588, 743271966, 1383137027, 844660068, 19770182, 1522546307, 125121312, 1511478689,
}

// pinnedSeedTrails is the AC-2 expectation table: the walk's own values, measured
// on the committed corpus and then frozen. The three stages before the descend
// carry one value for every seed — no draw is taken and no level is loaded yet —
// and everything from dungeon-enter on is per seed, because the seed picks the
// layout and every draw after it.
//
// Refrozen by the goal3 level-up-chain wave (slice B): the walk's monsters now
// arrive from the placement verb's own events instead of being seeded into the
// walk's mirror, so dungeon-enter holds no monster yet and kill#1's monster set
// leaves out the level's entry tile — the tile the hero stands on. The four later
// stages are unchanged, and every non-combat assertion (nine stages reached, the
// seed's own layout digest, eight distinct trails) is untouched.
//
// Refrozen a second time by the goal6 content-parity wave (slice A): a placement
// now spends InitMonster's own draws — GenerateRnd(ticksPerFrame-1),
// GenerateRnd(numberOfFrames-1), the hit-point roll and the two seed advances
// (monster.cpp:203-204, :207, :227-228) — which retires spawn.go's "these draws
// stay deferred" note. Only the tick-log FOLD moves: every one of the nine stage
// StateHashes is unchanged, because the draws are per-monster values and the
// stage hash reads the walk's canonical state, not the placement trace. The
// literal-change list (old -> new) is recorded in the wave log.
//
// Refrozen by the goal7 vision wave (slice 3a): the grid's SOL property word now
// carries TileProperties::BlockLight (world/grid.go, dun_tile.hpp:106-114), and
// LayoutDigest folds that word, so the six stages from dungeon-enter on move for
// every seed while the three walk stages BEFORE the level loads do not. The
// tick-log fold is unchanged — no roll moved, only the digest a stage hash reads.
// The literal-change list (old -> new, per seed) is recorded in the wave log.
var pinnedSeedTrails = []pinnedTrail{
	{2588, 0xc7b50b0b621404d4, []uint64{
		0x4e645f013c56620d, 0x4f9b29731d9af0d5, 0x3bb0f5f6ee811ecf,
		0x13e3716d3b21b439, 0x5cddd2a3edac7d07, 0x91849c36da281760,
		0x84d91572fa76a983, 0x356d49cdcd05568c, 0xe837e70de2ed143d,
	}},
	{743271966, 0x192e31b006633d03, []uint64{
		0x4e645f013c56620d, 0x4f9b29731d9af0d5, 0x3bb0f5f6ee811ecf,
		0xba3ff79260de2ae2, 0x47cc32cf1887e3f2, 0x8ce0cbe3d5b0d2e3,
		0x65c8fbaf21f4ed54, 0xe8077c979417b9bf, 0xd359e6f26e8849c6,
	}},
	{1383137027, 0x91390e8b21dcd764, []uint64{
		0x4e645f013c56620d, 0x4f9b29731d9af0d5, 0x3bb0f5f6ee811ecf,
		0x81f8adf890bbc0d6, 0x48046b78167a39be, 0x2183e5d0c7536f67,
		0x9ad42b9f7e1d3a7c, 0x86329e5dd7a0732b, 0x056ed2e7bcde2cba,
	}},
	{844660068, 0x05c32a596287d40c, []uint64{
		0x4e645f013c56620d, 0x4f9b29731d9af0d5, 0x3bb0f5f6ee811ecf,
		0xf6aaac876d56fcd1, 0x98de84f79e372f59, 0x2a3140bbf524801c,
		0x78f16f2e20ecd96b, 0x4a59f17dcffd5350, 0xf37d87c456207521,
	}},
	{19770182, 0x277a8c8d7b5ecdd6, []uint64{
		0x4e645f013c56620d, 0x4f9b29731d9af0d5, 0x3bb0f5f6ee811ecf,
		0x4aa32bd492241512, 0x4dfc786cb8e621e6, 0xbabdb58bb77c848b,
		0xa87c5701c8d325d8, 0x7a76bddc6f42a53b, 0xbf0da642df5bb496,
	}},
	{1522546307, 0xabb1fff3fa4c37d6, []uint64{
		0x4e645f013c56620d, 0x4f9b29731d9af0d5, 0x3bb0f5f6ee811ecf,
		0x8fab6a72128e4bd3, 0x73f69d2a1d65356b, 0x89446f9ea270d056,
		0xf9f286b260a6402d, 0xc8ff8bf38735b22a, 0x12b316a42e4b3cab,
	}},
	{125121312, 0x17a574eb8ed73b39, []uint64{
		0x4e645f013c56620d, 0x4f9b29731d9af0d5, 0x3bb0f5f6ee811ecf,
		0xfa1941e07c27808c, 0x8a5d756263d3b873, 0xbe4b651964be70f2,
		0xf75fc27ad2ced005, 0x6ad52100ee2e3a12, 0x01fa75609f69ec5f,
	}},
	{1511478689, 0xd3cc8d15f09d17c5, []uint64{
		0x4e645f013c56620d, 0x4f9b29731d9af0d5, 0x3bb0f5f6ee811ecf,
		0xf7c844d802848d5f, 0x24650c29e4d9b737, 0xdd3b69f7b936c232,
		0x5ccc41fd20f889bd, 0x57495d67bb0273a6, 0x621c4a37c65b1c4f,
	}},
}

// pinnedTrail is one seed's frozen walk result: the StageHash of each of the nine
// stages in stepOrder, and the fold of the walk's recorded tick-log trail.
type pinnedTrail struct {
	seed   uint32
	fold   uint64
	stages []uint64
}

// TestM1SeedParityWalksEveryCommittedSeed pins that each committed seed's walk
// reaches all nine stages and does it on the dungeon that seed generates: the
// descended grid's layout digest equals the digest the seed's committed fixture
// yields. The fixture is the independent oracle, so a walk that loads one seed's
// dungeon eight times fails seven cases by name.
func TestM1SeedParityWalksEveryCommittedSeed(t *testing.T) {
	for _, seed := range committedSeeds {
		t.Run(seedSubtestName(seed), func(t *testing.T) {
			// given the scripted walk on a fresh sim at this seed
			run := runScriptedWalk(t, seed)

			// when the walk's frozen stages and its loaded grid are read back
			steps, digest := run.steps, run.sim.grid.Grid().LayoutDigest()

			// then the walk completed every stage of the contract
			assertWalkReachedEveryStage(t, steps)

			// and the dungeon stage ran this seed's own committed layout
			assertWalkRunsSeedLayout(t, seed, digest)
		})
	}
}

// TestM1SeedParityFreezesThePerSeedTrails pins the AC-2 expectation itself: each
// seed's nine stage hashes and its recorded trail fold equal the frozen values.
// The values differ per seed from the descend on, which is the point — one pin
// per seed, so a drifted layout, kill order or combat draw names its seed.
func TestM1SeedParityFreezesThePerSeedTrails(t *testing.T) {
	for _, pinned := range pinnedSeedTrails {
		t.Run(seedSubtestName(pinned.seed), func(t *testing.T) {
			// given the scripted walk on a fresh sim at the pinned seed
			run := runScriptedWalk(t, pinned.seed)

			// when the walk's frozen trail is read back
			steps, hashes, fold := run.steps, run.hashes, run.fold

			// then every stage froze the pinned hash
			assertPinnedStages(t, pinned, steps, hashes)

			// and the recorded trail folded to the pinned word
			if fold != pinned.fold {
				t.Fatalf("seed %d tick-log fold = %016x, want the pinned %016x",
					pinned.seed, fold, pinned.fold)
			}

			t.Logf("seed %d fold %016x stages %v", pinned.seed, fold, hexStages(hashes))
		})
	}
}

// TestM1SeedParityTrailsDifferPerSeed pins the non-vacuity of the table: the eight
// pinned walks must not be one dungeon under eight names. The tables are read, not
// re-walked, because the values are the fixture.
func TestM1SeedParityTrailsDifferPerSeed(t *testing.T) {
	// given the pinned table
	if len(pinnedSeedTrails) != len(committedSeeds) {
		t.Fatalf("pinned table holds %d seeds, want the corpus's %d",
			len(pinnedSeedTrails), len(committedSeeds))
	}

	// when the descended stages are compared seed by seed
	seen := make(map[uint64]uint32, len(pinnedSeedTrails))

	// then no two seeds share a dungeon-enter hash
	for _, pinned := range pinnedSeedTrails {
		entry := pinned.stages[stepIndex(stepDungeonEnter)]
		if prior, repeated := seen[entry]; repeated {
			t.Fatalf("seeds %d and %d froze the same dungeon-enter hash %016x, want each seed's own",
				prior, pinned.seed, entry)
		}

		seen[entry] = pinned.seed
	}
}

// assertWalkReachedEveryStage pins that the walk froze the contract's nine stages
// in order.
func assertWalkReachedEveryStage(t *testing.T, steps []string) {
	t.Helper()

	if len(steps) != len(stepOrder) {
		t.Fatalf("walk froze %d stages, want %d", len(steps), len(stepOrder))
	}

	for i, step := range stepOrder {
		if steps[i] != step {
			t.Fatalf("walk stage %d = %q, want %q", i, steps[i], step)
		}
	}
}

// assertWalkRunsSeedLayout pins that the walk's dungeon grid is the layout the
// seed's committed fixture yields: the fixture loads onto a fresh state through
// the same LoadLevel the descend verb runs, then the two digests are compared.
func assertWalkRunsSeedLayout(t *testing.T, seed uint32, digest uint64) {
	t.Helper()

	if want := fixtureLayoutDigest(t, seed); digest != want {
		t.Fatalf("seed %d walk layout = %016x, want its own committed fixture's %016x", seed, digest, want)
	}
}

// assertPinnedStages pins the walk's stage hashes against one pinned trail.
func assertPinnedStages(t *testing.T, pinned pinnedTrail, steps []string, hashes []uint64) {
	t.Helper()

	if len(pinned.stages) != len(stepOrder) {
		t.Fatalf("seed %d pins %d stages, want %d", pinned.seed, len(pinned.stages), len(stepOrder))
	}

	if !slices.Equal(steps, stepOrder) {
		t.Fatalf("seed %d walked stages %v, want %v", pinned.seed, steps, stepOrder)
	}

	for i, want := range pinned.stages {
		if got := hashes[i]; got != want {
			t.Fatalf("seed %d stage %s StateHash = %016x, want the pinned %016x",
				pinned.seed, stepOrder[i], got, want)
		}
	}
}

// fixtureLayoutDigest folds one seed's committed cathedral layout into the digest
// the walk's grid must carry.
func fixtureLayoutDigest(t *testing.T, seed uint32) uint64 {
	t.Helper()

	layout := dtest.LoadL1Layout(t, dungeonLevel, seed)

	state := world.NewState()
	if _, ok := state.LoadLevel(layout.Image, layout.Entry, dungeonLevel, dungeonLevelType); !ok {
		t.Fatalf("seed %d fixture layout does not load: no spawn near %v", seed, layout.Entry)
	}

	return state.Grid().LayoutDigest()
}

// hexStages renders the walk's stage hashes for the test log.
func hexStages(hashes []uint64) []string {
	rendered := make([]string, len(hashes))
	for i, hash := range hashes {
		rendered[i] = fmt.Sprintf("%016x", hash)
	}

	return rendered
}

// stepIndex reports a stage's position in stepOrder.
func stepIndex(step string) int {
	for i, name := range stepOrder {
		if name == step {
			return i
		}
	}

	return -1
}

// seedSubtestName is one seed's subtest name: the seed in decimal, so a failing
// case names itself in the test output matrix.
func seedSubtestName(seed uint32) string {
	return fmt.Sprintf("seed-%d", seed)
}
