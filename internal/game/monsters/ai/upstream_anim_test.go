package ai_test

import (
	"testing"

	"github.com/bmcszk/devilutionGo/internal/game/kernel"
	"github.com/bmcszk/devilutionGo/internal/game/monsters"
	"github.com/bmcszk/devilutionGo/internal/game/monsters/ai"
	"github.com/bmcszk/devilutionGo/internal/game/world"
)

// TestStandAnimationProgressSurvivesIdleAndFace pins upstream's on-the-fly
// ChangeAnimationData: MonsterIdle and CheckStandAnimationIsLoaded rebind the Stand
// sequence without restarting its frame counter.
func TestStandAnimationProgressSurvivesIdleAndFace(t *testing.T) {
	// given a standing monster mid-sequence
	h := newHarness(t)
	monster := h.spawn(world.Tile{X: 40, Y: 40})
	monster.AnimInfo.CurrentFrame = 3
	monster.AnimInfo.TickCounterOfCurrentFrame = 0
	state := h.kernelState()

	// when idle rebinds Stand and a behaviour re-faces it
	ai.MonsterIdle(state, monster)
	if monster.AnimInfo.CurrentFrame != 3 {
		t.Fatalf("MonsterIdle restarted the Stand frame to %d, want the advanced frame 3",
			monster.AnimInfo.CurrentFrame)
	}

	// then
	ai.CheckStandAnimationIsLoaded(state, monster, int8(ai.DirNorth))
	if monster.AnimInfo.CurrentFrame != 3 {
		t.Fatalf("CheckStandAnimationIsLoaded restarted the Stand frame to %d, want 3",
			monster.AnimInfo.CurrentFrame)
	}
}

// TestWalkStartsOnTheSkippedFrameAndArrivesOneTickLater pins WalkInDirection's
// numSkippedFrames = -1 (monster.cpp:820): the walk sequence starts at frame -1
// and its last-frame arrival lands one tick later than a frame-0 start.
func TestWalkStartsOnTheSkippedFrameAndArrivesOneTickLater(t *testing.T) {
	// given a standing monster in an open room
	h := newHarness(t)
	monster := h.spawn(world.Tile{X: 40, Y: 40})
	origin := monster.Position.Tile
	state := h.kernelState()

	// when the walk begins
	if !ai.Walk(state, monster, ai.DirEast) {
		t.Fatal("Walk refused an open step")
	}
	if monster.AnimInfo.CurrentFrame != -1 {
		t.Fatalf("walk start frame = %d, want the skipped frame -1", monster.AnimInfo.CurrentFrame)
	}

	// then the arrival is on the fifth pass: four Walk frames starting at -1 plus
	// the initiation tick
	arrived := 0
	for tick := uint32(1); tick <= 12; tick++ {
		ai.ProcessMonsters(state, map[string]ai.Strategy{}, tick)
		if monster.Position.Tile != origin {
			arrived = int(tick)
			break
		}
	}
	if arrived != 5 {
		t.Fatalf("walk arrived on pass %d, want 5 (the four-frame Walk from -1)", arrived)
	}
}

// TestTickAnimationReversesOnLockAndSkipsOnAllowSpecial pins ProcessMonsters'
// animation tick (monster.cpp:4337-4339): LOCK_ANIMATION reverses the sequence and
// ALLOW_SPECIAL skips the advance entirely.
func TestTickAnimationReversesOnLockAndSkipsOnAllowSpecial(t *testing.T) {
	// given a standing monster with the LOCK_ANIMATION flag
	h := newHarness(t)
	locked := h.spawn(world.Tile{X: 40, Y: 40})
	locked.AnimInfo.CurrentFrame = 3
	locked.Flags |= 1 << 1
	state := h.kernelState()

	// when the pass ticks its animation
	ai.ProcessMonsters(state, map[string]ai.Strategy{}, 1)
	if locked.AnimInfo.CurrentFrame != 2 {
		t.Fatalf("locked animation frame = %d, want 2 (advanced in reverse)", locked.AnimInfo.CurrentFrame)
	}

	// then a monster with ALLOW_SPECIAL does not advance at all
	special := h.spawn(world.Tile{X: 42, Y: 42})
	special.AnimInfo.CurrentFrame = 3
	special.Flags |= 1 << 2
	ai.ProcessMonsters(state, map[string]ai.Strategy{}, 2)
	if special.AnimInfo.CurrentFrame != 3 {
		t.Fatalf("ALLOW_SPECIAL animation frame = %d, want the frozen frame 3", special.AnimInfo.CurrentFrame)
	}
}

// TestStartMonsterGotHitClearsTheFlightCell pins M_StartHit's M_ClearSquares
// (monster.cpp:3968-3986): a hard hit on a walking monster loses the step and
// clears the in-flight tile it was walking into, not only its old standing cell.
func TestStartMonsterGotHitClearsTheFlightCell(t *testing.T) {
	// given a monster in flight from {40,40} into {41,40} on a real session grid
	state := world.NewState()
	reg := monsters.NewRegistry(monsters.NewTypeSet([]monsters.Type{testType}), state, monsters.Options{
		Capacity: 4, HitPointsShift: 6, RollHP: func(monsters.Type, kernel.Rnd) int { return 1 << 6 },
	})
	aiWorld := ai.StateWorld{State: state}
	_ = t
	id, ok := reg.Add(0, world.Tile{X: 40, Y: 40}, 0, func(int) int { return 0 }, nil)
	if !ok {
		t.Fatal("Add refused the tile")
	}
	monster, _ := reg.At(id)
	s := &ai.State{World: aiWorld, Registry: reg}
	if !ai.Walk(s, monster, ai.DirEast) {
		t.Fatal("Walk refused the open step")
	}
	old := world.Tile{X: monster.Position.Old.X, Y: monster.Position.Old.Y}
	future := world.Tile{X: monster.Position.Future.X, Y: monster.Position.Future.Y}

	// when a hard hit snaps it back and re-occupies its old tile
	ai.StartMonsterGotHit(s, monster)

	// then the in-flight destination cell is free again
	if cell := state.Grid().Occupancy.Monster[future.Y][future.X]; cell != 0 {
		t.Fatalf("in-flight cell %d = %d after the interrupt, want 0", future, cell)
	}

	// and the monster stands positively on its old tile
	if cell := state.Grid().Occupancy.Monster[old.Y][old.X]; cell != int32(id+1) {
		t.Fatalf("old cell %v = %d, want positive occupant %d", old, cell, id+1)
	}
}
