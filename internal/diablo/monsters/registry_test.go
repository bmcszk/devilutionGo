package monsters_test

import (
	"testing"

	"github.com/bmcszk/devilutionGo/internal/game/entities"
	gamemonsters "github.com/bmcszk/devilutionGo/internal/game/monsters"
	"github.com/bmcszk/devilutionGo/internal/game/world"
)

// TestRegistryAnswersIdsAndLiveness pins the registry surface the attack and
// experience handlers resolve through: the placed id, its monster and its tile.
func TestRegistryAnswersIdsAndLiveness(t *testing.T) {
	// given a registry over an open grid
	state := openState(t)
	reg := gamemonsters.NewRegistry(gamemonsters.NewTypeTable([]gamemonsters.Type{fallenOne()}), state, diabloOptions())
	zero := func(int) int { return 0 }

	// when two monsters are placed
	first, firstOK := reg.Add(0, tile(20, 20), 0, zero, nil)
	second, secondOK := reg.Add(0, tile(21, 20), 1, zero, nil)

	// then the ids are sequential and addressable
	if !firstOK || !secondOK || first != 0 || second != 1 {
		t.Fatalf("Add ids = (%d,%t),(%d,%t), want (0,true),(1,true)", first, firstOK, second, secondOK)
	}

	monster, ok := reg.At(first)
	if !ok {
		t.Fatalf("At(%d) = false, want the placed monster", first)
	}

	if monster.Position.Tile.X != 20 || monster.Position.Tile.Y != 20 {
		t.Fatalf("At(%d).Position.Tile = %v, want (20,20)", first, monster.Position.Tile)
	}

	if !reg.Alive(first) {
		t.Fatalf("Alive(%d) = false, want true for a fresh monster", first)
	}

	if reg.Count() != 2 {
		t.Fatalf("Count = %d, want 2", reg.Count())
	}
}

// TestRegistryRefusesUnassignedIds pins the address guard: an id no placement
// assigned is not addressable and not alive.
func TestRegistryRefusesUnassignedIds(t *testing.T) {
	// given a registry with one monster
	state := openState(t)
	reg := gamemonsters.NewRegistry(gamemonsters.NewTypeTable([]gamemonsters.Type{fallenOne()}), state, diabloOptions())
	id, ok := reg.Add(0, tile(20, 20), 0, func(int) int { return 0 }, nil)
	if !ok {
		t.Fatal("Add: no monster placed")
	}

	// when an unassigned id and a negative id are queried
	_, unassigned := reg.At(id + 1)
	_, negative := reg.At(-1)

	// then neither is addressable
	if unassigned || negative {
		t.Fatalf("At(unassigned/negative) = (%t,%t), want (false,false)", unassigned, negative)
	}
}

// TestAliveFollowsWholeHitPoints pins Monster::hasNoLife (monster.h:488-491):
// hitPoints.whole() <= 0, i.e. fewer than one whole point on the 1/64 scale,
// which is what a lethal blow leaves behind.
func TestAliveFollowsWholeHitPoints(t *testing.T) {
	// given a registry with one monster
	state := openState(t)
	reg := gamemonsters.NewRegistry(gamemonsters.NewTypeTable([]gamemonsters.Type{fallenOne()}), state, diabloOptions())

	id, ok := reg.Add(0, tile(20, 20), 0, func(int) int { return 0 }, nil)
	if !ok {
		t.Fatal("Add: no monster placed")
	}

	monster, _ := reg.At(id)

	// when the hit points sit at one whole point
	monster.HitPoints = 1 << 6
	aliveAtOne := reg.Alive(id)

	// and when they sit one raw unit below it
	monster.HitPoints = (1 << 6) - 1
	deadBelowOne := reg.Alive(id)

	// then the whole-point boundary decides
	if !aliveAtOne {
		t.Fatalf("Alive at %d raw hit points = false, want true (one whole point)", 1<<6)
	}

	if deadBelowOne {
		t.Fatalf("Alive at %d raw hit points = true, want false (hasNoLife is whole() <= 0)", (1<<6)-1)
	}
}

// TestAddRefusesPastMaxMonsters pins AddMonster's budget guard
// (monster.cpp:3783-3790): with MaxMonsters alive the call returns no monster
// and changes nothing.
func TestAddRefusesPastMaxMonsters(t *testing.T) {
	// given a registry filled to MaxMonsters
	state := openState(t)
	reg := gamemonsters.NewRegistry(gamemonsters.NewTypeTable([]gamemonsters.Type{fallenOne()}), state, diabloOptions())
	zero := func(int) int { return 0 }

	for i := range entities.MaxMonsters {
		if _, ok := reg.Add(0, tile(i%world.SizeX, i/world.SizeX), 0, zero, nil); !ok {
			t.Fatalf("Add #%d refused before the budget", i)
		}
	}

	// when one more monster is placed
	_, ok := reg.Add(0, tile(0, 100), 0, zero, nil)

	// then the budget refuses it and the count is unchanged
	if ok {
		t.Fatal("Add past MaxMonsters = true, want the monster.cpp:3783 refusal")
	}

	if reg.Count() != entities.MaxMonsters {
		t.Fatalf("Count = %d after the refusal, want %d", reg.Count(), entities.MaxMonsters)
	}
}

// TestRegistryRefusesOccupiedTile pins the placement gate inside Add: the grid
// refuses a tile another monster already stands on, so no monster is created.
func TestRegistryRefusesOccupiedTile(t *testing.T) {
	// given a tile a monster already occupies
	state := openState(t)
	reg := gamemonsters.NewRegistry(gamemonsters.NewTypeTable([]gamemonsters.Type{fallenOne()}), state, diabloOptions())
	zero := func(int) int { return 0 }
	reg.Add(0, tile(20, 20), 0, zero, nil)

	// when a second monster is placed on it
	_, ok := reg.Add(0, tile(20, 20), 0, zero, nil)

	// then the placement is refused
	if ok {
		t.Fatal("Add on an occupied tile = true, want false")
	}
}

// TestMonsterAtReportsLivenessToTheWorld pins the MonsterView the grid slice
// reads (ADR-008: the game layer learns liveness through this seam).
func TestMonsterAtReportsLivenessToTheWorld(t *testing.T) {
	// given a registry with one live monster wired into the world slice
	state := openState(t)
	reg := gamemonsters.NewRegistry(gamemonsters.NewTypeTable([]gamemonsters.Type{fallenOne()}), state, diabloOptions())

	id, ok := reg.Add(0, tile(20, 20), 0, func(int) int { return 0 }, nil)
	if !ok {
		t.Fatal("Add: no monster placed")
	}

	state.SetMonsterView(reg)

	// when the world asks about the placed tile and about an unplaced id
	alive, occupied := state.TargetAt(tile(20, 20))
	_, unknown := reg.MonsterAt(id + 7)

	// then the live monster is addressable and an unknown id is not
	if !alive || !occupied {
		t.Fatalf("TargetAt(placed) = (%t,%t), want (true,true)", alive, occupied)
	}

	if unknown {
		t.Fatal("MonsterAt(unknown id) = true, want false")
	}
}

// openState is a session standing on an open walkable level, so placements need
// no committed corpus.
func openState(t *testing.T) *world.State {
	t.Helper()

	state := world.NewState()

	layout := &world.LevelLayout{
		Piece: make([]int, world.SizeX*world.SizeY),
		SOL:   make([]byte, 1),
	}

	if _, ok := state.LoadLevel(layout, tile(1, 1), 1, 1); !ok {
		t.Fatal("LoadLevel: the open layout did not load")
	}

	return state
}
