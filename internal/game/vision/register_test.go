package vision_test

// Slice 3b: the per-tick pass. Register wires ONE kernel command that runs
// ProcessLightList THEN ProcessVisionList (diablo.cpp:1544-1545 order) for the
// single player, and it announces the reveal it made — and nothing when the
// lists were already clean (ADR-018 law 2).
//
// The session RED lives here too: a wall between the hero and a monster six
// tiles east keeps the monster's tile out of the visible set, and IsTileLit is
// false behind the wall and true in the corridor in front of it.

import (
	"testing"

	"github.com/bmcszk/devilutionGo/internal/game/kernel"
	"github.com/bmcszk/devilutionGo/internal/game/vision"
	"github.com/bmcszk/devilutionGo/internal/game/world"
	"github.com/bmcszk/devilutionGo/internal/light"
)

const (
	// sessionHeroX/sessionHeroY is where the session RED's hero stands.
	sessionHeroX = 10
	sessionHeroY = 10
	// sessionWallGap is how many tiles east of the hero the BlockLight wall sits,
	// and sessionMonsterGap where the monster stands — one tile past it.
	sessionWallGap    = 4
	sessionMonsterGap = 6
	// sessionLightRadius is _pLightRad's default (player.cpp:2334).
	sessionLightRadius = 10
	// strayVisionSlack bounds how much the flagged-tile count may drift across a
	// move: the two corridor ends are not identically shaped, so a handful of
	// tiles differ; a missing DoUnVision adds the whole old footprint (~320).
	strayVisionSlack = 20
)

// sessionRig is one live session with the vision slot activated and the light
// pool empty: the shape both boots build.
type sessionRig struct {
	state   *world.State
	visions *light.VisionList
	lights  *light.LightList
}

// TestProcessVisionAnnouncesTheReveal is the pass's law-2 pin: the first tick
// with a dirty list emits ONE KindVisionProcessed, a tick with a clean list emits
// nothing, and a second reveal after a move emits one more.
func TestProcessVisionAnnouncesTheReveal(t *testing.T) {
	// given a registered pass over a session with an activated vision slot
	live := newSessionRig(t)
	k := kernel.New(nil, nil)
	vision.Register(k, live.state, live.visions, live.lights)

	// when the first tick runs
	k.Submit(kernel.Command{Kind: kernel.KindProcessVision})
	events := k.Pass(1)

	// then the dirty list was revealed and announced once
	assertVisionEvents(t, events, 1, world.Tile{X: sessionHeroX, Y: sessionHeroY}, sessionLightRadius)

	// and a second pass with nothing changed is silent
	k.Submit(kernel.Command{Kind: kernel.KindProcessVision})
	if quiet := k.Pass(2); len(quiet) != 0 {
		t.Fatalf("a clean list emitted %d events, want none", len(quiet))
	}

	// and a move dirties the list again
	live.visions.ChangeXY(0, light.Point{X: sessionHeroX + 1, Y: sessionHeroY})

	k.Submit(kernel.Command{Kind: kernel.KindProcessVision})
	assertVisionEvents(t, k.Pass(3), 1, world.Tile{X: sessionHeroX + 1, Y: sessionHeroY}, sessionLightRadius)
}

// TestProcessVisionHidesTheMonsterBehindAWall is slice 3b's session RED: after
// one pass the monster's tile behind a BlockLight wall is NOT visible, the
// corridor in front of the wall IS lit, and the wall's far side is not.
func TestProcessVisionHidesTheMonsterBehindAWall(t *testing.T) {
	// given a hero in a corridor with one BlockLight wall between it and a monster
	live := newSessionRig(t)
	k := kernel.New(nil, nil)
	vision.Register(k, live.state, live.visions, live.lights)

	// when one pass runs
	k.Submit(kernel.Command{Kind: kernel.KindProcessVision})
	k.Pass(1)

	// then the corridor in front of the wall is visible and lit
	if !live.state.Grid().IsTileVisible(sessionHeroX+1, sessionHeroY) ||
		!live.state.Grid().IsTileLit(sessionHeroX+1, sessionHeroY) {
		t.Fatal("the corridor tile next to the hero is not visible+lit, want the reveal to reach it")
	}

	// and the monster behind the wall is neither visible nor lit
	monsterTile := world.Tile{X: sessionHeroX + sessionMonsterGap, Y: sessionHeroY}
	if live.state.Grid().IsTileVisible(monsterTile.X, monsterTile.Y) {
		t.Fatalf("the monster's tile %v is visible through a BlockLight wall, want it hidden", monsterTile)
	}

	if live.state.Grid().IsTileLit(monsterTile.X, monsterTile.Y) {
		t.Fatalf("the monster's tile %v is lit through a BlockLight wall, want it dark", monsterTile)
	}

	// and the cursor probe's PRODUCTION TileLit refuses that monster
	if vision.TileLit(live.state, monsterTile) {
		t.Fatal("the production TileLit reports the hidden monster's tile as lit")
	}
}

// TestProcessVisionDrawsTheLightList is the light half of the one command: a
// light the pool still owes a redraw is drawn by the pass, so the session's
// dLight ends the tick with the cone stamped into it. It also pins the light
// pool's wall skip (lighting.cpp:392): a light buried in a solid tile draws
// nothing, "don't spoil the surprise".
//
// The ORDER inside the command — ProcessLightList then ProcessVisionList,
// diablo.cpp:1544-1545 — has no observable consequence in this session shape:
// the two passes write disjoint arrays (dLight/dPreLight versus dFlags), so no
// assertion here can discriminate it and a probe that reordered them would pass
// on the first run, which is the broken-probe class. The order is upstream's and
// is carried by the handler's own sequence; it is recorded, not faked.
func TestProcessVisionDrawsTheLightList(t *testing.T) {
	// given a session whose light pool holds one undrawn torch at the hero
	live := newSessionRig(t)
	live.state.Lights().InitLight(light.DTYPE_CATHEDRAL)
	live.lights.AddLight(light.Point{X: sessionHeroX, Y: sessionHeroY}, sessionLightRadius)

	if got := live.state.Lights().Current[sessionHeroX][sessionHeroY]; got == 0 {
		t.Fatalf("the hero's tile is already fully bright (%d) before the pass, the light half is untested", got)
	}

	k := kernel.New(nil, nil)
	vision.Register(k, live.state, live.visions, live.lights)

	// when one pass runs
	k.Submit(kernel.Command{Kind: kernel.KindProcessVision})
	k.Pass(1)

	// then the light was drawn (the centre of a cone is full brightness) and the
	// pool owes nothing more
	if got := live.state.Lights().Current[sessionHeroX][sessionHeroY]; got != 0 {
		t.Fatalf("the hero's tile light = %d after the pass, want 0: ProcessLightList did not draw", got)
	}

	if live.lights.Pending() {
		t.Fatal("the light pool still owes a redraw after the pass, want ProcessLightList to have run")
	}
}

// TestProcessVisionSkipsALightInsideAWall pins the pool's solid-tile skip
// (lighting.cpp:392-393) on the session grid: a light whose tile is solid
// brightens nothing.
func TestProcessVisionSkipsALightInsideAWall(t *testing.T) {
	// given a light standing ON the corridor's BlockLight wall — which is also a
	// solid tile in this layout
	live := newSessionRig(t)
	live.state.Lights().InitLight(light.DTYPE_CATHEDRAL)
	wall := light.Point{X: sessionHeroX + sessionWallGap, Y: sessionHeroY}
	live.lights.AddLight(wall, sessionLightRadius)

	k := kernel.New(nil, nil)
	vision.Register(k, live.state, live.visions, live.lights)

	// when one pass runs
	k.Submit(kernel.Command{Kind: kernel.KindProcessVision})
	k.Pass(1)

	// then nothing was drawn around it
	if got := live.state.Lights().Current[wall.X][wall.Y]; got != light.LightsMax {
		t.Fatalf("a light inside a wall brightened its own tile to %d, want it skipped", got)
	}
}

// TestActivateAtHydrateIsTheRegistrationSeam is the hydrate seam
// (player.cpp:2510): the registered activation puts the hero's slot on its tile.
func TestActivateAtHydrateIsTheRegistrationSeam(t *testing.T) {
	// given a session with no vision yet
	live := newSessionRig(t)

	// when the hydrate seam runs
	vision.Activate(live.visions, world.Tile{X: sessionHeroX, Y: sessionHeroY}, sessionLightRadius)

	// then the slot is live at the hero's tile and a reveal is pending
	if !live.visions.Pending() {
		t.Fatal("Activate left the list clean, want a pending reveal")
	}

	k := kernel.New(nil, nil)
	vision.Register(k, live.state, live.visions, live.lights)

	k.Submit(kernel.Command{Kind: kernel.KindProcessVision})
	assertVisionEvents(t, k.Pass(1), 1, world.Tile{X: sessionHeroX, Y: sessionHeroY}, sessionLightRadius)
}

// TestProcessVisionClearsTheOldTileOnAMove is the DoUnVision half, and the guard
// for this wave's first mutation probe: when the hero moves, the reveal around
// the OLD tile must be cleared before the new one is cast (lighting.cpp:449-459),
// so nothing behind the hero stays Visible or Lit.
//
// The move is far enough that the new reveal cannot reach the old centre —
// a one-tile move legitimately re-reveals the tile the hero left, which would
// make a short-move assertion pass for the wrong reason. Skip DoUnVision on the
// old tile and the old footprint stays flagged: the "stray Lit tiles" the probe
// names, and the flag count grows by a whole second footprint.
func TestProcessVisionClearsTheOldTileOnAMove(t *testing.T) {
	// given a session revealed at the hero's tile
	live := newSessionRig(t)
	k := kernel.New(nil, nil)
	vision.Register(k, live.state, live.visions, live.lights)

	k.Submit(kernel.Command{Kind: kernel.KindProcessVision})
	k.Pass(1)

	before := countVisionFlags(live.state)

	// when the hero teleports well beyond the radius and the next pass runs
	far := light.Point{X: sessionHeroX + 3*sessionLightRadius, Y: sessionHeroY}
	live.visions.ChangeXY(0, far)
	k.Submit(kernel.Command{Kind: kernel.KindProcessVision})
	k.Pass(2)

	// then the tile the hero LEFT carries neither reveal bit
	if live.state.Grid().IsTileVisible(sessionHeroX, sessionHeroY) ||
		live.state.Grid().IsTileLit(sessionHeroX, sessionHeroY) {
		t.Fatal("the tile the hero left is still revealed, want DoUnVision to have cleared it")
	}

	// and the flagged-tile count did not grow by a second footprint: the corridor
	// the wall bounds is the same size at both ends, so the count may drift by a
	// few tiles but a MISSING DoUnVision adds a whole footprint (measured: 323
	// before, 329 after with the clear, 646 without it)
	if after := countVisionFlags(live.state); after > before+strayVisionSlack {
		t.Fatalf("vision-flagged tiles grew %d -> %d after the move, want no stray reveal", before, after)
	}
}

// newSessionRig builds the corridor session the REDs walk.
func newSessionRig(t *testing.T) *sessionRig {
	t.Helper()

	state := corridorState(t, sessionWallGap)
	visions := light.NewVisionList()
	visions.Activate(light.Point{X: sessionHeroX, Y: sessionHeroY}, sessionLightRadius, 0)

	return &sessionRig{state: state, visions: visions, lights: light.NewLightList()}
}

// assertVisionEvents pins one pass's event list: exactly one KindVisionProcessed
// carrying the revealed tile and radius.
func assertVisionEvents(t *testing.T, events []kernel.Event, count int, tile world.Tile, radius int) {
	t.Helper()

	if len(events) != count {
		t.Fatalf("pass emitted %d events (%v), want %d", len(events), events, count)
	}

	if count == 0 {
		return
	}

	want := kernel.Event{
		Kind: kernel.KindVisionProcessed,
		A:    int32(tile.Y*world.SizeX + tile.X),
		B:    int32(radius),
	}

	got := events[0]
	if got.Kind != want.Kind || got.A != want.A || got.B != want.B {
		t.Fatalf("event = %+v, want %+v", got, want)
	}
}

// countVisionFlags counts the tiles carrying either reveal bit: the number the
// stray-vision probe reads.
func countVisionFlags(state *world.State) int {
	grid := state.Grid()
	count := 0

	for y := range world.SizeY {
		for x := range world.SizeX {
			if grid.Flags[y][x]&(world.FlagVisible|world.FlagLit) != 0 {
				count++
			}
		}
	}

	return count
}
