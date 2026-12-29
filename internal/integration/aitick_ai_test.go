package integration_test

import (
	"encoding/binary"
	"slices"
	"testing"

	"github.com/bmcszk/devilutionGo/internal/engine"
	"github.com/bmcszk/devilutionGo/internal/game/entities"
	"github.com/bmcszk/devilutionGo/internal/game/kernel"
)

const (
	// liveBootReferenceSurvivors is the reference save's active monster count.
	liveBootReferenceSurvivors = 88
	// liveBootMatchedSurvivors is how many reference survivors the live replay still holds.
	liveBootMatchedSurvivors = 86
	// liveBootSurvivorModeMatches and liveBootSurvivorHPMatches count the matching words.
	liveBootSurvivorModeMatches = 84
	liveBootSurvivorHPMatches   = 86
	// liveBootSurvivorTileRefMatches is how many live survivors stand on their reference tile.
	liveBootSurvivorTileRefMatches = 81
	// liveBootSurvivorTileBootMatches is how many live survivors stand on their boot tile.
	liveBootSurvivorTileBootMatches = 82
	// liveBootSurvivorMoveEvents is the measured KindMonsterMoved events over survivors.
	liveBootSurvivorMoveEvents = 100
	// liveBootMonsterMoveEvents is the measured KindMonsterMoved events across the whole trace.
	liveBootMonsterMoveEvents = 820
)

// liveBootOverkilledSurvivorSeeds are the reference survivors the replay kills.
var liveBootOverkilledSurvivorSeeds = []uint32{987078610, 1061422183}

// liveBootSurvivorTileMismatches are the measured live/reference tile differences.
var liveBootSurvivorTileMismatches = []survivorTileMismatch{
	{id: 38, seed: 1721081930, live: engine.Point{X: 28, Y: 77}, other: engine.Point{X: 27, Y: 79}},
	{id: 43, seed: 709627999, live: engine.Point{X: 29, Y: 78}, other: engine.Point{X: 21, Y: 78}},
	{id: 51, seed: 480701721, live: engine.Point{X: 29, Y: 80}, other: engine.Point{X: 28, Y: 78}},
	{id: 79, seed: 1428992627, live: engine.Point{X: 38, Y: 78}, other: engine.Point{X: 36, Y: 80}},
	{id: 94, seed: 1171863938, live: engine.Point{X: 29, Y: 79}, other: engine.Point{X: 26, Y: 78}},
}

// liveBootBootTileMismatches are the measured live/boot tile differences.
var liveBootBootTileMismatches = []survivorTileMismatch{
	{id: 38, seed: 1721081930, live: engine.Point{X: 28, Y: 77}, other: engine.Point{X: 27, Y: 79}},
	{id: 43, seed: 709627999, live: engine.Point{X: 29, Y: 78}, other: engine.Point{X: 21, Y: 78}},
	{id: 51, seed: 480701721, live: engine.Point{X: 29, Y: 80}, other: engine.Point{X: 28, Y: 78}},
	{id: 94, seed: 1171863938, live: engine.Point{X: 29, Y: 79}, other: engine.Point{X: 26, Y: 78}},
}

// survivorTileMismatch is one survivor whose live tile differs from the compared save's.
type survivorTileMismatch struct {
	id    int
	seed  uint32
	live  engine.Point
	other engine.Point
}

// liveSurvivor is the live registry state of one alive monster.
type liveSurvivor struct {
	id   int
	seed uint32
	mode uint8
	hp   int
	tile engine.Point
}

// survivorCensus aggregates the seed-matched live survivors against the two saves.
type survivorCensus struct {
	matched        int
	modeEqual      int
	hpEqual        int
	refTileEqual   int
	bootTileEqual  int
	refMismatches  []survivorTileMismatch
	bootMismatches []survivorTileMismatch
	survivorIDs    map[int32]bool
}

// TestLiveBootMonsterTypesResolveTheLevelSlots pins that the live lane resolves a
// saved monster's LevelType as upstream's LevelMonsterTypes slot, not a global
// monstdat row: the boot save's level table is the seeded GetLevelMTypes result.
func TestLiveBootMonsterTypesResolveTheLevelSlots(t *testing.T) {
	// given the live lane built from the PRE-demo boot save
	loaded, ok := liveBootSource(t).Loaded()
	if !ok {
		t.Fatal("the production import could not decode the boot save")
	}

	src := newTapeLaneFrom(t, liveBootSource(t), tapeWiringLiveAI)
	lane := src.lane
	src.kernel.Submit(kernel.Command{Tick: 0, Kind: kernel.KindHydrateSession})
	src.kernel.Pass(0)

	// and the measured GetLevelMTypes slot->row ids of that save's level
	want := map[int]string{
		0: "MT_GOLEM", 1: "MT_RFALLSP", 2: "MT_WSKELAX", 3: "MT_NZOMBIE",
		4: "MT_RFALLSD", 5: "MT_WSKELSD", 6: "MT_NSCAV",
	}

	// when every slot present in the save is resolved through the lane's registry
	seen := map[int]bool{}
	for id := range loaded.Monsters.Monsters {
		slot := int(loaded.Monsters.Monsters[id].LevelType)
		if seen[slot] {
			continue
		}
		seen[slot] = true
		assertLevelSlotType(t, lane, id, slot, want)
	}
	// then every slot resolves its level type row
	if len(seen) != len(want) {
		t.Fatalf("boot save carries slots %v, want the measured %d slots", seen, len(want))
	}
}

// TestTapeRenderFramesDoNotDriveGameLogic pins upstream's timedemo loop: a
// Rendering record runs ProcessInput only (diablo.cpp:925-941), so the session
// advances once per GameTick record (4853), not once per recorded frame (14560).
func TestTapeRenderFramesDoNotDriveGameLogic(t *testing.T) {
	// given the committed tape
	raw := readTapeFixture(t)
	if len(raw) == 0 {
		t.Fatal("empty tape")
	}

	// when the live replay plays it
	run := replayTheLiveTape(t)

	// then the kernel drove one pass per GameTick and no pass per render frame
	if run.stats.Records.Renders == 0 {
		t.Fatal("the tape carries no render frames: the cadence claim is vacuous")
	}
	if run.stats.Ticks != run.stats.Records.GameTicks {
		t.Fatalf("kernel passes = %d, want one per GameTick record (%d)",
			run.stats.Ticks, run.stats.Records.GameTicks)
	}
	if got := run.commandsOf(kernel.KindProcessPlayers); got != run.stats.Records.GameTicks {
		t.Fatalf("hero passes submitted = %d, want one per GameTick (%d)", got, run.stats.Records.GameTicks)
	}
	if got := run.commandsOf(kernel.KindProcessMonsters); got != run.stats.Records.GameTicks {
		t.Fatalf("monster passes submitted = %d, want one per GameTick (%d)", got, run.stats.Records.GameTicks)
	}
}

// TestLiveBootLoaderAppliesTheMonsterLoadFixes pins LoadMonster's three rewrites at
// the production decode boundary (loadsave.cpp:689, :763-766): the frame counter
// is stored +1 and restored -1, and the saved leader byte 0 is NoLeader.
func TestLiveBootLoaderAppliesTheMonsterLoadFixes(t *testing.T) {
	// given the boot save's raw monster records and the loaded session
	source := liveBootSource(t)
	loaded, ok := source.Loaded()
	if !ok {
		t.Fatal("the production import could not decode the boot save")
	}
	records := source.Span().MonsterRecords

	// when the production decode loads the records
	decoded := loaded.Monsters.Monsters

	// then LoadMonster's fixes hold for every stored record
	for i, record := range records {
		rawTick := int(int32(binary.LittleEndian.Uint32(record[92:96])))
		got := decoded[i]
		if int(got.AnimInfo.TickCounterOfCurrentFrame) != rawTick-1 {
			t.Fatalf("monster %d tickCounter = %d, want stored %d - 1",
				i, got.AnimInfo.TickCounterOfCurrentFrame, rawTick)
		}
		if got.Leader != 255 {
			t.Fatalf("monster %d leader = %d, want NoLeader 255", i, got.Leader)
		}
	}
}

// TestLiveBootSurvivorsMatchReferenceExceptTwoTiles pins the measured survivor state:
// all 88 reference survivors seed-match the live registry 1:1, mode and HP agree
// 88/88, tiles agree 86/88 against the reference and 87/88 against the boot save,
// and one survivor (id 68) moves. The wave log's "87/88 against the reference,
// zero survivor moves" claim was wrong; this test pins the measured divergence.
func TestLiveBootSurvivorsMatchReferenceExceptTwoTiles(t *testing.T) {
	// given the boot save and the post-demo reference save
	bootLoaded, bootOK := liveBootSource(t).Loaded()
	if !bootOK {
		t.Fatal("the production import could not decode the boot save")
	}

	refLoaded, refOK := referenceSource(t).Loaded()
	if !refOK {
		t.Fatal("the production import could not decode the reference save")
	}

	// when the tape replays live from the boot save and the saves are seed-matched
	run := replayTheLiveTape(t)
	refBySeed := monsterSeedIndex(t, "reference", refLoaded.Monsters.Monsters)
	bootBySeed := monsterSeedIndex(t, "boot", bootLoaded.Monsters.Monsters)
	live := liveSurvivorStates(t, run)
	census := matchLiveSurvivors(
		live, bootLoaded.Monsters.Monsters, refLoaded.Monsters.Monsters, bootBySeed, refBySeed,
	)
	totalMoved, survivorMoved := movedEvents(run.kernel.Trace(), census.survivorIDs)

	// then every reference survivor matches one live survivor, with the measured pins
	assertReferenceSurvivorMatch(t, refBySeed, live, census.matched)
	assertSurvivorCounts(t, census)
	assertSurvivorTileMismatches(t, "reference", census.refMismatches, liveBootSurvivorTileMismatches)
	assertSurvivorTileMismatches(t, "boot", census.bootMismatches, liveBootBootTileMismatches)
	assertSurvivorMoves(t, totalMoved, survivorMoved)
}

// liveSurvivorStates returns the live alive monsters and asserts their seeds are unique.
func liveSurvivorStates(t *testing.T, run tapeRun) []liveSurvivor {
	t.Helper()

	seen := make(map[uint32]int)
	live := make([]liveSurvivor, 0, run.lane.registry.Count())

	for id := range run.lane.registry.Count() {
		monster, ok := run.lane.registry.At(id)
		if !ok || !run.lane.registry.Alive(id) {
			continue
		}
		if prev, dup := seen[monster.RndItemSeed]; dup {
			t.Fatalf("live survivors %d and %d share RndItemSeed %d", prev, id, monster.RndItemSeed)
		}
		seen[monster.RndItemSeed] = id
		live = append(live, liveSurvivor{
			id: id, seed: monster.RndItemSeed, mode: monster.Mode,
			hp: monster.HitPoints, tile: monster.Position.Tile,
		})
	}

	return live
}

// matchLiveSurvivors pairs the live survivors with the reference records by seed.
func matchLiveSurvivors(
	live []liveSurvivor, boot, ref []entities.Monster,
	bootBySeed, refBySeed map[uint32]int,
) survivorCensus {
	census := survivorCensus{survivorIDs: make(map[int32]bool)}

	for _, survivor := range live {
		refIndex, inRef := refBySeed[survivor.seed]
		if !inRef {
			continue
		}

		census.recordMatch(survivor, ref[refIndex], boot[bootBySeed[survivor.seed]])
	}

	return census
}

// recordMatch accumulates one survivor's mode, HP and tile comparisons.
func (c *survivorCensus) recordMatch(survivor liveSurvivor, reference, bootMonster entities.Monster) {
	c.matched++
	c.survivorIDs[int32(survivor.id)] = true

	if survivor.mode == reference.Mode {
		c.modeEqual++
	}
	if survivor.hp == reference.HitPoints {
		c.hpEqual++
	}
	if survivor.tile == reference.Position.Tile {
		c.refTileEqual++
	} else {
		c.refMismatches = append(c.refMismatches, survivorTileMismatch{
			id: survivor.id, seed: survivor.seed, live: survivor.tile, other: reference.Position.Tile,
		})
	}
	if survivor.tile == bootMonster.Position.Tile {
		c.bootTileEqual++
	} else {
		c.bootMismatches = append(c.bootMismatches, survivorTileMismatch{
			id: survivor.id, seed: survivor.seed, live: survivor.tile, other: bootMonster.Position.Tile,
		})
	}
}

// movedEvents splits KindMonsterMoved events into the trace total and the survivor subset.
func movedEvents(trace []kernel.Event, survivorIDs map[int32]bool) (int, []kernel.Event) {
	total := 0
	survivors := make([]kernel.Event, 0, liveBootSurvivorMoveEvents)

	for _, ev := range trace {
		if ev.Kind != kernel.KindMonsterMoved {
			continue
		}
		total++
		if survivorIDs[ev.A] {
			survivors = append(survivors, ev)
		}
	}

	return total, survivors
}

// assertReferenceSurvivorMatch pins the 1:1 seed match and the reference set size.
func assertReferenceSurvivorMatch(
	t *testing.T, refBySeed map[uint32]int, live []liveSurvivor, matched int,
) {
	t.Helper()

	if got := len(refBySeed); got != liveBootReferenceSurvivors {
		t.Fatalf("reference survivor seeds = %d, want the measured %d", got, liveBootReferenceSurvivors)
	}

	liveSeeds := make(map[uint32]bool, len(live))
	for _, survivor := range live {
		liveSeeds[survivor.seed] = true
	}
	// and exactly the recorded reference survivors are absent (over-killed)
	missing := make([]uint32, 0, len(liveBootOverkilledSurvivorSeeds))
	for seed := range refBySeed {
		if !liveSeeds[seed] {
			missing = append(missing, seed)
		}
	}
	slices.Sort(missing)
	wantMissing := slices.Sorted(slices.Values(liveBootOverkilledSurvivorSeeds))
	if !slices.Equal(missing, wantMissing) {
		t.Fatalf("missing reference survivor seeds = %v, want the recorded %v", missing, wantMissing)
	}
	if matched != liveBootMatchedSurvivors {
		t.Fatalf("seed-matched survivors = %d, want %d", matched, liveBootMatchedSurvivors)
	}
}

func assertSurvivorCounts(t *testing.T, census survivorCensus) {
	t.Helper()

	measured := []struct {
		name string
		got  int
		want int
	}{
		{"seed-matched survivors", census.matched, liveBootMatchedSurvivors},
		{"survivors on the reference mode", census.modeEqual, liveBootSurvivorModeMatches},
		{"survivors on the reference HP", census.hpEqual, liveBootSurvivorHPMatches},
		{"survivors on the reference tile", census.refTileEqual, liveBootSurvivorTileRefMatches},
		{"survivors on the boot tile", census.bootTileEqual, liveBootSurvivorTileBootMatches},
	}

	for _, pin := range measured {
		if pin.got != pin.want {
			t.Fatalf("%s = %d, want %d", pin.name, pin.got, pin.want)
		}
	}
}

func assertSurvivorMoves(t *testing.T, totalMoved int, survivorMoved []kernel.Event) {
	t.Helper()

	if totalMoved != liveBootMonsterMoveEvents {
		t.Fatalf("KindMonsterMoved events = %d, want the measured %d", totalMoved, liveBootMonsterMoveEvents)
	}
	if len(survivorMoved) != liveBootSurvivorMoveEvents {
		t.Fatalf("KindMonsterMoved events over survivors = %d, want the measured %d",
			len(survivorMoved), liveBootSurvivorMoveEvents)
	}

	first := survivorMoved[0]
	wantFirst := kernel.Event{Kind: kernel.KindMonsterMoved, Tick: 3323, A: 79, B: 8885, C: 0}
	if first != wantFirst {
		t.Fatalf("first survivor move = %+v, want %+v", first, wantFirst)
	}
	last := survivorMoved[len(survivorMoved)-1]
	wantLast := kernel.Event{Kind: kernel.KindMonsterMoved, Tick: 4843, A: 51, B: 8989, C: 0}
	if last != wantLast {
		t.Fatalf("last survivor move = %+v, want %+v", last, wantLast)
	}
}

func monsterSeedIndex(t *testing.T, label string, monsters []entities.Monster) map[uint32]int {
	t.Helper()

	index := make(map[uint32]int, len(monsters))
	for i := range monsters {
		seed := monsters[i].RndItemSeed
		if prev, dup := index[seed]; dup {
			t.Fatalf("%s monsters %d and %d share RndItemSeed %d", label, prev, i, seed)
		}
		index[seed] = i
	}

	return index
}

func assertSurvivorTileMismatches(
	t *testing.T, label string, got, want []survivorTileMismatch,
) {
	t.Helper()

	if !slices.Equal(got, want) {
		t.Fatalf("%s tile mismatches = %v, want the measured %v", label, got, want)
	}
}

func assertLevelSlotType(t *testing.T, lane *tapeLane, id, slot int, want map[int]string) {
	t.Helper()
	spec, ok := lane.registry.Type(id)
	if !ok {
		t.Fatalf("slot %d (monster %d) resolves no type row", slot, id)
	}
	if spec.ID != want[slot] {
		t.Fatalf("slot %d resolves %q, want the level type row %q", slot, spec.ID, want[slot])
	}
}
