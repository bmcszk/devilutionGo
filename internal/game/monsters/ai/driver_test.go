package ai_test

import (
	"testing"

	"github.com/bmcszk/devilutionGo/internal/game/entities"
	"github.com/bmcszk/devilutionGo/internal/game/kernel"
	"github.com/bmcszk/devilutionGo/internal/game/monsters/ai"
	"github.com/bmcszk/devilutionGo/internal/game/world"
)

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
