package world_test

import (
	"testing"

	"github.com/bmcszk/devilutionGo/internal/game/world"
)

// scriptedMonsters is the MonsterView a test scripts: the ids the registry
// answers for, and whether each is still alive.
type scriptedMonsters map[int]bool

// MonsterAt implements world.MonsterView.
func (m scriptedMonsters) MonsterAt(id int) (alive, ok bool) {
	alive, ok = m[id]

	return alive, ok
}

// TestOccupyMonsterMarksItsTile pins dMonster occupancy (monster.cpp:302,
// occupyTile monster.cpp:5045-5050): the placed monster owns exactly the tile
// it stands on and no neighbour is claimed.
func TestOccupyMonsterMarksItsTile(t *testing.T) {
	// given an empty grid
	grid := world.NewGrid()

	// when monster 4 is placed on a tile
	tile := world.Tile{X: 10, Y: 20}
	if !grid.OccupyMonster(4, tile) {
		t.Fatalf("OccupyMonster(4, %v) = false, want true on an empty grid", tile)
	}

	// then that tile resolves back to monster 4 and its neighbours are free
	id, ok := grid.MonsterIDAt(tile)
	if !ok || id != 4 {
		t.Fatalf("MonsterIDAt(%v) = (%d, %t), want (4, true)", tile, id, ok)
	}

	for _, neighbour := range []world.Tile{{X: 9, Y: 20}, {X: 11, Y: 20}, {X: 10, Y: 19}, {X: 10, Y: 21}} {
		if id, ok := grid.MonsterIDAt(neighbour); ok {
			t.Fatalf("neighbour %v holds monster %d, want empty: occupancy is one tile (occupyTile)", neighbour, id)
		}
	}
}

// TestOccupyMonsterRefusesTakenTile pins the refusal: CanPlaceMonster's
// dMonster == 0 clause (monster.cpp:285) has no equivalent second occupancy.
func TestOccupyMonsterRefusesTakenTile(t *testing.T) {
	// given a tile monster 4 already stands on
	grid := world.NewGrid()
	tile := world.Tile{X: 10, Y: 20}
	grid.OccupyMonster(4, tile)

	// when monster 7 tries to take the same tile
	ok := grid.OccupyMonster(7, tile)

	// then the occupancy is refused and unchanged
	if ok {
		t.Fatalf("OccupyMonster(7, %v) = true, want false on an occupied tile", tile)
	}

	if id, _ := grid.MonsterIDAt(tile); id != 4 {
		t.Fatalf("MonsterIDAt(%v) = %d, want the first occupant 4", tile, id)
	}
}

// TestReleaseMonsterClearsOnlyItsOwnTile pins M_ClearSquares (monster.cpp:3948-3955):
// the release clears the cells holding this monster and nothing else.
func TestReleaseMonsterClearsOnlyItsOwnTile(t *testing.T) {
	// given two monsters on two tiles
	grid := world.NewGrid()
	mine := world.Tile{X: 10, Y: 20}
	other := world.Tile{X: 11, Y: 20}
	grid.OccupyMonster(4, mine)
	grid.OccupyMonster(5, other)

	// when monster 4's square is cleared with the wrong id
	wrongID := grid.ReleaseMonster(5, mine)

	// and cleared again with its own id
	rightID := grid.ReleaseMonster(4, mine)

	// then only the right id clears
	if wrongID {
		t.Fatalf("ReleaseMonster(5, %v) = true, want false: monster 5 stands elsewhere", mine)
	}

	if !rightID {
		t.Fatalf("ReleaseMonster(4, %v) = false, want true", mine)
	}

	// and only its own tile is free again
	if _, ok := grid.MonsterIDAt(mine); ok {
		t.Fatalf("MonsterIDAt(%v) still occupied after release", mine)
	}

	if id, ok := grid.MonsterIDAt(other); !ok || id != 5 {
		t.Fatalf("MonsterIDAt(%v) = (%d, %t), want (5, true): the other monster is untouched", other, id, ok)
	}
}

// TestTargetAtReportsLiveThenDead pins the target predicate the click gate
// reads (gate.go RuleDeadTarget): an empty tile is (false, false), a live
// monster (true, true) and a corpse (false, true).
func TestTargetAtReportsLiveThenDead(t *testing.T) {
	// given a grid with one live monster and a session view of the registry
	state := world.NewState()
	grid := state.Grid()
	tile := world.Tile{X: 10, Y: 20}
	grid.OccupyMonster(0, tile)
	state.SetMonsterView(scriptedMonsters{0: true})

	// when the three tile kinds are queried
	live, liveOK := state.TargetAt(tile)
	corpseTile := world.Tile{X: 12, Y: 20}
	grid.OccupyMonster(1, corpseTile)
	state.SetMonsterView(scriptedMonsters{0: true, 1: false})
	dead, deadOK := state.TargetAt(corpseTile)
	empty, emptyOK := state.TargetAt(world.Tile{X: 30, Y: 30})

	// then the tile answers for exactly what stands on it
	if !live || !liveOK {
		t.Fatalf("TargetAt(live) = (%t, %t), want (true, true)", live, liveOK)
	}

	if dead || !deadOK {
		t.Fatalf("TargetAt(corpse) = (%t, %t), want (false, true)", dead, deadOK)
	}

	if empty || emptyOK {
		t.Fatalf("TargetAt(empty) = (%t, %t), want (false, false)", empty, emptyOK)
	}
}

// TestSpawnAllowedBlocksLiveMonsterTile pins PosOkPlayer's monster branch
// (player.cpp:3099-3109): a tile a living monster stands on cannot host the
// player, and the same tile opens up once the monster is dead.
func TestSpawnAllowedBlocksLiveMonsterTile(t *testing.T) {
	// given a walkable tile a live monster stands on
	state := world.NewState()
	layout := openLayout()
	if _, ok := state.LoadLevel(layout, world.Tile{X: 1, Y: 1}, 1, 1); !ok {
		t.Fatal("LoadLevel: the open layout did not load")
	}

	tile := world.Tile{X: 5, Y: 5}
	state.Grid().OccupyMonster(0, tile)
	state.SetMonsterView(scriptedMonsters{0: true})

	// when the player asks to stand there while the monster lives
	aliveBlocked := state.SpawnAllowed(tile)

	// and asks again once the monster is a corpse
	state.SetMonsterView(scriptedMonsters{0: false})
	deadAllowed := state.SpawnAllowed(tile)

	// then the living monster blocks and the corpse does not
	if aliveBlocked {
		t.Fatal("SpawnAllowed(live monster tile) = true, want false (player.cpp:3106)")
	}

	if !deadAllowed {
		t.Fatal("SpawnAllowed(dead monster tile) = false, want true (player.cpp:3106)")
	}
}

// TestSpawnAllowedBlocksMonsterInTown pins the DTYPE_TOWN half of the monster
// branch (player.cpp:3100-3102): in town every occupied tile blocks, living or
// not, because the session has loaded no dungeon level.
func TestSpawnAllowedBlocksMonsterInTown(t *testing.T) {
	// given a session that never loaded a dungeon, with a corpse on a tile
	state := world.NewState()
	tile := world.Tile{X: 0, Y: 0}
	state.Grid().OccupyMonster(0, tile)
	state.SetMonsterView(scriptedMonsters{0: false})

	// when the player asks to stand there
	allowed := state.SpawnAllowed(tile)

	// then the town rule blocks it
	if allowed {
		t.Fatal("SpawnAllowed in town on an occupied tile = true, want false (player.cpp:3100-3102)")
	}
}

// TestPosOkPlayerRefusesAnInFlightMonsterCell pins player.cpp:3103: a negative
// dMonster cell (a monster walking into the tile) is never walkable for the hero,
// even though it is not a standing occupant.
func TestPosOkPlayerRefusesAnInFlightMonsterCell(t *testing.T) {
	// given a dungeon level whose tile holds a monster walking into it
	state := world.NewState()
	if _, ok := state.LoadLevel(openLayout(), world.Tile{X: 1, Y: 1}, 1, 1); !ok {
		t.Fatal("LoadLevel: the open layout did not load")
	}
	tile := world.Tile{X: 5, Y: 5}
	state.OccupyMonsterCellMoving(0, tile)
	state.SetMonsterView(scriptedMonsters{0: true})

	// when the hero's tile predicate judges it
	ok := state.PosOkPlayer(tile)

	// then the in-flight cell blocks the hero
	if ok {
		t.Fatal("PosOkPlayer accepted a tile with a negative in-flight monster cell")
	}
}
