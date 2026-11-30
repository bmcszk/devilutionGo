package ai_test

import (
	"testing"

	"github.com/bmcszk/devilutionGo/internal/game/entities"
	"github.com/bmcszk/devilutionGo/internal/game/kernel"
	"github.com/bmcszk/devilutionGo/internal/game/monsters/ai"
	"github.com/bmcszk/devilutionGo/internal/game/world"
)

// arrival is one walk arrival's expectation set.
type arrival struct {
	origin    ai.Point
	direction int8
	inMode    bool
	events    []kernel.Event
}

// TestRandomWalkDrawsExactlyTwoCoins pins RED B1: RandomWalk evaluates both
// FlipCoin() calls UNCONDITIONALLY, in program order, and DirOK consumes no roll
// at all (monster.cpp:1735-1753). The draw ORDER is the parity surface, so the
// scripted tape answers the first coin and the second coin and nothing else.
func TestRandomWalkDrawsExactlyTwoCoins(t *testing.T) {
	// given a monster standing in an open room, heading south
	h := newHarness(t, 0, 0)
	monster := h.spawn(world.Tile{X: 40, Y: 40})
	monster.Direction = uint8(ai.DirSouth)

	// when it random-walks along its own facing
	ok := ai.RandomWalk(h.kernelState(), monster, ai.DirSouth)

	// then it stepped and spent exactly the two coins, each with bound 2 (a coin
	// is GenerateRnd(2) == 0, FlipCoin, engine/random.cpp:105-109)
	if !ok {
		t.Fatal("RandomWalk refused an open room")
	}

	if h.tape.draws() != 2 {
		t.Fatalf("RandomWalk drew %d rolls %v, want exactly 2 (the two FlipCoins)", h.tape.draws(), h.tape.bounds)
	}

	if h.tape.bounds[0] != 2 || h.tape.bounds[1] != 2 {
		t.Fatalf("coin bounds = %v, want [2 2]", h.tape.bounds)
	}
}

// TestRandomWalkSpendsBothCoinsEvenWhenTheFirstDirectionWorks pins the same law in
// its sharper form: with the straight-ahead step already legal, the coins are STILL
// drawn, because upstream's `ok = ok || (…)` short-circuit happens INSIDE an `if
// (FlipCoin())` that has already been evaluated (monster.cpp:1741-1748).
func TestRandomWalkSpendsBothCoinsEvenWhenTheFirstDirectionWorks(t *testing.T) {
	// given an open room where every direction is walkable
	h := newHarness(t, 0, 1)
	monster := h.spawn(world.Tile{X: 40, Y: 40})

	// when the walk runs
	if !ai.RandomWalk(h.kernelState(), monster, ai.DirSouth) {
		t.Fatal("RandomWalk refused an open room")
	}

	// then both coins were still drawn
	if h.tape.draws() != 2 {
		t.Fatalf("drew %d rolls, want 2 even when the first direction is legal", h.tape.draws())
	}
}

// TestDirOKConsumesNoRoll pins the other half of RED B1: DirOK is a pure predicate
// (monster.cpp:4365-4392), so refusing or accepting a direction spends nothing.
func TestDirOKConsumesNoRoll(t *testing.T) {
	// given a monster whose western step is a wall
	h := newHarness(t)
	monster := h.spawn(world.Tile{X: 40, Y: 40})
	h.world.solid[ai.Tile(ai.StepTile(monster.Position.Tile, ai.DirWest))] = true

	// when both a legal and an illegal direction are tested
	legal := ai.DirOK(h.kernelState(), monster, ai.DirEast)
	illegal := ai.DirOK(h.kernelState(), monster, ai.DirWest)

	// then the answers differ and no roll was spent
	if !legal || illegal {
		t.Fatalf("DirOK = (%v east, %v west), want (true, false)", legal, illegal)
	}

	if h.tape.draws() != 0 {
		t.Fatalf("DirOK drew %d rolls, want 0", h.tape.draws())
	}
}

// TestDirOKLeashRejectsAtWalkingDistanceFour pins RED B3: a LEASHED minion may not
// step to a tile that is four or more tiles from its leader's future position on
// either axis (monster.cpp:4372-4376: `WalkingDistance(...) < 4`). Three is
// allowed, four is refused; an unled monster has no leash at all.
func TestDirOKLeashRejectsAtWalkingDistanceFour(t *testing.T) {
	// given a leashed minion at (41,40) with its leader's future at (44,40)
	h := newHarness(t).withLeash(4)
	minion := h.spawn(world.Tile{X: 41, Y: 40})
	leader := h.spawn(world.Tile{X: 44, Y: 40})
	ai.SetLeader(h.kernelState(), minion, h.leaderID(leader), ai.LeaderLeashed)
	leader.Position.Future = leader.Position.Tile

	// when it steps west, which lands it exactly four away
	refused := ai.DirOK(h.kernelState(), minion, ai.DirWest)

	// then the step is refused, because `4 < 4` is false
	if refused {
		t.Fatal("DirOK accepted a step that lands the minion exactly 4 from its leader")
	}

	// and it consumed no roll, DirOK being a pure predicate
	if h.tape.draws() != 0 {
		t.Fatalf("DirOK drew %d rolls, want 0", h.tape.draws())
	}
}

// TestDirOKLeashAllowsAtWalkingDistanceThree is the other side of the same bound:
// the leash is strict, so a step that lands three away is legal.
func TestDirOKLeashAllowsAtWalkingDistanceThree(t *testing.T) {
	// given
	h := newHarness(t).withLeash(4)
	minion := h.spawn(world.Tile{X: 41, Y: 40})
	leader := h.spawn(world.Tile{X: 44, Y: 40})
	ai.SetLeader(h.kernelState(), minion, h.leaderID(leader), ai.LeaderLeashed)
	leader.Position.Future = leader.Position.Tile

	// when it steps toward the leader
	accepted := ai.DirOK(h.kernelState(), minion, ai.DirEast)

	// then the step is legal, because it lands three away
	if !accepted {
		t.Fatal("DirOK refused a step that closes the leash to distance 2")
	}
}

// TestWalkInDirectionOccupiesTheFutureTileNegatively pins RED B2's first half:
// WalkInDirection marks the destination cell NEGATIVE (a monster in flight,
// monster.cpp:5045-5050) and records the step for MonsterWalk to apply.
func TestWalkInDirectionOccupiesTheFutureTileNegatively(t *testing.T) {
	// given
	h := newHarness(t)
	monster := h.spawn(world.Tile{X: 40, Y: 40})

	// when it starts walking west
	ai.Walk(h.kernelState(), monster, ai.DirWest)

	// then the stance is MoveSideways, the step is recorded, and the future cell
	// is occupied with the negative in-flight marker
	if monster.Mode != ai.ModeMoveSideways {
		t.Fatalf("mode = %d, want MoveSideways (west is a sideways step, monster.cpp:797-803)", monster.Mode)
	}

	wantX, wantY := ai.DirectionDelta(ai.DirWest)
	if monster.Var1 != int16(wantX) || monster.Var2 != int16(wantY) {
		t.Fatalf("var1/var2 = (%d, %d), want (%d, %d)", monster.Var1, monster.Var2, wantX, wantY)
	}

	if monster.Var3 != int8(ai.DirWest) {
		t.Fatalf("var3 = %d, want the walk direction %d", monster.Var3, ai.DirWest)
	}

	if monster.Position.Old != monster.Position.Tile {
		t.Fatalf("old = %v, want the origin tile %v", monster.Position.Old, monster.Position.Tile)
	}

	if monster.Position.Future != ai.StepTile(monster.Position.Tile, ai.DirWest) {
		t.Fatalf("future = %v, want %v", monster.Position.Future, ai.StepTile(monster.Position.Tile, ai.DirWest))
	}

	cell := h.world.occupancyOf(monster.Position.Future)
	if cell >= 0 {
		t.Fatalf("future cell = %d, want the negative in-flight marker", cell)
	}
}

// TestMonsterWalkArrivesOnTheLastFrame pins RED B2's second half: on the animation's
// last frame the old cell clears, the tile moves by (var1,var2), the new cell is
// re-occupied positively and a KindMonsterMoved event announces the arrival
// (monster.cpp:1093-1106).
func TestMonsterWalkArrivesOnTheLastFrame(t *testing.T) {
	// given a monster walking east, one frame from the end of its walk
	h := newHarness(t)
	monster := h.spawn(world.Tile{X: 40, Y: 40})
	ai.Walk(h.kernelState(), monster, ai.DirEast)

	origin := monster.Position.Tile
	lastFrame(&monster.AnimInfo)

	// when the stance advances
	inMode, events := ai.UpdateModeStance(h.kernelState(), monster, 0)

	// then the monster arrived and the pass announced it
	assertArrival(t, monster, arrival{origin: origin, direction: ai.DirEast, inMode: inMode, events: events})
	assertArrivalOccupancy(t, h, origin, monster.Position.Tile)
}

// assertArrival checks the arrival's state half and its announcement.
func assertArrival(t *testing.T, monster *entities.Monster, want arrival) {
	t.Helper()

	if !want.inMode {
		t.Fatal("MonsterWalk left the mode on the arrival frame")
	}

	if monster.Position.Tile != ai.StepTile(want.origin, want.direction) {
		t.Fatalf("tile = %v, want %v", monster.Position.Tile, ai.StepTile(want.origin, want.direction))
	}

	if monster.Mode != ai.ModeStand {
		t.Fatalf("mode = %d, want Stand after arriving", monster.Mode)
	}

	moved := movesOf(want.events)
	if len(moved) != 1 {
		t.Fatalf("events = %v, want one MonsterMoved", want.events)
	}

	if unpackTile(moved[0].B) != monster.Position.Tile {
		t.Fatalf("MonsterMoved tile = %v, want %v", unpackTile(moved[0].B), monster.Position.Tile)
	}
}

// assertArrivalOccupancy checks that the occupancy travelled with the monster: the
// origin is free and the destination holds it positively.
func assertArrivalOccupancy(t *testing.T, h *harness, origin, destination ai.Point) {
	t.Helper()

	if _, ok := h.world.Occupant(ai.Tile(origin)); ok {
		t.Fatal("the origin tile is still occupied after the arrival")
	}

	if id, ok := h.world.Occupant(ai.Tile(destination)); !ok || id != 0 {
		t.Fatalf("destination occupant = (%d, %v), want monster 0", id, ok)
	}
}
