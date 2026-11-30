package main

import (
	"testing"

	coreai "github.com/bmcszk/devilutionGo/internal/game/monsters/ai"
	"github.com/bmcszk/devilutionGo/internal/game/world"
)

// laneMonsterStepCases is how many cell states the walk contract names.
const laneMonsterStepCases = 4

// The lane's world must satisfy the kernel's seam; the compile assertion keeps the
// test file honest when the interface grows.
var _ coreai.World = laneAIWorld{}

// TestLaneMonsterStepRefusesTheInFlightAndPlayerCells pins the walk contract the
// whole kernel rests on: ai.World.MonsterStep promises "no player, no monster", and
// upstream's IsTileAvailable refuses on ANY dMonster cell — including the NEGATIVE
// one WalkInDirection writes on the tile a monster is walking INTO — and on dPlayer
// (monster.cpp:1794-1801, :5045-5050).
//
// The kernel's own tests could not see this: their hand-built world keeps a
// `blocked` set the test writes itself. This test backs the predicate with the REAL
// session grid, which is where the in-flight marker lives.
func TestLaneMonsterStepRefusesTheInFlightAndPlayerCells(t *testing.T) {
	tile := world.Tile{X: 20, Y: 20}

	tests := []struct {
		name    string
		arrange func(t *testing.T, state *world.State)
		want    bool
	}{
		{name: "an empty walkable tile is stepable", arrange: func(*testing.T, *world.State) {}, want: true},
		{name: "a standing monster blocks", arrange: standingOn(tile), want: false},
		{name: "a monster walking INTO the tile blocks", arrange: walkingInto(tile), want: false},
		{name: "the hero's own tile blocks", arrange: heroOn(tile), want: false},
	}

	// when each arrangement runs against a fresh session grid
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			// given the session grid in the case's arrangement
			state := world.NewState()
			test.arrange(t, state)

			// when the lane's monster step predicate answers for the tile
			got := (laneAIWorld{state: state}).MonsterStep(tile)

			// then it refuses exactly the cells IsTileAvailable refuses
			if got != test.want {
				t.Fatalf("MonsterStep(%v) = %v, want %v", tile, got, test.want)
			}
		})
	}

	// then the table covers every cell state IsTileAvailable reads
	assertCaseCount(t, len(tests), laneMonsterStepCases)
}

// assertCaseCount fails when a table lost (or grew) a case without the contract
// being revisited.
func assertCaseCount(t *testing.T, got, want int) {
	t.Helper()

	if got != want {
		t.Fatalf("the table holds %d cases, want %d", got, want)
	}
}

// standingOn puts a STANDING monster on the case's tile.
func standingOn(tile world.Tile) func(*testing.T, *world.State) {
	return func(_ *testing.T, state *world.State) { state.OccupyMonsterCell(3, tile) }
}

// walkingInto puts a monster IN FLIGHT on the case's tile: the negative cell.
func walkingInto(tile world.Tile) func(*testing.T, *world.State) {
	return func(_ *testing.T, state *world.State) { state.OccupyMonsterCellMoving(3, tile) }
}

// heroOn raises the session's hero onto the case's tile (setHero writes dPlayer).
func heroOn(tile world.Tile) func(*testing.T, *world.State) {
	return func(t *testing.T, state *world.State) {
		t.Helper()

		if !state.CreateFromPack(world.StartingPack{Class: 0}, tile) {
			t.Fatalf("CreateFromPack refused the hero tile %v", tile)
		}
	}
}
