package game

import (
	"github.com/bmcszk/devilutionGo/internal/engine/animation"
	"github.com/bmcszk/devilutionGo/internal/engine/tilemap"
	"github.com/bmcszk/devilutionGo/internal/game/cursor"
	"github.com/bmcszk/devilutionGo/internal/game/world"
)

const (
	sidePanelWidth  = 320
	sidePanelHeight = 352
)

const (
	trackedActionNone = iota
	trackedActionWalk
	trackedActionAttack
	trackedActionOperate
)

const (
	velocityNone velocityKind = iota
	velocityFull
	velocityNegativeFull
	velocityHalf
	velocityNegativeHalf
	velocityQuarter
	velocityNegativeQuarter
)

var movingOffset = [8][2]int{{0, 32}, {-32, 16}, {-64, 0}, {-32, -16}, {0, -32}, {32, -16}, {64, 0}, {32, 16}}

var walkVelocityForFrames = [24][3]int{
	{256, 512, 1024},
	{128, 256, 512},
	{85, 170, 341},
	{64, 128, 256},
	{51, 102, 204},
	{42, 85, 170},
	{36, 73, 146},
	{32, 64, 128},
	{28, 56, 113},
	{26, 51, 102},
	{23, 46, 93},
	{21, 42, 85},
	{19, 39, 78},
	{18, 36, 73},
	{17, 34, 68},
	{16, 32, 64},
	{15, 30, 60},
	{14, 28, 57},
	{13, 26, 54},
	{12, 25, 51},
	{12, 24, 48},
	{11, 23, 46},
	{11, 22, 44},
	{10, 21, 42},
}

var walkParameterByDirection = [8][2]velocityKind{
	{velocityNone, velocityHalf},
	{velocityNegativeHalf, velocityQuarter},
	{velocityNegativeFull, velocityNone},
	{velocityNegativeHalf, velocityNegativeQuarter},
	{velocityNone, velocityNegativeHalf},
	{velocityHalf, velocityNegativeQuarter},
	{velocityFull, velocityNone},
	{velocityHalf, velocityQuarter},
}

var mainPanelButtonRects = [6]Rect{
	{X: 9, Y: 9, Width: 71, Height: 20},
	{X: 9, Y: 35, Width: 71, Height: 20},
	{X: 9, Y: 75, Width: 71, Height: 20},
	{X: 9, Y: 101, Width: 71, Height: 20},
	{X: 560, Y: 9, Width: 71, Height: 20},
	{X: 560, Y: 35, Width: 71, Height: 20},
}

type velocityKind int

type ScreenGeometry struct{ Width, Height int }

type Rect struct{ X, Y, Width, Height int }

type PanelAreas struct{ Main, Left, Right Rect }

type PanelFlags struct{ Inventory, Character, Spellbook, QuestLog, Stash, VisualStore bool }

type CursorTracker struct {
	geometry ScreenGeometry
	probe    cursor.Probe
	panels   PanelFlags
	mouseX   int
	mouseY   int
	resolved cursor.Cursor
	button   bool
	action   int
	mainBtn  [6]bool
}

func (r Rect) Contains(x, y int) bool {
	return x >= r.X && x < r.X+r.Width && y >= r.Y && y < r.Y+r.Height
}

func (g ScreenGeometry) PanelAreas() PanelAreas {
	main := Rect{
		X: (g.Width - MainPanelWidth) / 2, Y: g.Height - MainPanelHeight,
		Width: MainPanelWidth, Height: MainPanelHeight,
	}
	leftX := 0
	if g.Width-sidePanelWidth-sidePanelWidth > MainPanelWidth {
		leftX = (g.Width - sidePanelWidth - sidePanelWidth - MainPanelWidth) / 2
	}
	leftY := (g.Height - sidePanelHeight - MainPanelHeight) / 2
	left := Rect{X: leftX, Y: leftY, Width: sidePanelWidth, Height: sidePanelHeight}
	right := Rect{X: g.Width - sidePanelWidth - leftX, Y: leftY, Width: sidePanelWidth, Height: sidePanelHeight}

	return PanelAreas{Main: main, Left: left, Right: right}
}

func (g ScreenGeometry) CanPanelsCoverView() bool {
	return g.Width <= MainPanelWidth && g.Height <= sidePanelHeight+MainPanelHeight
}

func (g ScreenGeometry) ScreenToTile(view world.Tile, x, y int) world.Tile {
	columns, rows := tilemap.TilesInView(g.Width, g.viewportHeight())
	shownRows := rows - tilemap.RowsCoveredByPanel(g.Width, MainPanelWidth, MainPanelHeight)
	frame := tilemap.View{Columns: columns, LowRows: shownRows, ViewX: view.X, ViewY: view.Y}
	tileX, tileY := tilemap.ScreenToTile(frame, x, y, world.SizeX, world.SizeY)

	return world.Tile{X: tileX, Y: tileY}
}

func (g ScreenGeometry) viewportHeight() int {
	if g.Width <= MainPanelWidth {
		return g.Height - MainPanelHeight
	}

	return g.Height
}

func (p PanelFlags) leftOpen() bool {
	return p.Character || p.QuestLog || p.Stash || p.VisualStore
}

func (p PanelFlags) rightOpen() bool { return p.Inventory || p.Spellbook }

func NewCursorTracker(geometry ScreenGeometry, probe cursor.Probe, origin world.Tile) *CursorTracker {
	return &CursorTracker{
		geometry: geometry, probe: probe,
		mouseX: geometry.Width / 2, mouseY: geometry.Height / 2,
		resolved: cursor.Cursor{Tile: origin, Monster: cursor.None, Item: cursor.None, Object: cursor.None},
	}
}

func (t *CursorTracker) Button(down bool) {
	t.ButtonEvent(leftButton, down)
}

// ButtonEvent applies one pointer button transition; panel buttons follow the left button only.
//
//nolint:revive // down is the recorded button event direction.
func (t *CursorTracker) ButtonEvent(button uint8, down bool) {
	if down {
		if t.button {
			return
		}
		t.button = true
		t.action = trackedActionNone
		if button == leftButton {
			t.mainButtonDown()
		}
		return
	}
	if !t.button {
		return
	}
	t.button = false
	t.action = trackedActionNone
	if button == leftButton {
		t.mainButtonUp()
	}
}

func (t *CursorTracker) Click(x, y uint16) (CursorState, bool) {
	t.mouseX, t.mouseY = int(x), int(y)
	t.action = trackedActionNone

	if t.panelHit(t.mouseX, t.mouseY, t.geometry.PanelAreas()) {
		return CursorState{}, false
	}

	current := t.resolved
	switch {
	case current.Monster != cursor.None:
		t.action = trackedActionAttack
	case current.Object != cursor.None:
		t.action = trackedActionOperate
	case current.Item != cursor.None:
		t.action = trackedActionNone
	default:
		t.action = trackedActionWalk
	}

	return CursorState{
		Tile: current.Tile, Monster: current.Monster,
		Item: current.Item, HasItem: current.Item != cursor.None,
		Object: current.Object, HasObject: current.Object != cursor.None, Held: false,
	}, true
}

func (t *CursorTracker) ClosePanels() {
	t.panels.Inventory = false
	t.panels.Character = false
	t.panels.Spellbook = false
	t.panels.QuestLog = false
	t.panels.Stash = false
	t.panels.VisualStore = false
}

func (t *CursorTracker) Cursor() cursor.Cursor { return t.resolved }

// ButtonHeld reports sgbMouseDown != CLICK_NONE.
func (t *CursorTracker) ButtonHeld() bool { return t.button }

// ActionAttack reports LastPlayerAction == AttackMonsterTarget.
func (t *CursorTracker) ActionAttack() bool { return t.action == trackedActionAttack }

// ActionWalk reports LastPlayerAction == Walk.
func (t *CursorTracker) ActionWalk() bool { return t.action == trackedActionWalk }

func (t *CursorTracker) MouseMove(x, y uint16) { t.mouseX, t.mouseY = int(x), int(y) }

func (t *CursorTracker) ResolveFrame(hero world.Tile) {
	t.resolveFramePixel(hero, t.standingPixel())
}

func (t *CursorTracker) ResolveFrameWalking(hero world.Tile, dir uint8, anim animation.Info, progress uint8) {
	t.resolveFramePixel(hero, t.walkingPixel(dir, anim, progress))
}

func (t *CursorTracker) ToggleCharacter() { t.panels.Character = !t.panels.Character }

func (t *CursorTracker) ToggleInventory() { t.panels.Inventory = !t.panels.Inventory }

func (t *CursorTracker) mainButtonDown() {
	areas := t.geometry.PanelAreas()
	if !areas.Main.Contains(t.mouseX, t.mouseY) {
		return
	}
	x, y := t.mouseX-areas.Main.X, t.mouseY-areas.Main.Y
	for i, rect := range mainPanelButtonRects {
		if rect.Contains(x, y) {
			t.mainBtn[i] = true
		}
	}
}

func (t *CursorTracker) mainButtonUp() {
	areas := t.geometry.PanelAreas()
	x, y := t.mouseX-areas.Main.X, t.mouseY-areas.Main.Y
	for i := range t.mainBtn {
		if !t.mainBtn[i] {
			continue
		}
		t.mainBtn[i] = false
		if mainPanelButtonRects[i].Contains(x, y) {
			t.toggleMainButton(i)
		}
	}
}

func (t *CursorTracker) toggleMainButton(button int) {
	switch button {
	case 0:
		t.panels.Character = !t.panels.Character
		if t.panels.Character {
			t.panels.QuestLog = false
		}
	case 1:
		t.panels.Character = false
		t.panels.Stash = false
		t.panels.VisualStore = false
		t.panels.QuestLog = !t.panels.QuestLog
	case 4:
		t.panels.Spellbook = false
		t.panels.Inventory = !t.panels.Inventory
	case 5:
		t.panels.Inventory = false
		t.panels.Spellbook = !t.panels.Spellbook
	default:
	}
}

func (t *CursorTracker) resolveFramePixel(hero world.Tile, adjusted cursor.Pixel) {
	areas := t.geometry.PanelAreas()
	x, y := t.mouseX, t.mouseY

	view := t.view(hero)
	currentTile := snappedTile(view, adjusted)

	if t.button && t.action != trackedActionNone {
		t.resolved = invalidateTargets(t.resolved, t.probe, currentTile)
		return
	}

	previousMonster := t.resolved.Monster
	t.resolved.Monster = cursor.None
	t.resolved.Object = cursor.None
	t.resolved.Item = cursor.None

	if t.panelHit(x, y, areas) {
		return
	}

	t.resolved = cursor.ResolveWithPriority(view, adjusted, t.probe, previousMonster, world.SizeX, world.SizeY)
}

func invalidateTargets(resolved cursor.Cursor, probe cursor.Probe, currentTile world.Tile) cursor.Cursor {
	if !monsterStillTargetable(resolved, probe) {
		resolved.Monster = cursor.None
	}

	if !objectStillInteractable(resolved, probe) {
		resolved.Object = cursor.None
	}

	if resolved.Monster == cursor.None && resolved.Object == cursor.None && resolved.Item == cursor.None {
		resolved.Tile = currentTile
	}

	return resolved
}

func monsterStillTargetable(resolved cursor.Cursor, probe cursor.Probe) bool {
	if resolved.Monster == cursor.None {
		return true
	}

	validator, ok := probe.(cursor.TargetValidator)
	return !ok || validator.MonsterTargetable(resolved.Monster)
}

func objectStillInteractable(resolved cursor.Cursor, probe cursor.Probe) bool {
	if resolved.Object == cursor.None {
		return true
	}

	objects, ok := probe.(cursor.ObjectProbe)
	if !ok {
		return true
	}

	selection, found := objects.ObjectAt(resolved.Tile)
	return found && selection.ID == resolved.Object && selection.Region != cursor.RegionNone
}

func (t *CursorTracker) standingPixel() cursor.Pixel {
	pixel := t.adjustForPanels(t.mouseX, t.mouseY)
	xo, yo := tileOffset(t.geometry.Width%tilemap.TileWidth, t.geometry.viewportHeight()%tilemap.TileHeight)

	return cursor.Pixel{X: pixel.X + xo, Y: pixel.Y + yo}
}

// walkingPixel applies CheckCursMove's walking displacement compensation.
func (t *CursorTracker) walkingPixel(dir uint8, anim animation.Info, progress uint8) cursor.Pixel {
	pixel := t.adjustForPanels(t.mouseX, t.mouseY)
	xo, yo := tileOffset(t.geometry.Width%tilemap.TileWidth, t.geometry.viewportHeight()%tilemap.TileHeight)
	x, y := pixel.X+xo, pixel.Y+yo
	sink := &animation.ProgressSink{ProgressToNextGameTick: progress}
	ox, oy := walkingOffset(anim, dir, sink)
	x += ox
	y += oy
	off2x, off2y := walkingOffsetShifted8(anim, dir, sink)
	velX, velY := walkingVelocityShifted8(anim, dir)
	fx := off2x/256 - (off2x+velX)/256
	fy := off2y/256 - (off2y+velY)/256

	return cursor.Pixel{X: x - fx, Y: y - fy}
}

func (t *CursorTracker) adjustForPanels(x, y int) cursor.Pixel {
	if !t.geometry.CanPanelsCoverView() {
		return cursor.Pixel{X: x, Y: y}
	}
	if t.panels.leftOpen() {
		x -= t.geometry.Width / 4
	} else if t.panels.rightOpen() {
		x += t.geometry.Width / 4
	}

	return cursor.Pixel{X: x, Y: y}
}

// panelHit is the raw-pointer panel gate that swallows UI presses.
func (t *CursorTracker) panelHit(x, y int, areas PanelAreas) bool {
	if areas.Main.Contains(x, y) {
		return true
	}
	if t.panels.rightOpen() && areas.Right.Contains(x, y) {
		return true
	}

	return t.panels.leftOpen() && areas.Left.Contains(x, y)
}

func (t *CursorTracker) view(hero world.Tile) tilemap.View {
	columns, rows := tilemap.TilesInView(t.geometry.Width, t.geometry.viewportHeight())
	shownRows := rows - tilemap.RowsCoveredByPanel(t.geometry.Width, MainPanelWidth, MainPanelHeight)

	return tilemap.View{Columns: columns, LowRows: shownRows, ViewX: hero.X, ViewY: hero.Y}
}

func snappedTile(view tilemap.View, pixel cursor.Pixel) world.Tile {
	tileX, tileY := tilemap.ConvertToTileGrid(view, pixel.X, pixel.Y)
	snappedX, snappedY, _ := tilemap.ShiftToDiamondGridAlignment(
		pixel.X, pixel.Y, tileX, tileY, world.SizeX, world.SizeY)

	return world.Tile{X: snappedX, Y: snappedY}
}

func tileOffset(remX, remY int) (xOffset, yOffset int) {
	xOffset, yOffset = remX, remY
	if xOffset != 0 {
		xOffset = (tilemap.TileWidth - xOffset) / 2
	}
	if yOffset != 0 {
		yOffset = (tilemap.TileHeight - yOffset) / 2
	}
	return xOffset, yOffset
}

func walkingOffset(anim animation.Info, dir uint8, sink *animation.ProgressSink) (xOffset, yOffset int) {
	progress := int(anim.AnimationProgress(sink))
	if dir >= uint8(len(movingOffset)) {
		return 0, 0
	}
	return movingOffset[dir][0] * progress / animation.BaseValueFraction,
		movingOffset[dir][1] * progress / animation.BaseValueFraction
}

func walkVelocity(anim animation.Info, dir uint8) (xVelocity, yVelocity int) {
	frames := int(anim.NumberOfFrames)
	if frames < 1 || frames > len(walkVelocityForFrames) || dir >= 8 {
		return 0, 0
	}
	row := walkVelocityForFrames[frames-1]
	params := walkParameterByDirection[dir]

	return velocityValue(row, params[0]), velocityValue(row, params[1])
}

func velocityValue(row [3]int, kind velocityKind) int {
	switch kind {
	case velocityQuarter:
		return row[0]
	case velocityNegativeQuarter:
		return -row[0]
	case velocityHalf:
		return row[1]
	case velocityNegativeHalf:
		return -row[1]
	case velocityFull:
		return row[2]
	case velocityNegativeFull:
		return -row[2]
	default:
		return 0
	}
}

func walkingOffsetShifted8(anim animation.Info, dir uint8, sink *animation.ProgressSink) (xOffset, yOffset int) {
	vx, vy := walkVelocity(anim, dir)
	velocityProgress := int(anim.AnimationProgress(sink)) * int(anim.NumberOfFrames) / animation.BaseValueFraction
	return (vx * velocityProgress) << 4, (vy * velocityProgress) << 4
}

func walkingVelocityShifted8(anim animation.Info, dir uint8) (xVelocity, yVelocity int) {
	vx, vy := walkVelocity(anim, dir)
	return vx << 4, vy << 4
}
