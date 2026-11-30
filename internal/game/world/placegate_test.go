package world_test

import (
	"testing"

	"github.com/bmcszk/devilutionGo/internal/game/kernel"
	"github.com/bmcszk/devilutionGo/internal/game/world"
)

// scriptedPlacement is the PlacementView a test scripts: the live monster count
// and the tiles the placement predicate accepts.
type scriptedPlacement struct {
	active, total int
	blocked       map[world.Tile]bool
}

// MonsterBudget implements world.PlacementView.
func (p scriptedPlacement) MonsterBudget() (active, total int) { return p.active, p.total }

// CanPlaceMonster implements world.PlacementView.
func (p scriptedPlacement) CanPlaceMonster(tile world.Tile) bool { return !p.blocked[tile] }

// TestGateDropsPlacePastBudget pins the monster-budget rule (AddMonster's
// ActiveMonsterCount < MaxMonsters guard, monster.cpp:3783-3790): a placement
// past the level budget can change nothing, so the gate drops it (ADR-018 law 6).
func TestGateDropsPlacePastBudget(t *testing.T) {
	// given a gate over a full level
	gate := world.NewGate(world.NewState(), 0)
	gate.SetPlacementView(scriptedPlacement{active: 200, total: 200})

	// when one more monster is placed
	rule := gate.Reject(placeCommand(world.Tile{X: 20, Y: 20}))

	// then the budget rule drops it
	if rule != world.RuleMonsterBudget {
		t.Fatalf("place past the budget rejected with %q, want %q", rule, world.RuleMonsterBudget)
	}
}

// TestGateDropsPlaceOnOccupiedTile pins the placement-tile rule
// (CanPlaceMonster, monster.cpp:282-290): a tile the level cannot host is
// dropped before any handler runs.
func TestGateDropsPlaceOnOccupiedTile(t *testing.T) {
	// given a gate whose level refuses one tile
	tile := world.Tile{X: 20, Y: 20}
	gate := world.NewGate(world.NewState(), 0)
	gate.SetPlacementView(scriptedPlacement{active: 0, total: 200, blocked: map[world.Tile]bool{tile: true}})

	// when a monster is placed there
	blocked := gate.Reject(placeCommand(tile))

	// and when one is placed on a free tile
	free := gate.Reject(placeCommand(world.Tile{X: 21, Y: 20}))

	// then only the occupied tile is refused
	if blocked != world.RuleTileOccupied {
		t.Fatalf("place on the occupied tile rejected with %q, want %q", blocked, world.RuleTileOccupied)
	}

	if free != world.RuleAccepted {
		t.Fatalf("place on the free tile rejected with %q, want accepted", free)
	}
}

// placeCommand is one KindPlaceMonster command: A the monster type index, B and
// C the tile.
func placeCommand(tile world.Tile) kernel.Command {
	return kernel.Command{Kind: kernel.KindPlaceMonster, A: 0, B: int32(tile.X), C: int32(tile.Y)}
}
