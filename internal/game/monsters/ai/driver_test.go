package ai_test

import (
	"slices"
	"testing"

	"github.com/bmcszk/devilutionGo/internal/game/entities"
	"github.com/bmcszk/devilutionGo/internal/game/kernel"
	"github.com/bmcszk/devilutionGo/internal/game/monsters/ai"
	"github.com/bmcszk/devilutionGo/internal/game/world"
)

// hiddenMonsterCases is how many tiles the sight gate is probed at.
const hiddenMonsterCases = 2

// reanchorRow is one R6 case: the mode word, the aiSeed words the test plants and
// the values the tick must leave behind.
type reanchorRow struct {
	name      string
	flags     ai.SimFlags
	wantSeeds []uint32
	wantRolls []int32
	// wantNextRaw is the word the book stands on after the tick, which is the
	// row's draw budget.
	wantNextRaw uint32
}

// reanchorRun is one R6 row's observed run: the placed monsters, the strategy
// draws they made and the word the book stands on after the tick.
type reanchorRun struct {
	placed []*entities.Monster
	rolls  []int32
	want   reanchorRow
	next   uint32
}

// TestUpdateEnemyPrefersTheSameRegion pins RED B4: UpdateEnemy's ladder is
// `(sameroom && !bestsameroom) || ((sameroom || !bestsameroom) && dist < bestDist)
// || (menemy == -1)` (monster.cpp:699-710), so a target in the monster's own
// transparency region beats a NEARER one in another region.
func TestUpdateEnemyPrefersTheSameRegion(t *testing.T) {
	// given a monster in region 1, a near target in region 2 and a far target in
	// region 1
	h := newHarness(t)
	monster := h.spawn(world.Tile{X: 40, Y: 40})
	h.world.region[world.Tile{X: 40, Y: 40}] = 1

	near := ai.Target{ID: 7, Tile: ai.Point{X: 41, Y: 40}, Future: ai.Point{X: 41, Y: 40}}
	far := ai.Target{ID: 9, Tile: ai.Point{X: 50, Y: 40}, Future: ai.Point{X: 50, Y: 40}}

	h.world.region[world.Tile{X: 41, Y: 40}] = 2
	h.world.region[world.Tile{X: 50, Y: 40}] = 1
	h.world.targets = []ai.Target{near, far}

	// when the enemy search runs
	ai.UpdateEnemy(h.kernelState(), monster)

	// then the farther SAME-ROOM target won
	if monster.Enemy != 9 {
		t.Fatalf("enemy = %d, want 9 (the same-region target, not the nearer foreign one)", monster.Enemy)
	}

	if monster.EnemyPosition != far.Future {
		t.Fatalf("enemyPosition = %v, want %v", monster.EnemyPosition, far.Future)
	}
}

// TestUpdateEnemyFallsBackToDistanceInOneRegion is the other half: with every
// target in one region the nearest wins, which is the ladder's second clause.
func TestUpdateEnemyFallsBackToDistanceInOneRegion(t *testing.T) {
	// given two targets in the monster's own region, at different distances
	h := newHarness(t)
	monster := h.spawn(world.Tile{X: 40, Y: 40})
	h.world.targets = []ai.Target{
		{ID: 7, Tile: ai.Point{X: 50, Y: 40}, Future: ai.Point{X: 50, Y: 40}},
		{ID: 9, Tile: ai.Point{X: 42, Y: 40}, Future: ai.Point{X: 42, Y: 40}},
	}

	// when
	ai.UpdateEnemy(h.kernelState(), monster)

	// then the nearer one wins
	if monster.Enemy != 9 {
		t.Fatalf("enemy = %d, want the nearer target 9", monster.Enemy)
	}
}

// TestUpdateEnemyMarksNoEnemyWhenNothingIsInReach pins the empty case: with no
// target at all the MFLAG_NO_ENEMY bit goes up and the enemy word keeps its value,
// which is what the attack path reads before it rolls anything.
func TestUpdateEnemyMarksNoEnemyWhenNothingIsInReach(t *testing.T) {
	// given a monster and no targets
	h := newHarness(t)
	monster := h.spawn(world.Tile{X: 40, Y: 40})
	monster.Flags = 0

	// when
	ai.UpdateEnemy(h.kernelState(), monster)

	// then the no-enemy bit is set
	if monster.Flags&ai.FlagNoEnemy == 0 {
		t.Fatalf("flags = %#x, want the no-enemy bit set", monster.Flags)
	}
}

// TestStanceReentryRunsUntilAModeHolds pins RED B5: the driver's `while (true)`
// loop re-runs decide and the stance until the stance reports no mode holds, and
// the animation advances exactly ONCE after the loop (monster.cpp:4329-4339).
//
// The re-entry is real for a WALKING monster: MonsterWalk returns true on the
// arrival frame (monster.cpp:1093-1108), so the loop goes round again with the
// monster now standing, where MonsterIdle reports false and breaks it.
func TestStanceReentryRunsUntilAModeHolds(t *testing.T) {
	// given a monster one walk frame from arriving
	h := newHarness(t)
	monster := h.spawn(world.Tile{X: 40, Y: 40})
	ai.Walk(h.kernelState(), monster, ai.DirEast)
	lastFrame(&monster.AnimInfo)

	decisions := 0
	strategies := map[string]ai.Strategy{
		"Test": func(*ai.State, *entities.Monster) { decisions++ },
	}

	// when one tick's pass runs
	framesBefore := monster.AnimInfo.CurrentFrame
	events := ai.ProcessMonsters(h.kernelState(), strategies, 7)

	// then the loop re-entered: the strategy decided twice (once for the walking
	// round and once for the standing one), the monster arrived, and the
	// animation advanced exactly once after the loop
	if decisions != 2 {
		t.Fatalf("strategy ran %d times, want 2 (the walk round then the stand round)", decisions)
	}

	if monster.Mode != ai.ModeStand {
		t.Fatalf("mode = %d, want Stand after arriving", monster.Mode)
	}

	// DirEast's displacement is (1,-1) (engine/displacement.hpp:247-275)
	if monster.Position.Tile != (ai.Point{X: 41, Y: 39}) {
		t.Fatalf("tile = %v, want the arrival tile (41,39)", monster.Position.Tile)
	}

	if got := monster.AnimInfo.CurrentFrame; got >= framesBefore && got != 0 {
		t.Fatalf("currentFrame = %d after %d, want exactly one advance (wrapping to 0)", got, framesBefore)
	}

	// and the arrival is in the trace
	if len(eventsOfKind(events, kernel.KindMonsterMoved)) != 1 {
		t.Fatalf("events = %v, want one MonsterMoved", events)
	}
}

// TestGroupUnitySeparatesAcrossAWallAndReunitesWithinFour pins RED B6: GroupUnity
// (monster.cpp:1700-1730) separates a leashed minion that loses line-of-sight and
// shrinks the leader's pack, then re-leashes a separated minion that regains the
// line AND comes within three tiles.
func TestGroupUnitySeparatesAcrossAWallAndReunitesWithinFour(t *testing.T) {
	// given a leashed minion, its leader three tiles away, and the pack counted
	h := newHarness(t).withLeash(4)
	minion := h.spawn(world.Tile{X: 40, Y: 40})
	leader := h.spawn(world.Tile{X: 43, Y: 40})
	ai.SetLeader(h.kernelState(), minion, h.leaderID(leader), ai.LeaderLeashed)
	leader.PackSize = 1

	// when a wall blocks the line between them
	h.world.wallLine[[4]int{40, 40, 43, 40}] = true
	ai.GroupUnity(h.kernelState(), minion)

	// then the minion separated and the pack shrank
	if minion.LeaderRelation != ai.LeaderSeparated {
		t.Fatalf("relation = %d, want Separated", minion.LeaderRelation)
	}

	if leader.PackSize != 0 {
		t.Fatalf("packSize = %d, want 0", leader.PackSize)
	}

	// and when the line clears with the minion within reach, it is leashed again
	h.world.wallLine = map[[4]int]bool{}
	ai.GroupUnity(h.kernelState(), minion)

	if minion.LeaderRelation != ai.LeaderLeashed {
		t.Fatalf("relation = %d, want Leashed again", minion.LeaderRelation)
	}

	if leader.PackSize != 1 {
		t.Fatalf("packSize = %d, want 1", leader.PackSize)
	}
}

// TestFollowTheLeaderInheritsOneTickLess pins FollowTheLeader
// (monster.cpp:1678-1694): a leashed minion takes its leader's alertness MINUS one,
// so the pack's wakefulness propagates down the chain without looping forever.
func TestFollowTheLeaderInheritsOneTickLess(t *testing.T) {
	// given a deactivated minion and an alert leader
	h := newHarness(t)
	minion := h.spawn(world.Tile{X: 40, Y: 40})
	leader := h.spawn(world.Tile{X: 42, Y: 40})
	ai.SetLeader(h.kernelState(), minion, h.leaderID(leader), ai.LeaderLeashed)
	minion.ActiveForTicks = 0
	leader.ActiveForTicks = 200
	leader.Position.Tile = ai.Point{X: 42, Y: 40}

	// when
	ai.FollowTheLeader(h.kernelState(), minion)

	// then the minion inherited the leader's alertness minus one, and its last-seen
	// position
	if minion.ActiveForTicks != 199 {
		t.Fatalf("activeForTicks = %d, want the leader's 200 minus 1", minion.ActiveForTicks)
	}

	if minion.Position.Last != leader.Position.Tile {
		t.Fatalf("last = %v, want the leader's tile %v", minion.Position.Last, leader.Position.Tile)
	}
}

// TestProcessMonstersIsDeterministic pins the determinism law: the same seed, the
// same placed pack and N ticks produce the same trace hash, twice and over two
// independent runs. The strategies are the real walk ones, so the trace carries
// movements and mode changes.
func TestProcessMonstersIsDeterministic(t *testing.T) {
	// given two independent sims at the same seed
	first, second := newWalkSim(t), newWalkSim(t)

	// when both run the same ticks
	firstEvents, secondEvents := first.run(120), second.run(120)

	// then the traces agree
	if traceHash(firstEvents) != traceHash(secondEvents) {
		t.Fatalf("TraceHash = %x on the first sim, %x on the second, want equal",
			traceHash(firstEvents), traceHash(secondEvents))
	}

	// and the run really moved monsters, so the hash is not the hash of nothing
	if len(eventsOfKind(firstEvents, kernel.KindMonsterMoved)) == 0 {
		t.Fatalf("the run emitted no MonsterMoved: %v", firstEvents)
	}
}

// TestTheMovementEventIsInsideTheTraceHash is the hash-coverage guard: filtering the
// KindMonsterMoved events out of a real trace must change the hash, otherwise the event
// is not actually in the hash and the determinism proof is vacuous.
//
// It is NOT a mutation probe of the emitter — it inspects a trace the real code
// produced. A true mutation probe deletes the emission and re-runs (that was the
// throwaway recorded in the wave log); this one keeps the coverage claim honest at the
// hash layer, and the name says which of the two it is.
func TestTheMovementEventIsInsideTheTraceHash(t *testing.T) {
	// given one sim and its full trace
	first := newWalkSim(t)
	full := first.run(120)

	// when the same ticks run with the movement event dropped from the trace
	stripped := dropKind(full, kernel.KindMonsterMoved)

	// then the hash moved
	if traceHash(full) == traceHash(stripped) {
		t.Fatalf("hash %x unchanged after dropping MonsterMoved: the event is not in the hash",
			traceHash(full))
	}
}

// TestMultiplayerGatesThePerTickAiSeedReanchor pins R6: the per-tick
// SetRndSeed(monster.aiSeed) is gbIsMultiplayer-gated (monster.cpp:4273-4278), so
// single player leaves every aiSeed alone and spends exactly the strategies'
// draws, while multiplayer re-anchors the ONE stream to each monster's aiSeed,
// burns the next word back into that seed, and then lets the strategy draw.
//
// All literals are hand-derived from the Borland step (state*0x015A4E35+1):
//
//	2588  → 2901319629 → 2099874674 → 170564251
//	fold(LCG(2588), 100)   = 21265 % 100 = 65    (the first strategy draw, SP)
//	fold(LCG^2(2588), 100) = 32041 % 100 = 41    (the second, SP; next word 170564251)
//	12345 → 1002789326 → 3785644967 → 2863258516
//	  aiSeed = abs(1002789326) = 1002789326
//	  roll   = abs(int32(3785644967)) >> 16 = 509322329 >> 16 = 7771 → 71
//	777   → 454516446  → 4073342967 → 698624036
//	  aiSeed = abs(454516446) = 454516446
//	  roll   = abs(int32(4073342967)) >> 16 = 221624329 >> 16 = 3381 → 81
func TestMultiplayerGatesThePerTickAiSeedReanchor(t *testing.T) {
	for _, tc := range []reanchorRow{
		{
			name:        "single player re-anchors nothing",
			flags:       ai.SimFlags{},
			wantSeeds:   []uint32{12345, 777},
			wantRolls:   []int32{65, 41},
			wantNextRaw: 170564251,
		},
		{
			name:        "multiplayer re-anchors each monster",
			flags:       ai.SimFlags{Multiplayer: true},
			wantSeeds:   []uint32{1002789326, 454516446},
			wantRolls:   []int32{71, 81},
			wantNextRaw: 698624036,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			// given two monsters whose aiSeed words the test plants
			h := newHarness(t, 1)
			placed := []*entities.Monster{
				h.spawnWith(world.Tile{X: 30, Y: 30}, placementRnd()),
				h.spawnWith(world.Tile{X: 33, Y: 30}, placementRnd()),
			}

			for i, seed := range []uint32{12345, 777} {
				placed[i].AiSeed = seed
			}

			// and a book seeded at the golden's seed, plus one recording strategy
			streams := kernel.NewStreams(2588)

			var rolls []int32

			state := &ai.State{
				World: h.world, Registry: h.reg, Profile: h.profile,
				Rnd: kernel.StreamRnd(streams, kernel.VanillaStream), Streams: streams, Flags: tc.flags,
			}
			strategies := map[string]ai.Strategy{"Test": recordStrategy(&rolls)}

			// when one tick runs
			ai.ProcessMonsters(state, strategies, 1)

			// then every monster's aiSeed is the row's, each strategy drew the
			// word the re-anchor left it, and the book is on the row's next word
			assertReanchored(t, reanchorRun{
				placed: placed, rolls: rolls, want: tc, next: kernel.StreamNext(streams, kernel.VanillaStream)(),
			})
		})
	}
}

// TestProcessMonstersSkipsTheEnemySearchOutOfSight is slice 3b's AI RED at the
// driver: ProcessMonsters runs UpdateEnemy ONLY for a monster whose tile is
// visible (monster.cpp:4288-4303), so a monster the reveal did not reach keeps
// the no-enemy bit its last search left — the wall between it and the hero means
// it never even looks.
func TestProcessMonstersSkipsTheEnemySearchOutOfSight(t *testing.T) {
	tests := []struct {
		name    string
		visible bool
		wantNo  bool
	}{
		{name: "a hidden monster runs no enemy search", visible: false, wantNo: true},
		{name: "a visible monster runs the search", visible: true, wantNo: false},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			// given a monster whose tile's visibility the world decides
			h := newHarness(t)
			monster := h.spawn(world.Tile{X: 40, Y: 40})
			monster.Flags = ai.FlagNoEnemy
			// activeForTicks == 0 is the second half of the gate
			// (monster.cpp:4288): the search runs on a monster that has been idle.
			monster.ActiveForTicks = 0
			h.world.targets = []ai.Target{
				{ID: 0, Tile: ai.Point{X: 30, Y: 40}, Future: ai.Point{X: 30, Y: 40}},
			}
			// the monster's own tile is the one the reveal answers for
			h.world.visible[world.Tile{X: 40, Y: 40}] = test.visible

			// when one monster pass runs over the kernel state
			ai.ProcessMonsters(h.kernelState(), nil, 1)

			// then the search ran exactly when the tile was visible
			gotNoEnemy := monster.Flags&ai.FlagNoEnemy != 0
			if gotNoEnemy != test.wantNo {
				t.Fatalf("no-enemy bit = %v on a %v tile, want %v", gotNoEnemy, test.visible, test.wantNo)
			}
		})
	}

	if hiddenMonsterCases != 2 {
		t.Fatalf("the sight gate has %d cases, want 2", hiddenMonsterCases)
	}
}

// TestProcessMonstersPrunesInvalidInSwapOrder pins DeleteMonsterList
// (monster.cpp:4228-4250, :4360): an invalid monster leaves ActiveMonsters by a
// swap with the last active slot, so the next tick's ids iterate in that order.
func TestProcessMonstersPrunesInvalidInSwapOrder(t *testing.T) {
	// given four placed monsters with the second one invalid
	h := newHarness(t)
	for i := range 4 {
		h.spawn(world.Tile{X: 40 + i, Y: 40})
	}
	dead, _ := h.reg.At(1)
	dead.IsInvalid = true
	state := h.kernelState()

	// when the monster pass runs
	ai.ProcessMonsters(state, map[string]ai.Strategy{}, 1)

	// then the invalid slot was swap-removed from the active order
	got := h.reg.ActiveIDs()
	want := []int{0, 3, 2}
	if len(got) != len(want) || got[0] != want[0] || got[1] != want[1] || got[2] != want[2] {
		t.Fatalf("ActiveIDs = %v, want %v (swap with the last active slot)", got, want)
	}
}

// recordStrategy is the one behaviour both R6 rows place on the test type: it
// ends the stance's animation so the mode machine advances, and records the
// strategy's own bounded draw.
func recordStrategy(rolls *[]int32) ai.Strategy {
	return func(s *ai.State, m *entities.Monster) {
		if m.Mode != ai.ModeStand {
			return
		}

		lastFrame(&m.AnimInfo)
		*rolls = append(*rolls, int32(s.Rnd(100)))
	}
}

// dropKind removes every event of one kind from a trace.
func dropKind(events []kernel.Event, kind kernel.Kind) []kernel.Event {
	out := make([]kernel.Event, 0, len(events))

	for _, ev := range events {
		if ev.Kind != kind {
			out = append(out, ev)
		}
	}

	return out
}

// assertReanchored pins one R6 run against its hand-derived row.
func assertReanchored(t *testing.T, run reanchorRun) {
	t.Helper()

	for i := range run.placed {
		if got := run.placed[i].AiSeed; got != run.want.wantSeeds[i] {
			t.Fatalf("monster %d aiSeed = %d, want %d", i, got, run.want.wantSeeds[i])
		}
	}

	if !slices.Equal(run.rolls, run.want.wantRolls) {
		t.Fatalf("strategy draws = %v, want %v", run.rolls, run.want.wantRolls)
	}

	if run.next != run.want.wantNextRaw {
		t.Fatalf("the next raw word = %d, want %d: that is the row's word budget", run.next, run.want.wantNextRaw)
	}
}
