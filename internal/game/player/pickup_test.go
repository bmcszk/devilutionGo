package player_test

// Slice 2b, the pickup half: ACTION_PICKUPAITEM fires at the action frame, not on
// the click (player.cpp:1274-1293). The row is armed by the click, the hero
// walks the approach's steps, and the item is taken when the hero stands within
// one tile of it — the `x <= 1 && y <= 1` clause the row is gated on.

import (
	"testing"

	"github.com/bmcszk/devilutionGo/internal/game/kernel"
	"github.com/bmcszk/devilutionGo/internal/game/player"
	"github.com/bmcszk/devilutionGo/internal/game/world"
)

// TestPickupFiresWhenTheHeroReachesTheItem pins the two-tile approach: the click
// arms ACTION_PICKUPAITEM, one walk step completes, and the item is taken on the
// tick the hero arrives.
//
//nolint:revive,cyclop // the click x arrival matrix is the AC; splitting it would hide which cell failed
func TestPickupFiresWhenTheHeroReachesTheItem(t *testing.T) {
	// given a floor item two tiles from the hero
	hero := world.Tile{X: 10, Y: 10}
	h := newHarness(t, hero)
	h.placeItem(3, world.Tile{X: hero.X + 2, Y: hero.Y})

	// when the pickup click's tick runs
	click := pickupClick(3)
	events := h.step(&click)

	// then the destination was armed and nothing was taken yet
	if got := h.hero.DestAction; got != player.ActionPickupAItem {
		t.Fatalf("destAction = %d after the click, want ACTION_PICKUPAITEM %d", got, player.ActionPickupAItem)
	}

	if len(h.pickup.taken) != 0 {
		t.Fatalf("taken = %v in the click's pass, want nothing: the pickup waits for the arrival", h.pickup.taken)
	}

	if indexOfKind(events, kernel.KindPlayerPathed) < 0 {
		t.Fatalf("click events = %v, want the approach path it armed", events)
	}

	// when the approach plays out
	takenTick := -1
	pickedUpTick := -1

	for tick := uint32(1); tick <= 12; tick++ {
		events := h.step(nil)

		if takenTick < 0 && len(h.pickup.taken) > 0 {
			takenTick = int(tick)
		}

		if pickedUpTick < 0 && indexOfKind(events, kernel.KindItemPickedUp) >= 0 {
			pickedUpTick = int(tick)
		}
	}

	// then the item was taken on the tick the step's tile moved (the ninth tick
	// of the walk step, player.cpp:417-422), the pickup announced once, and the
	// destination was cleared
	if takenTick != 9 || pickedUpTick != 9 {
		t.Fatalf("taken on tick %d, announced on tick %d, want both on tick 9", takenTick, pickedUpTick)
	}

	if got := h.pickup.taken; len(got) != 1 || got[0] != 3 {
		t.Fatalf("taken = %v, want the one item index 3", got)
	}

	if h.hero.DestAction != player.ActionNone {
		t.Fatalf("destAction = %d after the pickup, want ACTION_NONE", h.hero.DestAction)
	}
}

// TestPickupTakesAnAdjacentItemInTheClicksOwnPass pins the in-reach half: an item
// already within one tile needs no walk, so the destination fires in the tick the
// click armed it (the click is dispatched before the pass that reads it,
// diablo.cpp:1526-1531).
func TestPickupTakesAnAdjacentItemInTheClicksOwnPass(t *testing.T) {
	// given an item on the tile east of the hero
	hero := world.Tile{X: 10, Y: 10}
	h := newHarness(t, hero)
	h.placeItem(1, world.Tile{X: hero.X + 1, Y: hero.Y})

	// when
	click := pickupClick(1)
	events := h.step(&click)

	// then
	if indexOfKind(events, kernel.KindItemPickedUp) < 0 {
		t.Fatalf("events = %v, want KindItemPickedUp in the click's pass", events)
	}

	if len(h.pickup.taken) != 1 {
		t.Fatalf("taken = %v, want the item taken once", h.pickup.taken)
	}
}

// TestPickupRefusedByTheSinkAnnouncesNothing pins the _iRequest guard's shape
// (player.cpp:1276, :1286): a request already in flight changes nothing, so no
// pickup is taken and no second pickup event is raised — and upstream's PM_STAND
// tail still clears the destination after the row ran (player.cpp:1304-1306), so
// the hero is left standing, not re-armed.
func TestPickupRefusedByTheSinkAnnouncesNothing(t *testing.T) {
	// given a sink that refuses the take, as the in-flight guard does
	hero := world.Tile{X: 10, Y: 10}
	h := newHarness(t, hero)
	h.placeItem(2, world.Tile{X: hero.X + 1, Y: hero.Y})
	h.pickup.refuse = true

	// when
	click := pickupClick(2)
	events := h.step(&click)

	// then nothing was announced, nothing was taken, and the destination was
	// cleared by the stand's tail
	if indexOfKind(events, kernel.KindItemPickedUp) >= 0 {
		t.Fatalf("events = %v, want no pickup: the request was refused", events)
	}

	if len(h.pickup.taken) != 0 {
		t.Fatalf("taken = %v, want nothing: the request was refused", h.pickup.taken)
	}

	if h.hero.DestAction != player.ActionNone {
		t.Fatalf("destAction = %d, want ACTION_NONE: the stand's tail clears it", h.hero.DestAction)
	}
}

// TestPickupClickOnNoItemArmsNothing pins the content guard: a click on an index
// the floor does not hold changes nothing.
func TestPickupClickOnNoItemArmsNothing(t *testing.T) {
	// given
	h := newHarness(t, world.Tile{X: 10, Y: 10})

	// when
	events := h.s.GoToItem(7, false)

	// then
	if len(events) != 0 {
		t.Fatalf("a click on no item emitted %v, want nothing", events)
	}

	if h.hero.DestAction != player.ActionNone {
		t.Fatalf("destAction = %d, want ACTION_NONE", h.hero.DestAction)
	}
}
