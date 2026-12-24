package player_test

import (
	"testing"

	"github.com/bmcszk/devilutionGo/internal/game/world"
)

// TestAttackMonsterRetargetsAMovingMonster pins CheckNewPath's per-tick
// MakePlrPath (player.cpp:1082-1093): an armed ACTION_ATTACKMON recomputes the
// path to the monster's future tile each tick, so a target that walks away is
// chased instead of abandoned.
func TestAttackMonsterRetargetsAMovingMonster(t *testing.T) {
	// given a hero that clicked an attack on a monster four tiles east
	h := newHarness(t, world.Tile{X: 10, Y: 10})
	h.placeMonster(0, world.Tile{X: 14, Y: 10})
	h.placeMonster(1, world.Tile{X: 12, Y: 10})
	h.step(ptr(attackClick()))

	// when the monster moves to a tile four steps south before the hero arrives
	moved := world.Tile{X: 10, Y: 14}
	h.s.Targets = targetTable{0: moved}
	for range 80 {
		h.step(nil)
	}

	// then the hero chased the new future tile and stands adjacent to it
	end := h.heroTile()
	dist := max(abs(end.X-moved.X), abs(end.Y-moved.Y))
	if dist > 1 {
		t.Fatalf("hero ended at %v, distance %d from the moved monster %v, want adjacent", end, dist, moved)
	}
}

func abs(v int) int {
	if v < 0 {
		return -v
	}

	return v
}
