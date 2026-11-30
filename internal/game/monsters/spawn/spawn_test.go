package spawn_test

import (
	"testing"

	"github.com/bmcszk/devilutionGo/internal/game/monsters/spawn"
)

// openFloor is a world with every tile placeable and one transparency region.
type openFloor struct{}

// CanPlaceMonster reports every tile placeable.
func (openFloor) CanPlaceMonster(int, int) bool { return true }

// TransAt reports one region for every tile.
func (openFloor) TransAt(int, int) int8 { return 0 }

// TestProfileBandAndRetriesComeFromTheCaller pins the layer boundary: the anchor
// band, the retry budget and the leash radius are the caller's values, so a second
// ARPG places its packs on its own numbers without touching the algorithm.
func TestProfileBandAndRetriesComeFromTheCaller(t *testing.T) {
	// given a profile whose band is four tiles wide at the origin
	profile := spawn.Profile{BandOrigin: 0, BandSpan: 4, Retries: 1, ScatterIterations: 10, LeashRadius: 2}
	req := spawn.GroupRequest{Num: 1, Total: 8, Base: spawn.Stats{MaxHitPoints: 8, HitPoints: 8}}

	// when a one-monster pack is placed
	placement := spawn.PlaceGroup(openFloor{}, constRnd(0), profile, req)

	// then the anchor sits at the profile's origin and the pack landed there
	if len(placement.Tiles) != 1 || placement.Tiles[0].X != 0 || placement.Tiles[0].Y != 0 {
		t.Fatalf("placement = %v, want one monster at the profile's (0,0)", placement.Tiles)
	}
}

// TestVanillaCrossStepIsTheProfilesChoice pins the quirk as a profile flag: with it
// the second step moves the same way on both axes, without it the axes differ.
func TestVanillaCrossStepIsTheProfilesChoice(t *testing.T) {
	// given two profiles that differ only in the vanilla bug flag
	base := spawn.Profile{BandOrigin: 16, BandSpan: 80, Retries: 1, ScatterIterations: 10, LeashRadius: 4}
	vanilla, fixed := base, base
	vanilla.VanillaCrossStep = true
	fixed.VanillaCrossStep = false

	// and a tape whose first step rolls West twice: West is deltaX -1, deltaY +1,
	// so the bug moves y down by one where the fixed step moves it up by one
	tape := []int32{0, 1, 2, 2, 2, 3, 2, 2, 0, 0, 0, 0, 0, 0, 0, 0}
	req := spawn.GroupRequest{Num: 2, Total: 200, Base: spawn.Stats{MaxHitPoints: 8, HitPoints: 8}}

	// when both profiles run the same tape
	buggy := spawn.PlaceGroup(openFloor{}, scripted(t, tape), vanilla, req)
	correct := spawn.PlaceGroup(openFloor{}, scripted(t, tape), fixed, req)

	// then the buggy one added the X delta to y and the fixed one its own Y delta
	if got, want := buggy.Tiles, []spawn.Placed{{X: 16, Y: 17}, {X: 15, Y: 16}}; !sameTiles(got, want) {
		t.Fatalf("vanilla step placed %v, want %v: y += deltaX (monster.cpp:341)", got, want)
	}

	if got, want := correct.Tiles, []spawn.Placed{{X: 16, Y: 17}, {X: 15, Y: 18}}; !sameTiles(got, want) {
		t.Fatalf("fixed step placed %v, want %v: each axis takes its own delta", got, want)
	}
}

// TestMinionTransformIsTheProfilesFactor pins the leader-minion transform: the
// hit-point factor and the inherited intelligence are the caller's values.
func TestMinionTransformIsTheProfilesFactor(t *testing.T) {
	// given a profile that triples a minion's hit points and a leader at (20,20)
	profile := spawn.Profile{BandOrigin: 16, BandSpan: 80, Retries: 4, ScatterIterations: 20, LeashRadius: 4}
	profile.MinionHitPointFactor = 3

	req := spawn.GroupRequest{
		Num: 1, Total: 200, Base: spawn.Stats{MaxHitPoints: 8, HitPoints: 8, Frames: 4},
		Leader: &spawn.Leader{X: 20, Y: 20, Intelligence: 7}, Leashed: true,
	}

	// when the pack is placed
	placement := spawn.PlaceGroup(openFloor{}, constRnd(0), profile, req)

	// then the minion carries the factor's hit points and the leader's intelligence
	if len(placement.Tiles) != 1 {
		t.Fatalf("placed = %d monsters, want 1", len(placement.Tiles))
	}

	if placement.Tiles[0].MaxHitPoints != 24 || placement.Tiles[0].Intelligence != 7 {
		t.Fatalf("minion = (hp %d, int %d), want (24,7)",
			placement.Tiles[0].MaxHitPoints, placement.Tiles[0].Intelligence)
	}
}

// TestKeepsAnimationSkipsTheFrameRoll pins the animation exception as a type flag:
// a type that keeps its animation consumes no frame roll and reports -1.
func TestKeepsAnimationSkipsTheFrameRoll(t *testing.T) {
	// given a leader pack whose type keeps its animation
	profile := spawn.Profile{BandOrigin: 16, BandSpan: 80, Retries: 4, ScatterIterations: 20, LeashRadius: 4}
	req := spawn.GroupRequest{
		Num: 1, Total: 200, Base: spawn.Stats{MaxHitPoints: 8, HitPoints: 8, Frames: 4, KeepsAnimation: true},
		Leader: &spawn.Leader{X: 20, Y: 20}, Leashed: true,
	}

	// when the pack is placed
	placement := spawn.PlaceGroup(openFloor{}, constRnd(0), profile, req)

	// then no frame was rolled
	if placement.Tiles[0].StartFrame != -1 {
		t.Fatalf("StartFrame = %d, want -1 for a type that keeps its animation",
			placement.Tiles[0].StartFrame)
	}
}

// sameTiles compares placements by tile only, which is what the step shapes.
func sameTiles(got, want []spawn.Placed) bool {
	if len(got) != len(want) {
		return false
	}

	for i := range got {
		if got[i].X != want[i].X || got[i].Y != want[i].Y {
			return false
		}
	}

	return true
}

// scripted is a GenerateRnd source that answers the tape in order and fails on a
// draw past its end: the roll count is part of what the test pins.
func scripted(t *testing.T, tape []int32) spawn.Rnd {
	t.Helper()

	next := 0

	return spawn.Rnd{GenerateRnd: func(bound int32) int32 {
		if next >= len(tape) {
			t.Fatalf("draw #%d past the scripted tape (%d entries)", next+1, len(tape))
		}

		value := tape[next]
		next++

		if value < 0 || value >= bound {
			t.Fatalf("script roll %d = %d outside [0,%d)", next, value, bound)
		}

		return value
	}}
}

// constRnd answers every draw with 0.
func constRnd(int32) spawn.Rnd {
	return spawn.Rnd{GenerateRnd: func(int32) int32 { return 0 }}
}
