package game_test

import (
	"testing"

	"github.com/bmcszk/devilutionGo/internal/engine/animation"
	"github.com/bmcszk/devilutionGo/internal/game"
	"github.com/bmcszk/devilutionGo/internal/game/cursor"
	"github.com/bmcszk/devilutionGo/internal/game/world"
)

// fakeProbe is a cursor probe with no monsters.
type fakeProbe struct{}

// holdProbe is a one-monster probe whose targetable and lit state tests mutate.
type holdProbe struct {
	monsterID   int
	monsterTile world.Tile
	targetable  bool
	lit         bool
}

func (fakeProbe) MonsterAt(world.Tile) (cursor.Selection, bool) { return cursor.Selection{}, false }
func (fakeProbe) TileLit(world.Tile) bool                       { return true }

func (p *holdProbe) MonsterAt(tile world.Tile) (cursor.Selection, bool) {
	if tile != p.monsterTile || p.monsterID == cursor.None {
		return cursor.Selection{}, false
	}

	return cursor.Selection{ID: p.monsterID, Region: cursor.RegionBottom, Selectable: true}, true
}

func (p *holdProbe) TileLit(world.Tile) bool { return p.lit }

func (p *holdProbe) MonsterTargetable(id int) bool {
	return id == p.monsterID && p.targetable && p.lit
}

func TestScreenGeometryUsesRecordedSurface(t *testing.T) {
	// given the recorded surface widths and the first press's pixel and view
	cases := []struct {
		name string
		g    game.ScreenGeometry
		want world.Tile
	}{
		{"640x480", game.ScreenGeometry{Width: 640, Height: 480}, world.Tile{X: 77, Y: 45}},
		{"768x480", game.ScreenGeometry{Width: 768, Height: 480}, world.Tile{X: 76, Y: 46}},
	}
	results := make([]world.Tile, len(cases))

	// when each surface resolves the press
	for i, tc := range cases {
		t.Run(tc.name, func(*testing.T) {
			results[i] = tc.g.ScreenToTile(world.Tile{X: 77, Y: 46}, 338, 164)
		})
	}

	// then each result matches its surface's measured tile
	for i, tc := range cases {
		if results[i] != tc.want {
			t.Fatalf("ScreenToTile = %v, want %v", results[i], tc.want)
		}
	}
}

func TestPanelAreasAndCover(t *testing.T) {
	// given the recorded 768x480 surface
	g := game.ScreenGeometry{Width: 768, Height: 480}

	// when its panel areas and cover predicate are read
	areas := g.PanelAreas()

	// then the layout is the 768 geometry and covers nothing
	if areas.Main != (game.Rect{X: 64, Y: 352, Width: 640, Height: 128}) {
		t.Fatalf("main panel = %+v", areas.Main)
	}
	if areas.Left != (game.Rect{X: 0, Y: 0, Width: 320, Height: 352}) {
		t.Fatalf("left panel = %+v", areas.Left)
	}
	if areas.Right != (game.Rect{X: 448, Y: 0, Width: 320, Height: 352}) {
		t.Fatalf("right panel = %+v", areas.Right)
	}
	if g.CanPanelsCoverView() {
		t.Fatal("768x480 panels must not cover the view")
	}
	if !(game.ScreenGeometry{Width: 640, Height: 480}).CanPanelsCoverView() {
		t.Fatal("640x480 panels cover the view")
	}
}

func TestClickUsesPreviousFrameCursorAndPanelGate(t *testing.T) {
	// given a tracked cursor resolved on frame one
	g := game.ScreenGeometry{Width: 768, Height: 480}
	tracker := game.NewCursorTracker(g, fakeProbe{}, world.Tile{X: 77, Y: 46})
	tracker.MouseMove(338, 164)
	tracker.ResolveFrame(world.Tile{X: 77, Y: 46})

	// when a later frame moves the pointer and presses there
	tracker.MouseMove(500, 100)
	state, ok := tracker.Click(500, 100)

	// then the press keeps the previous frame's resolved cursor
	if !ok {
		t.Fatal("click swallowed")
	}
	if state.Tile != (world.Tile{X: 76, Y: 46}) {
		t.Fatalf("click tile = %v, want previous frame's {76 46}", state.Tile)
	}

	// and a right-panel press is swallowed while the inventory is open
	tracker.ToggleInventory()
	if _, ok := tracker.Click(500, 100); ok {
		t.Fatal("right panel click not swallowed")
	}
}

func TestPanelShiftOnlyWhenPanelsCoverView(t *testing.T) {
	// given the hero tile and a pointer in the left half
	hero := world.Tile{X: 50, Y: 50}
	cases := []struct {
		name string
		g    game.ScreenGeometry
		want int
	}{
		{"640 shifts +160", game.ScreenGeometry{Width: 640, Height: 480}, 160},
		{"768 does not shift", game.ScreenGeometry{Width: 768, Height: 480}, 0},
	}
	got := make([]world.Tile, len(cases))

	// when each covering surface resolves the frame
	for i, tc := range cases {
		t.Run(tc.name, func(*testing.T) {
			tracker := game.NewCursorTracker(tc.g, fakeProbe{}, hero)
			tracker.ToggleInventory()
			tracker.MouseMove(100, 100)
			tracker.ResolveFrame(hero)
			got[i] = tracker.Cursor().Tile
		})
	}

	// then only the covering surface shifted the pointer
	for i, tc := range cases {
		want := tc.g.ScreenToTile(hero, 100+tc.want, 100)
		if got[i] != want {
			t.Fatalf("cursor tile = %v, want %v", got[i], want)
		}
	}
}

func TestWalkingOffsetAdjustsPointer(t *testing.T) {
	// given a walking hero on frame 4 of 8
	g := game.ScreenGeometry{Width: 768, Height: 480}
	hero := world.Tile{X: 50, Y: 50}
	anim := animation.Info{NumberOfFrames: 8, CurrentFrame: 4, TicksPerFrame: 1}
	tracker := game.NewCursorTracker(g, fakeProbe{}, hero)
	tracker.MouseMove(300, 200)

	// when the walking frame resolves
	tracker.ResolveFrameWalking(hero, 6, anim, 0)

	// then the pointer carries the walk displacement
	want := g.ScreenToTile(hero, 340, 200)
	if got := tracker.Cursor().Tile; got != want {
		t.Fatalf("cursor tile = %v, want %v (walk offset +40 x)", got, want)
	}
}

func TestCursorHoldKeepsTheMonsterTargetUnderAttackAction(t *testing.T) {
	// given a monster selected under the pointer on the first frame
	g := game.ScreenGeometry{Width: 768, Height: 480}
	hero := world.Tile{X: 77, Y: 46}
	monsterTile := world.Tile{X: 76, Y: 46}
	probe := &holdProbe{monsterID: 7, monsterTile: monsterTile, targetable: true, lit: true}
	tracker := game.NewCursorTracker(g, probe, hero)
	tracker.MouseMove(338, 164)
	tracker.ResolveFrame(hero)
	if got := tracker.Cursor().Monster; got != 7 {
		t.Fatalf("setup monster = %d, want 7", got)
	}

	// when the button holds an attack and the pointer moves away
	tracker.Button(true)
	if _, ok := tracker.Click(338, 164); !ok {
		t.Fatal("click swallowed")
	}
	tracker.MouseMove(500, 300)
	tracker.ResolveFrame(hero)

	// then the previous monster stays selected
	if got := tracker.Cursor().Monster; got != 7 {
		t.Fatalf("held monster = %d, want 7", got)
	}
}

func TestCursorHoldDropsADeadOrUnlitMonsterTarget(t *testing.T) {
	// given a monster selected under the pointer on the first frame
	g := game.ScreenGeometry{Width: 768, Height: 480}
	hero := world.Tile{X: 77, Y: 46}
	monsterTile := world.Tile{X: 76, Y: 46}
	probe := &holdProbe{monsterID: 7, monsterTile: monsterTile, targetable: true, lit: true}
	tracker := game.NewCursorTracker(g, probe, hero)
	tracker.MouseMove(338, 164)
	tracker.ResolveFrame(hero)
	tracker.Button(true)
	if _, ok := tracker.Click(338, 164); !ok {
		t.Fatal("click swallowed")
	}

	// when the held target stops being targetable
	probe.targetable = false
	tracker.ResolveFrame(hero)

	// then the target is cleared and the cursor stands on the pointer tile
	if got := tracker.Cursor().Monster; got != cursor.None {
		t.Fatalf("held monster = %d, want none", got)
	}
	if got := tracker.Cursor().Tile; got != monsterTile {
		t.Fatalf("cursor tile = %v, want current tile %v", got, monsterTile)
	}
}

// TestMainPanelInventoryButtonTogglesOnLeftRelease pins the panel-button toggle.
func TestMainPanelInventoryButtonTogglesOnLeftRelease(t *testing.T) {
	// given a tracker over the inventory button
	g := game.ScreenGeometry{Width: 768, Height: 480}
	tracker := game.NewCursorTracker(g, fakeProbe{}, world.Tile{X: 77, Y: 46})
	// when the left button clicks it twice
	tracker.MouseMove(659, 371)
	tracker.Button(true)
	tracker.Button(false)
	if _, ok := tracker.Click(500, 100); ok {
		t.Fatal("inventory button release did not open the inventory panel")
	}
	tracker.MouseMove(659, 371)
	tracker.Button(true)
	tracker.Button(false)
	// then the second click closed it
	if _, ok := tracker.Click(500, 100); !ok {
		t.Fatal("second inventory button release did not close the inventory panel")
	}
}

// TestMainPanelButtonIgnoresRightClick pins that only the left button toggles panels.
func TestMainPanelButtonIgnoresRightClick(t *testing.T) {
	// given a tracker over the inventory button
	g := game.ScreenGeometry{Width: 768, Height: 480}
	tracker := game.NewCursorTracker(g, fakeProbe{}, world.Tile{X: 77, Y: 46})
	// when the right button clicks it
	tracker.MouseMove(659, 371)
	tracker.ButtonEvent(3, true)
	tracker.ButtonEvent(3, false)
	// then the inventory panel stays closed
	if _, ok := tracker.Click(500, 100); !ok {
		t.Fatal("right button toggled the inventory panel")
	}
}
