package ai_test

import (
	"testing"

	"github.com/bmcszk/devilutionGo/internal/game/monsters/ai"
	"github.com/bmcszk/devilutionGo/internal/game/world"
)

// stateWorldMonsterStepCases is how many cell states the walk contract names.
const stateWorldMonsterStepCases = 4

// The generic world must satisfy the kernel's seam; the compile assertion keeps the
// test file honest when the interface grows.
var _ ai.World = ai.StateWorld{}

// TestStateWorldMonsterStepRefusesTheInFlightAndPlayerCells pins the walk contract the
// whole kernel rests on: ai.World.MonsterStep promises "no player, no monster", and
// upstream's IsTileAvailable refuses on ANY dMonster cell — including the NEGATIVE
// one WalkInDirection writes on the tile a monster is walking INTO — and on dPlayer
// (monster.cpp:1794-1801, :5045-5050).
//
// The kernel's own tests cannot see this: their hand-built world keeps a `blocked`
// set the test writes itself. This test backs the predicate with the REAL session
// grid, which is where the in-flight marker lives. It followed the adapter out of cmd
// (the adapter is ai.StateWorld now) so the contract stays pinned at its subject.
func TestStateWorldMonsterStepRefusesTheInFlightAndPlayerCells(t *testing.T) {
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

			// when the world's monster step predicate answers for the tile
			got := (ai.StateWorld{State: state}).MonsterStep(tile)

			// then it refuses exactly the cells IsTileAvailable refuses
			if got != test.want {
				t.Fatalf("MonsterStep(%v) = %v, want %v", tile, got, test.want)
			}
		})
	}

	// then the table covers every cell state IsTileAvailable reads
	assertStateWorldCaseCount(t, len(tests), stateWorldMonsterStepCases)
}

// TestSightHidesAMonsterBehindAWall is slice 3b's AI RED: with the session
// grid's own flags bound as the Sight, a monster the reveal did not reach does
// NOT get its enemy search (monster.cpp:4288-4303's isMonsterVisible gate), and
// the monster one tile away that the reveal DID reach does.
//
// The world is the real adapter over a real session grid, so the two answers are
// the flags the vision pass wrote and nothing else.
func TestSightHidesAMonsterBehindAWall(t *testing.T) {
	// given a grid whose visible set holds exactly one tile
	state := world.NewState()
	state.Grid().Flags[10][10] = world.FlagVisible | world.FlagLit
	sight := ai.NewSight(state)

	// when the query answers for the seen and the unseen tile
	seen := sight.Visible(ai.Point{X: 10, Y: 10})
	unseen := sight.Visible(ai.Point{X: 14, Y: 10})

	// then only the revealed tile is visible, and only it is lit
	if !seen {
		t.Fatal("the revealed tile is not visible, want the flag read")
	}

	if unseen {
		t.Fatal("an unrevealed tile is visible, want the grid's flags read")
	}

	if !sight.TileLit(ai.Point{X: 10, Y: 10}) || sight.TileLit(ai.Point{X: 14, Y: 10}) {
		t.Fatal("TileLit disagrees with the grid's Lit flag")
	}

	// and the StateWorld over that sight answers the same, so the AI gate sees it
	bound := ai.StateWorld{State: state, Sight: sight}
	if bound.Visible(ai.Point{X: 14, Y: 10}) {
		t.Fatal("StateWorld.Visible reports an unrevealed tile visible with Sight bound")
	}
}

// TestStateWorldTargetsAndStepReadTheHerosFutureTile pins the walking-hero half of
// IsTileAvailable and UpdateEnemy (monster.cpp:1794-1801, :679-710): while the hero
// is mid-step, its position.future is the target tile monsters track and the tile
// they may not enter.
func TestStateWorldTargetsAndStepReadTheHerosFutureTile(t *testing.T) {
	// given a session with the hero standing on {40,40} and walking to {41,40}
	state := world.NewState()
	if !state.CreateFromPack(world.StartingPack{Class: 0}, world.Tile{X: 40, Y: 40}) {
		t.Fatal("CreateFromPack refused the hero tile")
	}
	state.SetHeroFuture(world.Tile{X: 41, Y: 40})
	bound := ai.StateWorld{State: state}

	// when the enemy candidate and the monster step query read the world
	targets := bound.Targets()
	stepIntoFuture := bound.MonsterStep(world.Tile{X: 41, Y: 40})

	// then the target's future is the tile the hero will stand on
	if len(targets) != 1 || targets[0].Tile != (ai.Point{X: 40, Y: 40}) ||
		targets[0].Future != (ai.Point{X: 41, Y: 40}) {
		t.Fatalf("targets = %+v, want Tile {40,40} and Future {41,40}", targets)
	}

	// and the in-flight player cell refuses a monster's step, as dPlayer does
	if stepIntoFuture {
		t.Fatal("MonsterStep accepted the hero's future tile while the hero walks into it")
	}
}

// assertStateWorldCaseCount fails when a table lost (or grew) a case without the
// contract being revisited.
func assertStateWorldCaseCount(t *testing.T, got, want int) {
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
