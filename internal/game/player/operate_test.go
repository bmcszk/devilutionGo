package player_test

import (
	"testing"

	"github.com/bmcszk/devilutionGo/internal/game/kernel"
	"github.com/bmcszk/devilutionGo/internal/game/player"
	"github.com/bmcszk/devilutionGo/internal/game/world"
)

type operateStub struct {
	pos      world.Tile
	calls    int
	adjacent bool
}

func (*operateStub) FindObject(world.Tile) (int, bool)       { return 0, true }
func (s *operateStub) ObjectPosition(int) (world.Tile, bool) { return s.pos, true }
func (*operateStub) ObjectSolid(int) bool                    { return false }
func (*operateStub) ObjectDoor(int) bool                     { return false }
func (*operateStub) ObjectBreakable(int) bool                { return false }
func (s *operateStub) AdjacentToObject(world.Tile, int) bool { return s.adjacent }
func (s *operateStub) OperateObject(int, *kernel.Streams) []kernel.Event {
	s.calls++
	return nil
}

// TestOperateClickArmsAndExecutesTheObjectDestination pins ACTION_OPERATE:
// a KindMouseObject click finds the object and the next standing pass runs it.
func TestOperateClickArmsAndExecutesTheObjectDestination(t *testing.T) {
	// given a hero standing beside a scripted object
	h := newHarness(t, world.Tile{X: 30, Y: 30})
	stub := &operateStub{pos: world.Tile{X: 30, Y: 30}, adjacent: true}
	h.s.Operate = stub
	click := kernel.Command{Kind: kernel.KindMouseObject, C: int32(30)<<16 | int32(30)}

	// when the click reaches the kernel
	h.step(ptr(click))

	// then the destination ran the object exactly once
	if stub.calls != 1 {
		t.Fatalf("operate calls = %d, want 1", stub.calls)
	}
	if h.hero.DestAction != player.ActionNone {
		t.Fatalf("destAction = %d after the operate pass, want ACTION_NONE", h.hero.DestAction)
	}
}

// TestOperateNotAdjacentLeavesTheObjectAlone pins the adjacency gate.
func TestOperateNotAdjacentLeavesTheObjectAlone(t *testing.T) {
	// given a hero beside an object the adjacency predicate refuses
	h := newHarness(t, world.Tile{X: 30, Y: 30})
	stub := &operateStub{pos: world.Tile{X: 32, Y: 32}, adjacent: false}
	h.s.Operate = stub
	click := kernel.Command{Kind: kernel.KindMouseObject, C: int32(30)<<16 | int32(30)}

	// when the click runs
	h.step(ptr(click))

	// then nothing operated and the destination cleared
	if stub.calls != 0 {
		t.Fatalf("operate calls = %d, want 0", stub.calls)
	}
	if h.hero.DestAction != player.ActionNone {
		t.Fatalf("destAction = %d, want ACTION_NONE", h.hero.DestAction)
	}
}
