package player_test

import (
	"testing"

	"github.com/bmcszk/devilutionGo/internal/game/kernel"
	"github.com/bmcszk/devilutionGo/internal/game/player"
	"github.com/bmcszk/devilutionGo/internal/game/world"
)

type breakableOperate struct {
	pos world.Tile
}

func (breakableOperate) FindObject(world.Tile) (int, bool)                 { return 7, true }
func (b breakableOperate) ObjectPosition(int) (world.Tile, bool)           { return b.pos, true }
func (breakableOperate) ObjectSolid(int) bool                              { return false }
func (breakableOperate) ObjectDoor(int) bool                               { return false }
func (breakableOperate) ObjectBreakable(int) bool                          { return true }
func (breakableOperate) AdjacentToObject(world.Tile, int) bool             { return true }
func (breakableOperate) OperateObject(int, *kernel.Streams) []kernel.Event { return nil }

// TestChainedAttackReAimsAtTheActionFrame pins the PM_ATTACK chain branch.
func TestChainedAttackReAimsAtTheActionFrame(t *testing.T) {
	// given a swing with a second attack click armed mid-swing
	h := newHarness(t, world.Tile{X: 10, Y: 10})
	h.placeMonster(0, world.Tile{X: 11, Y: 10})
	h.s.AttackMonster(0)
	h.step(nil)
	h.s.AttackMonster(0)
	for h.hero.AnimInfo.CurrentFrame < h.hero.AFNum {
		h.step(nil)
	}
	// when the action frame arrives
	h.step(nil)
	// then the chained destination fired
	if got := h.hero.DestAction; got != player.ActionNone {
		t.Fatalf("destAction = %d, want ACTION_NONE %d after the action frame", got, player.ActionNone)
	}
}

// TestChainedOperateOnBreakableStartsAnAttack pins the PM_ATTACK operate branch.
func TestChainedOperateOnBreakableStartsAnAttack(t *testing.T) {
	// given a mid-swing hero with an adjacent breakable operate armed
	h := newHarness(t, world.Tile{X: 10, Y: 10})
	h.s.Operate = breakableOperate{pos: world.Tile{X: 10, Y: 11}}
	h.s.StartAttackNow(player.DirSouthEast)
	h.hero.AnimInfo.CurrentFrame = h.hero.AFNum
	h.hero.DestAction = player.ActionOperate
	h.hero.DestParam1 = 7
	// when the action frame arrives
	events := h.step(nil)
	// then a new attack stance began
	if countKind(events, kernel.KindPlayerModeChanged) != 1 {
		t.Fatalf("attack stance events = %d, want 1", countKind(events, kernel.KindPlayerModeChanged))
	}
}
