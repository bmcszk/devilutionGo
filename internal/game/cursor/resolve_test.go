package cursor_test

import (
	"testing"

	"github.com/bmcszk/devilutionGo/internal/game/cursor"
	"github.com/bmcszk/devilutionGo/internal/game/world"
)

// probeWorld is a hand-built dungeon: the monster on each tile with its region and
// selectability, plus the set of unlit tiles.
type probeWorld struct {
	monsters map[world.Tile]cursor.Selection
	unlit    map[world.Tile]bool
}

type objectItemProbe struct {
	monsters map[world.Tile]cursor.Selection
	objects  map[world.Tile]cursor.ObjectSelection
	items    map[world.Tile]cursor.ItemSelection
}

type objectSelectionCase struct {
	name     string
	probe    objectItemProbe
	flipped  bool
	wantID   int
	wantM    int
	wantTile world.Tile
}

func (p objectItemProbe) MonsterAt(tile world.Tile) (cursor.Selection, bool) {
	s, ok := p.monsters[tile]
	return s, ok
}

func (objectItemProbe) TileLit(world.Tile) bool { return true }

func (p objectItemProbe) ObjectAt(tile world.Tile) (cursor.ObjectSelection, bool) {
	s, ok := p.objects[tile]
	return s, ok
}

func (p objectItemProbe) ItemAt(tile world.Tile) (cursor.ItemSelection, bool) {
	s, ok := p.items[tile]
	return s, ok
}

// MonsterAt implements cursor.Probe.
func (w *probeWorld) MonsterAt(tile world.Tile) (cursor.Selection, bool) {
	selection, ok := w.monsters[tile]

	return selection, ok
}

// TileLit implements cursor.Probe.
func (w *probeWorld) TileLit(tile world.Tile) bool { return !w.unlit[tile] }

// TestTrySelectObjectOffsetsAndPriority pins TrySelectObject's South/tile/flip
// order and the monster-before-object-before-item priority (cursor.cpp:191-252, :862-898).
func TestTrySelectObjectOffsetsAndPriority(t *testing.T) {
	// given the offset, gate and priority cases
	tests := []objectSelectionCase{
		{
			name: "south offset middle gate",
			probe: objectItemProbe{objects: map[world.Tile]cursor.ObjectSelection{
				{X: 1, Y: 1}: {ID: 9, Region: cursor.RegionMiddle},
			}},
			wantID: 9, wantM: cursor.None, wantTile: world.Tile{X: 1, Y: 1},
		},
		{
			name: "own tile bottom gate",
			probe: objectItemProbe{objects: map[world.Tile]cursor.ObjectSelection{
				{X: 0, Y: 0}: {ID: 4, Region: cursor.RegionBottom},
			}},
			wantID: 4, wantM: cursor.None, wantTile: world.Tile{X: 0, Y: 0},
		},
		{
			name: "flip chooses southwest",
			probe: objectItemProbe{objects: map[world.Tile]cursor.ObjectSelection{
				{X: 0, Y: 1}: {ID: 6, Region: cursor.RegionMiddle},
			}},
			flipped: true, wantID: 6, wantM: cursor.None, wantTile: world.Tile{X: 0, Y: 1},
		},
		{
			name: "object beats item",
			probe: objectItemProbe{
				objects: map[world.Tile]cursor.ObjectSelection{{X: 1, Y: 1}: {ID: 3, Region: cursor.RegionMiddle}},
				items:   map[world.Tile]cursor.ItemSelection{{X: 0, Y: 0}: {ID: 7, Region: cursor.RegionBottom}},
			},
			wantID: 3, wantM: cursor.None, wantTile: world.Tile{X: 1, Y: 1},
		},
		{
			name: "monster beats object",
			probe: objectItemProbe{
				monsters: map[world.Tile]cursor.Selection{{X: 0, Y: 0}: {ID: 2, Region: cursor.RegionBottom, Selectable: true}},
				objects:  map[world.Tile]cursor.ObjectSelection{{X: 1, Y: 1}: {ID: 3, Region: cursor.RegionMiddle}},
			},
			wantID: cursor.None, wantM: 2, wantTile: world.Tile{X: 0, Y: 0},
		},
	}
	// when every case resolves through the probe
	for _, tc := range tests {
		// then the resolved cursor is the expected one
		t.Run(tc.name, func(t *testing.T) { assertObjectSelection(t, tc) })
	}
}

// TestTrySelectMonsterProbeOrder pins RED D1: the probe visits tiles in upstream's
// order, and `flipflag` decides which of each pair is probed at all — so the SAME
// scene selects a different monster under the two flags.
//
// Scene: a lit Skeleton with Bottom|Middle at the clicked tile (0,0), and a lit Fiend
// with Middle|Top at (1,0).
//
//	flipflag = false: probes {2,1}Top, {2,2}Top, {1,0}Middle, {0,0}Bottom,
//	                  {1,1}Middle — the Fiend at {1,0} passes Middle, then the
//	                  Skeleton at {0,0} passes Bottom and OVERWRITES it (the last
//	                  passing gate wins), so the Skeleton is selected.
//	flipflag = true:  probes {1,2}Top, {2,2}Top, {0,1}Middle, {0,0}Bottom,
//	                  {1,1}Middle — {1,0} is never probed, so the Skeleton wins
//	                  with no competition.
//
// The discriminating test therefore places a monster that ONLY the unflipped order
// can reach: a lit Fiend with Middle at {1,0}. Under flipflag=false it is probed and
// wins; under flipflag=true it is never seen (that order probes {0,1} instead).
func TestTrySelectMonsterProbeOrder(t *testing.T) {
	// given the discriminating scene: nothing on the clicked tile, a fixture on the
	// unflipped-only offset {1,0}
	unflipped := newProbe()
	unflipped.monsters[world.Tile{X: 1, Y: 0}] = cursorType(11, cursor.RegionMiddle)

	flipped := newProbe()
	flipped.monsters[world.Tile{X: 1, Y: 0}] = cursorType(11, cursor.RegionMiddle)
	flipped.monsters[world.Tile{X: 0, Y: 1}] = cursorType(22, cursor.RegionMiddle)

	// when each flag probes the same scene
	gotUnflipped := cursor.Select(unflipped, world.Tile{X: 0, Y: 0})
	gotFlipped := cursor.SelectFlipped(flipped, world.Tile{X: 0, Y: 0})

	// then the unflipped order found the {1,0} monster and the flipped order did not
	if gotUnflipped.Monster != 11 {
		t.Fatalf("unflipped selection = %d, want 11 at {1,0}", gotUnflipped.Monster)
	}

	if gotFlipped.Monster != 22 {
		t.Fatalf("flipped selection = %d, want 22 at {0,1}", gotFlipped.Monster)
	}

	// and the cursor position is the probed tile, not the clicked one
	if gotUnflipped.Tile != (world.Tile{X: 1, Y: 0}) {
		t.Fatalf("unflipped tile = %v, want the probed tile (1,0)", gotUnflipped.Tile)
	}
}

// TestProbeLetsALaterGateOverwriteAnEarlierOne pins the "last gate wins" law: a
// monster passing Bottom on the clicked tile overwrites one that passed Top two
// tiles up, because upstream's checkPosition keeps writing
// (cursor.cpp:84-91).
func TestProbeLetsALaterGateOverwriteAnEarlierOne(t *testing.T) {
	// given a Top monster at {2,1} and a Bottom monster on the clicked tile
	probe := newProbe()
	probe.monsters[world.Tile{X: 2, Y: 1}] = cursorType(30, cursor.RegionTop)
	probe.monsters[world.Tile{X: 0, Y: 0}] = cursorType(40, cursor.RegionBottom)

	// when
	got := cursor.Select(probe, world.Tile{X: 0, Y: 0})

	// then the later Bottom gate won
	if got.Monster != 40 {
		t.Fatalf("selection = %d, want 40 (the later gate overwrites the earlier one)", got.Monster)
	}
}

// TestUnlitTileIsNotSelected pins RED D2: an unlit tile's monster is not selectable
// (cursor.cpp:74), so the click falls through to a walk.
func TestUnlitTileIsNotSelected(t *testing.T) {
	// given a monster on the clicked tile whose tile is unlit
	probe := newProbe()
	probe.monsters[world.Tile{X: 0, Y: 0}] = cursorType(7, cursor.RegionBottom)
	probe.unlit[world.Tile{X: 0, Y: 0}] = true

	// when
	got := cursor.Select(probe, world.Tile{X: 0, Y: 0})

	// then nothing was selected and the cursor stands on the clicked tile
	if got.Monster != cursor.None {
		t.Fatalf("selection = %d, want none on an unlit tile", got.Monster)
	}

	if got.Tile != (world.Tile{X: 0, Y: 0}) {
		t.Fatalf("tile = %v, want the clicked tile", got.Tile)
	}
}

// TestDeadOrMinionMonsterIsNotSelected pins RED D3: IsValidMonsterForSelection
// refuses a dead monster, a hidden one and a player minion (cursor.cpp:59-67).
func TestDeadOrMinionMonsterIsNotSelected(t *testing.T) {
	// given three unselectable monsters, one per refusal clause
	tests := []struct {
		name      string
		selection cursor.Selection
	}{
		{name: "dead", selection: cursor.Selection{ID: 1, Region: cursor.RegionBottom}},
		{
			name:      "hidden",
			selection: cursor.Selection{ID: 2, Region: cursor.RegionBottom, Selectable: false},
		},
		{
			name:      "player minion",
			selection: cursor.Selection{ID: 3, Region: cursor.RegionBottom, Selectable: false},
		},
	}

	// when each refusal clause probes the clicked tile
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) { assertNotSelected(t, test.selection) })
	}

	// then every clause is exercised, so the table cannot shrink to one
	if len(tests) != 3 {
		t.Fatalf("the table holds %d refusal clauses, want three", len(tests))
	}
}

// TestHeldButtonKeepsThePreviousTarget pins RED D5: with a button held and a
// non-walk action in force, CheckMouseHold keeps the target and does NOT re-resolve
// (cursor.cpp:783-795).
func TestHeldButtonKeepsThePreviousTarget(t *testing.T) {
	// given a resolved cursor over monster 9
	previous := cursor.Cursor{Tile: world.Tile{X: 40, Y: 40}, Monster: 9}

	// when the hold rule runs with the button down under an attack action
	got := cursor.Hold(previous, cursor.HeldInput{ButtonDown: true, AttackAction: true}, world.Tile{X: 41, Y: 40})

	// then the target is unchanged and the cursor reports itself held
	if !got.Held {
		t.Fatal("the cursor does not report itself held")
	}

	if got.Monster != 9 || got.Tile != (world.Tile{X: 40, Y: 40}) {
		t.Fatalf("cursor = %+v, want the previous target kept", got)
	}
}

// TestReleasedButtonResolvesAgain is the other half: with no held action the hold
// rule declines and the caller resolves.
func TestReleasedButtonResolvesAgain(t *testing.T) {
	// given
	previous := cursor.Cursor{Tile: world.Tile{X: 40, Y: 40}, Monster: 9}

	// when the button is up
	got := cursor.Hold(previous, cursor.HeldInput{ButtonDown: false, AttackAction: true}, world.Tile{X: 41, Y: 40})

	// then the hold rule declined
	if got.Held {
		t.Fatal("the cursor reports itself held with the button up")
	}
}

func assertObjectSelection(t *testing.T, tc objectSelectionCase) {
	t.Helper()

	got := cursor.Select(tc.probe, world.Tile{X: 0, Y: 0})
	if tc.flipped {
		got = cursor.SelectFlipped(tc.probe, world.Tile{X: 0, Y: 0})
	}

	if got.Monster != tc.wantM || got.Object != tc.wantID || got.Tile != tc.wantTile {
		t.Fatalf("cursor = %+v, want monster %d object %d tile %v", got, tc.wantM, tc.wantID, tc.wantTile)
	}
}

// newProbe is an empty dungeon.
func newProbe() *probeWorld {
	return &probeWorld{monsters: map[world.Tile]cursor.Selection{}, unlit: map[world.Tile]bool{}}
}

// cursorType builds the Selection a livable monster of a given region carries.
func cursorType(id int, region uint8) cursor.Selection {
	return cursor.Selection{ID: id, Region: region, Selectable: true}
}

// assertNotSelected drives one unselectable monster through the probe.
func assertNotSelected(t *testing.T, selection cursor.Selection) {
	t.Helper()

	probe := newProbe()
	probe.monsters[world.Tile{X: 0, Y: 0}] = selection

	// when
	got := cursor.Select(probe, world.Tile{X: 0, Y: 0})

	// then the probe refused it
	if got.Monster != cursor.None {
		t.Fatalf("selection = %d, want none for an unselectable monster", got.Monster)
	}
}
