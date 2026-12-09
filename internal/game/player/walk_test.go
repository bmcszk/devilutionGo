package player_test

// Slice 2a: the walk path and the walk stepping. Every literal here is
// HAND-DERIVED from the committed class row (WalkingFrames 8, ticksPerFrame 1)
// and upstream's frame rules:
//
//   - StartWalkAnimation's dungeon skip is -2 (player.cpp:139-148), so the walk
//     animation starts at currentFrame -2 and its LAST frame is 7: nine
//     processAnimation calls later (ProcessAnimationPending advances one in the
//     same tick, animationinfo.cpp:80-86).
//   - DoWalk moves the TILE on isLastFrame alone (player.cpp:417-422).
//
// One step therefore completes on the ninth tick after the click, and the five
// step path completes on ticks 9/17/25/33/41. The bean's illustrative
// "0/8/16/24/32/40" counted the frames 0..7 and left out the two skipped ones;
// the lane log records the correction with this derivation.

import (
	"testing"

	"github.com/bmcszk/devilutionGo/internal/game/entities"
	"github.com/bmcszk/devilutionGo/internal/game/kernel"
	"github.com/bmcszk/devilutionGo/internal/game/player"
	"github.com/bmcszk/devilutionGo/internal/game/world"
)

// TestSetPlrAnimsCopiesTheCommittedClassRow pins the seven frame words and the
// attack action frame SetPlrAnims writes for the sword+shield hero: the
// reference's InvBody 4/5 (itemdat.h weapon graphics 3 = SwordShield).
func TestSetPlrAnimsCopiesTheCommittedClassRow(t *testing.T) {
	// given a sword+shield warrior in a dungeon
	h := newHarness(t, world.Tile{X: 10, Y: 10})

	// when SetPlrAnims ran at the harness's construction
	counts := h.hero.AnimationFrameCounts

	// then every word is the class row's own number
	tests := []struct {
		name string
		got  int8
		want int8
	}{
		// the SAVE's record order: _pNFrames, _pWFrames, _pAFrames, _pSFrames,
		// _pHFrames, _pDFrames, _pBFrames (loadsave.cpp:1430-1466)
		{"_pNFrames", counts[0], 10},
		{"_pWFrames", counts[1], 8},
		{"_pAFrames", counts[2], 16},
		{"_pSFrames", counts[3], 20},
		{"_pHFrames", counts[4], 6},
		{"_pDFrames", counts[5], 20},
		{"_pBFrames", counts[6], 2},
		{"_pAFNum", h.hero.AFNum, 9},
		{"_pSFNum", h.hero.SFNum, 14},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.got != tt.want {
				t.Fatalf("%s = %d, want the class row's %d", tt.name, tt.got, tt.want)
			}
		})
	}
}

// TestSetPlrAnimsInTownUsesTheTownRow pins the town branch: a town session takes
// the row's townIdleFrames/townWalkingFrames (player.cpp:2220-2224).
func TestSetPlrAnimsInTownUsesTheTownRow(t *testing.T) {
	// given a town session
	h := newHarness(t, world.Tile{X: 10, Y: 10})
	h.s.Town = true

	// when
	if !h.s.SetPlrAnims() {
		t.Fatal("SetPlrAnims refused the committed class row in town")
	}

	// then the town counts are the row's town columns
	if got := h.hero.AnimationFrameCounts[0]; got != 20 {
		t.Fatalf("_pNFrames in town = %d, want the row's townIdleFrames 20", got)
	}

	if got := h.hero.AnimationFrameCounts[1]; got != 8 {
		t.Fatalf("_pWFrames in town = %d, want the row's townWalkingFrames 8", got)
	}
}

// TestMakePlrPathBuildsTheWholeCorridor pins MakePlrPath 1:1 (player.cpp:3114-3130)
// over the golden-pinned engine FindPath: a five-tile corridor yields five
// WALK_E steps and a WALK_NONE tail, and it does not touch the hero's tile.
//
//nolint:revive // the path x tail matrix is the AC; splitting it would hide which cell failed
func TestMakePlrPathBuildsTheWholeCorridor(t *testing.T) {
	// given a hero in the open
	h := newHarness(t, world.Tile{X: 20, Y: 20})
	target := world.Tile{X: 20 + 5*east.X, Y: 20 + 5*east.Y}

	// when
	events := h.s.WalkTo(target)

	// then the path holds five East steps and the tail is WALK_NONE
	for i := range 5 {
		if got := h.hero.Walkpath[i]; got != player.WalkE {
			t.Fatalf("walkpath[%d] = %d, want WALK_E %d", i, got, player.WalkE)
		}
	}

	for i := 5; i < entities.MaxPathLengthPlayer; i++ {
		if got := h.hero.Walkpath[i]; got != player.WalkNone {
			t.Fatalf("walkpath[%d] = %d, want WALK_NONE after the path", i, got)
		}
	}

	// and the click announced the path it built, not a move
	if len(events) != 1 || events[0].Kind != kernel.KindPlayerPathed || events[0].A != 5 {
		t.Fatalf("click events = %v, want one PlayerPathed of 5 steps", events)
	}

	if got := h.heroTile(); got != (world.Tile{X: 20, Y: 20}) {
		t.Fatalf("a click moved the hero to %v, want it still standing at (20,20)", got)
	}
}

// TestMakePlrPathOnTheSameTileWritesNothing pins the same-tile return
// (player.cpp:3116-3118): MakePlrPath itself does not even clear a path already
// queued — it returns before the search, so the array is untouched.
func TestMakePlrPathOnTheSameTileWritesNothing(t *testing.T) {
	// given a hero standing on the target with a path already queued
	h := newHarness(t, world.Tile{X: 20, Y: 20})
	queued := world.Tile{X: 20 + 2*east.X, Y: 20 + 2*east.Y}
	h.s.WalkTo(queued)
	before := h.hero.Walkpath

	// when MakePlrPath names the tile the hero's future position already is
	if steps := h.s.MakePlrPath(world.Tile{X: 20, Y: 20}); steps != 0 {
		t.Fatalf("same-tile MakePlrPath = %d steps, want 0", steps)
	}

	// then the queued path is untouched
	if h.hero.Walkpath != before {
		t.Fatalf("walkpath = %v, want the queued path kept: a same-tile target writes nothing",
			h.hero.Walkpath[:6])
	}
}

// TestWalkClickClearsTheQueuedPath pins OnWalk's ClrPlrPath (msg.cpp:1209-1220):
// a click REPLACES the path, so the second click's steps start the array over
// instead of being appended to the first one's.
func TestWalkClickClearsTheQueuedPath(t *testing.T) {
	// given a hero with a five-step path queued
	h := newHarness(t, world.Tile{X: 20, Y: 20})
	h.s.WalkTo(world.Tile{X: 20 + 5*east.X, Y: 20 + 5*east.Y})

	// when a second click names a nearer tile
	h.s.WalkTo(world.Tile{X: 20 + 2*east.X, Y: 20 + 2*east.Y})

	// then the array holds the second click's two steps and a WALK_NONE tail
	for i := range 2 {
		if got := h.hero.Walkpath[i]; got != player.WalkE {
			t.Fatalf("walkpath[%d] = %d, want the second click's WALK_E %d", i, got, player.WalkE)
		}
	}

	if got := h.hero.Walkpath[2]; got != player.WalkNone {
		t.Fatalf("walkpath[2] = %d, want WALK_NONE: the first click's tail is cleared", got)
	}
}

// TestMakePlrPathApproachStopsOneShort pins the endspace=false shape
// (player.cpp:3126-3128): the approach drops the last step, so the hero stops
// one tile away from the target.
func TestMakePlrPathApproachStopsOneShort(t *testing.T) {
	// given a hero in the open
	h := newHarness(t, world.Tile{X: 20, Y: 20})
	approach := world.Tile{X: 20 + 3*east.X, Y: 20 + 3*east.Y}
	gate := newHarness(t, world.Tile{X: 20, Y: 20})
	full := approach

	// when the approach is built and, for comparison, the whole path
	steps := gate.s.MakePlrPathApproach(approach)
	fullSteps := h.s.MakePlrPath(full)

	// then the approach keeps one step fewer
	if steps != 2 || fullSteps != 3 {
		t.Fatalf("approach = %d steps, full = %d steps, want 2 and 3", steps, fullSteps)
	}

	if got := gate.hero.Walkpath[2]; got != player.WalkNone {
		t.Fatalf("approach walkpath[2] = %d, want WALK_NONE: the last step is dropped", got)
	}
}

// TestMakePlrPathRefusesAnUnreachableTile pins the no-path return: a walled-in
// tile writes nothing, so nothing is queued and no event is raised.
func TestMakePlrPathRefusesAnUnreachableTile(t *testing.T) {
	// given a hero walled in by a ring of solid tiles
	h := newHarness(t, world.Tile{X: 20, Y: 20})
	wallRing(h, world.Tile{X: 20, Y: 20})

	// when the click names a tile outside the ring
	events := h.s.WalkTo(world.Tile{X: 26, Y: 20})

	// then no path is written and the click announces nothing
	if h.hero.Walkpath[0] != player.WalkNone {
		t.Fatalf("walkpath[0] = %d, want WALK_NONE: no path reaches the target", h.hero.Walkpath[0])
	}

	if len(events) != 0 {
		t.Fatalf("an unreachable click emitted %v, want nothing (no change, no event)", events)
	}
}

// TestWalkStepMovesTheTileOnTheLastFrame pins the stepping table: the tile moves
// on the walk animation's last frame, so a five-step path arrives on ticks
// 9/17/25/33/41 — the ninth tick of each step's nine-frame window
// (player.cpp:417-422, animationinfo.cpp:80-86).
//
//nolint:revive,cyclop // the tick x arrival table is the AC; splitting it would hide which cell failed
func TestWalkStepMovesTheTileOnTheLastFrame(t *testing.T) {
	// given a hero in the open and a five-tile East destination
	start := world.Tile{X: 20, Y: 20}
	h := newHarness(t, start)
	target := world.Tile{X: start.X + 5*east.X, Y: start.Y + 5*east.Y}

	// the tick each step's tile write lands on, hand-derived above
	arrivals := []struct {
		tick uint32
		tile world.Tile
	}{
		{9, world.Tile{X: start.X + 1*east.X, Y: start.Y + 1*east.Y}},
		{17, world.Tile{X: start.X + 2*east.X, Y: start.Y + 2*east.Y}},
		{25, world.Tile{X: start.X + 3*east.X, Y: start.Y + 3*east.Y}},
		{33, world.Tile{X: start.X + 4*east.X, Y: start.Y + 4*east.Y}},
		{41, world.Tile{X: start.X + 5*east.X, Y: start.Y + 5*east.Y}},
	}

	// when the click's tick and the ticks after it run
	click := walkClick(target)
	steps := 0
	modes := 0

	for tick := range uint32(46) {
		var event *kernel.Command
		if tick == 0 {
			event = &click
		}

		events := h.step(event)
		steps += countKind(events, kernel.KindPlayerStep)
		modes += countKind(events, kernel.KindPlayerModeChanged)

		// then the hero is standing still until its step's last frame
		want := start
		for _, arrival := range arrivals {
			if tick >= arrival.tick {
				want = arrival.tile
			}
		}

		if got := h.heroTile(); got != want {
			t.Fatalf("tick %d: hero tile = %v, want %v", tick, got, want)
		}

		// and the entity's future tile is the one the current step walks to
		if h.hero.Mode == entities.ModeWalk && h.hero.Position.Future == h.hero.Position.Tile {
			t.Fatalf("tick %d: walking with future == tile", tick)
		}
	}

	// and every step and both stances were announced
	if steps != 5 {
		t.Fatalf("PlayerStep events = %d, want 5 (one per completed step)", steps)
	}

	if modes < 2 {
		t.Fatalf("PlayerModeChanged events = %d, want at least the walk and the stand", modes)
	}

	// and the hero stood on the destination with no path left
	if got := h.heroTile(); got != target {
		t.Fatalf("final tile = %v, want the destination %v", got, target)
	}

	if h.hero.Mode != entities.ModeStand {
		t.Fatalf("final mode = %d, want standing", h.hero.Mode)
	}
}

// TestWalkStepMovesTheVisionSlot pins ChangeVisionXY on every completed walk step
// (player.cpp:427-428): the reveal slot follows the tile, never the sub-tile.
func TestWalkStepMovesTheVisionSlot(t *testing.T) {
	// given a hero in the open
	start := world.Tile{X: 20, Y: 20}
	h := newHarness(t, start)
	one := world.Tile{X: start.X + east.X, Y: start.Y + east.Y}

	// when one step completes
	h.step(ptr(walkClick(one)))

	for range uint32(10) {
		h.step(nil)
	}

	// then the vision slot was moved onto the arrived tile, and never onto a
	// tile the hero does not stand on
	if len(h.visionTiles) == 0 {
		t.Fatal("no ChangeVisionXY call: the reveal slot never followed the hero")
	}

	if got := h.visionTiles[len(h.visionTiles)-1]; got != one {
		t.Fatalf("last vision tile = %v, want the arrived tile %v", got, one)
	}
}

// TestBlockedStepLeavesTheHeroStanding pins PlrDirOK/HandleWalkMode
// (player.cpp:107-148): a direction the map refuses leaves the hero standing,
// writes no future move, and emits nothing (law 2).
//
//nolint:revive // the direction x wall matrix is the AC; splitting it would hide which cell failed
func TestBlockedStepLeavesTheHeroStanding(t *testing.T) {
	tests := []struct {
		name string
		dir  uint8
		wall world.Tile
	}{
		{"east wall", player.DirEast, world.Tile{X: 21, Y: 19}},
		{"west wall", player.DirWest, world.Tile{X: 19, Y: 21}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// given a hero whose step's future tile is solid
			h := newHarness(t, world.Tile{X: 20, Y: 20})
			setSolid(h, tt.wall)

			// when the walk mode is entered for that direction
			events := h.s.HandleWalkMode(tt.dir)

			// then the hero stands, keeps its future tile and announced nothing
			if h.hero.Mode != entities.ModeStand {
				t.Fatalf("mode = %d, want standing after a blocked step", h.hero.Mode)
			}

			if h.hero.Position.Future != h.hero.Position.Tile {
				t.Fatalf("future = %v, want the tile %v: a blocked step moves nobody",
					h.hero.Position.Future, h.hero.Position.Tile)
			}

			if len(events) != 0 {
				t.Fatalf("a blocked step emitted %v, want nothing", events)
			}
		})
	}
}
