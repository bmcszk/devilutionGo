package cursor

import (
	"github.com/bmcszk/devilutionGo/internal/engine/tilemap"
	"github.com/bmcszk/devilutionGo/internal/game/world"
)

// Selection region bits, in upstream's cursor_defs.hpp order (cursor_defs.hpp:14-19).
// They are the generic mechanism's own words: a content pack fills a monster's type
// row with the set its sprites cover, and the probe tests the bit of the tile it is
// asking about.
const (
	// RegionNone selects nothing.
	RegionNone uint8 = 0
	// RegionBottom is SelectionRegion::Bottom (1 << 0): the tile's own cell.
	RegionBottom uint8 = 1 << 0
	// RegionMiddle is SelectionRegion::Middle (1 << 1): the two flanking cells.
	RegionMiddle uint8 = 1 << 1
	// RegionTop is SelectionRegion::Top (1 << 2): the sprite's upper body, one and
	// two cells up-screen.
	RegionTop uint8 = 1 << 2
)

// None is the monster id a cursor with no selection carries (pcursmonst = -1).
const None = -1

const (
	// SnapUnflipped is flipflag == false: the probe visits {2,1}Top and {1,0}Middle.
	SnapUnflipped Snap = iota
	// SnapFlipped is flipflag == true: the probe visits {1,2}Top and {0,1}Middle.
	SnapFlipped
)

// probeOrder is TrySelectMonster's seven offsets, in upstream's exact call order
// (cursor.cpp:95-105). The two `flipflag` pairs are written as both alternatives so
// the order is readable: a false flip probes {2,1} then {1,0}; a true flip probes
// {1,2} then {0,1}. The unpaired three ({2,2} Top, {0,0} Bottom, {1,1} Middle) are
// probed either way.
//
//	probeTop(flip), probeTop({2,2}), probeMiddle(flip), probeBottom, probeMiddle({1,1})
var (
	// firstTop is the Top region's first candidate: {2,1} unflipped, {1,2} flipped.
	firstTopUnflipped = displacement{x: 2, y: 1}
	firstTopFlipped   = displacement{x: 1, y: 2}
	// secondTop is the Top region's shared candidate.
	secondTop = displacement{x: 2, y: 2}
	// firstMiddle is the Middle region's first candidate: {1,0} unflipped, {0,1}
	// flipped.
	firstMiddleUnflipped = displacement{x: 1, y: 0}
	firstMiddleFlipped   = displacement{x: 0, y: 1}
	// bottom is the clicked tile itself (Bottom region).
	bottom = displacement{x: 0, y: 0}
	// secondMiddle is the Middle region's shared candidate.
	secondMiddle = displacement{x: 1, y: 1}
)

// unflippedOrder and flippedOrder are TrySelectMonster's two call sequences
// (cursor.cpp:95-105). Both probe {2,2}Top, {0,0}Bottom and {1,1}Middle; only the
// first Top and the first Middle candidate differ.
var (
	// unflippedOrder probes {2,1}Top and {1,0}Middle.
	unflippedOrder = []probeCandidate{
		{offset: firstTopUnflipped, region: RegionTop},
		{offset: secondTop, region: RegionTop},
		{offset: firstMiddleUnflipped, region: RegionMiddle},
		{offset: bottom, region: RegionBottom},
		{offset: secondMiddle, region: RegionMiddle},
	}
	// flippedOrder probes {1,2}Top and {0,1}Middle instead.
	flippedOrder = []probeCandidate{
		{offset: firstTopFlipped, region: RegionTop},
		{offset: secondTop, region: RegionTop},
		{offset: firstMiddleFlipped, region: RegionMiddle},
		{offset: bottom, region: RegionBottom},
		{offset: secondMiddle, region: RegionMiddle},
	}
)

// Probe is the tile surface the seven-offset probe reads. It is a consumer-defined
// seam over the monster registry and the grid's light flags (ADR-008), so this
// package owns no arrays.
type Probe interface {
	// MonsterAt resolves the monster standing on a tile: its id, its type row's
	// selection region, and whether it can be selected at all (alive, visible, not a
	// player minion — IsValidMonsterForSelection, cursor.cpp:59-67).
	MonsterAt(tile world.Tile) (Selection, bool)
	// TileLit is IsTileLit: an unlit tile's monster is NOT selectable
	// (cursor.cpp:74).
	TileLit(tile world.Tile) bool
}

// TargetValidator reports whether a previously selected monster target is still valid.
type TargetValidator interface {
	MonsterTargetable(id int) bool
}

// Selection is what the probe needs to know about one tile's occupant.
type Selection struct {
	// ID is the monster's registry id.
	ID int
	// Region is the type row's selectionRegion bit set.
	Region uint8
	// Selectable is IsValidMonsterForSelection: not dead, not hidden, not a player
	// minion (cursor.cpp:59-67).
	Selectable bool
}

// ItemSelection is one floor item's selection words.
type ItemSelection struct {
	ID     int
	Region uint8
}

// ItemProbe is the optional item half of the cursor probe (TrySelectItem).
type ItemProbe interface {
	ItemAt(tile world.Tile) (ItemSelection, bool)
}

// ObjectSelection is one object's selection words.
type ObjectSelection struct {
	ID     int
	Region uint8
}

// ObjectProbe is the optional object half of the cursor probe (TrySelectObject).
type ObjectProbe interface {
	ObjectAt(tile world.Tile) (ObjectSelection, bool)
}

// Cursor is the resolved pointer state: the tile the cursor stands on and the
// monster the probe selected there, -1 for none.
type Cursor struct {
	// Tile is cursPosition.
	Tile world.Tile
	// Monster is pcursmonst, -1 when no monster was selected.
	Monster int
	// Flip is the flipflag the diamond snap produced, which the caller carries to
	// the next probe (pcurstemp's sticky pass re-runs the probe with it).
	Flip bool
	// Item is pcursitem, -1 when no item was selected.
	Item int
	// Object is the id of the object under the cursor, -1 when none.
	Object int
	// Held reports that a held button kept the previous target instead of
	// re-resolving (CheckMouseHold, cursor.cpp:783-795).
	Held bool
}

// displacement is one tile offset in the probe order.
type displacement struct{ x, y int }

// HeldInput is the state CheckMouseHold branches on: whether a button is down and
// whether the action in force is one that keeps its target.
type HeldInput struct {
	// ButtonDown is `sgbMouseDown != CLICK_NONE || ControllerActionHeld !=
	// GameActionType_NONE` (cursor.cpp:785).
	ButtonDown bool
	// AttackAction is `IsNoneOf(LastPlayerAction, None, Attack, Spell)` — the
	// actions that KEEP the target are exactly the non-walk, non-spell ones.
	AttackAction bool
}

// Pixel is one pointer position in screen pixels, already carrying the panel,
// scroll, zoom and player-walk adjustments (cursor.cpp:907-917).
type Pixel struct{ X, Y int }

// probeCandidate is one step of the probe order.
type probeCandidate struct {
	offset displacement
	region uint8
}

// Snap is the diamond snap's answer: which of each paired probe offset the pixel's
// wedge falls in. It is the type-safe form of upstream's flipflag.
type Snap uint8

// priorityProbe restricts the probe to one previously selected monster id.
type priorityProbe struct {
	Probe
	id int
}

func (p priorityProbe) MonsterAt(tile world.Tile) (Selection, bool) {
	selection, ok := p.Probe.MonsterAt(tile)
	if !ok || selection.ID != p.id {
		return Selection{}, false
	}
	return selection, true
}

// Resolve is CheckCursMove's resolution half for one frame: the pixel becomes a tile
// through the camera, the tile is snapped to the diamond cell the pixel really falls
// in (ShiftToDiamondGridAlignment), and the seven-offset probe selects a monster from
// there.
//
// maxDunX/maxDunY are the clamp bounds the snap uses (the dungeon's own size).
func Resolve(view tilemap.View, pixel Pixel, probe Probe, maxDunX, maxDunY int) Cursor {
	tileX, tileY := tilemap.ConvertToTileGrid(view, pixel.X, pixel.Y)
	snappedX, snappedY, flip := tilemap.ShiftToDiamondGridAlignment(
		pixel.X, pixel.Y, tileX, tileY, maxDunX, maxDunY)

	clicked := world.Tile{X: snappedX, Y: snappedY}
	snap := SnapUnflipped
	if flip {
		snap = SnapFlipped
	}

	resolved := selectWith(probe, clicked, snap)
	resolved.Flip = flip

	return resolved
}

// ResolveWithPriority is Resolve with the previously selected monster's priority pass.
func ResolveWithPriority(
	view tilemap.View, pixel Pixel, probe Probe, priorityID, maxDunX, maxDunY int,
) Cursor {
	tileX, tileY := tilemap.ConvertToTileGrid(view, pixel.X, pixel.Y)
	snappedX, snappedY, flip := tilemap.ShiftToDiamondGridAlignment(
		pixel.X, pixel.Y, tileX, tileY, maxDunX, maxDunY)
	clicked := world.Tile{X: snappedX, Y: snappedY}
	snap := SnapUnflipped
	if flip {
		snap = SnapFlipped
	}
	if priorityID != None {
		id, position := selectMonster(priorityProbe{Probe: probe, id: priorityID}, clicked, snap)
		if id != None {
			return Cursor{Tile: position, Monster: id, Item: None, Object: None, Flip: flip}
		}
	}
	resolved := selectWith(probe, clicked, snap)
	resolved.Flip = flip

	return resolved
}

// Select is the probe half of Resolve for the UNFLIPPED snap, split out so a caller
// that already has the snapped tile (a test) probes without a camera.
func Select(probe Probe, tile world.Tile) Cursor { return selectWith(probe, tile, SnapUnflipped) }

// SelectFlipped is Select for the FLIPPED snap: the order the diamond snap's other
// wedge selects.
func SelectFlipped(probe Probe, tile world.Tile) Cursor { return selectWith(probe, tile, SnapFlipped) }

// Hold is CheckMouseHold (cursor.cpp:783-795): while a button is held under a
// target-keeping action the previous selection stands — the caller must NOT
// re-probe, because re-probing under a held button would retarget the click mid-swing.
// When the previous cursor has no target at all, cursPosition follows the current
// tile (the DisplayTriggerInfo branch, :789-792).
func Hold(previous Cursor, input HeldInput, currentTile world.Tile) Cursor {
	if !input.ButtonDown || !input.AttackAction {
		return Cursor{Tile: currentTile, Monster: None, Flip: previous.Flip}
	}

	held := previous
	held.Held = true

	if held.Monster == None {
		held.Tile = currentTile
	}

	return held
}

// selectWith is the probe plus the cursor construction.
func selectWith(probe Probe, tile world.Tile, snap Snap) Cursor {
	target, position := selectMonster(probe, tile, snap)
	if target != None {
		return Cursor{Tile: position, Monster: target, Item: None, Object: None, Flip: snap == SnapFlipped}
	}
	if id, pos, ok := selectObject(probe, tile, snap); ok {
		return Cursor{Tile: pos, Monster: target, Item: None, Object: id, Flip: snap == SnapFlipped}
	}
	id, pos, ok := selectItemCandidate(probe, tile, snap)
	if ok {
		return Cursor{Tile: pos, Monster: target, Item: id, Object: None, Flip: snap == SnapFlipped}
	}
	return Cursor{Tile: position, Monster: target, Item: None, Object: None, Flip: snap == SnapFlipped}
}

func selectObject(probe Probe, tile world.Tile, snap Snap) (int, world.Tile, bool) {
	objects, ok := probe.(ObjectProbe)
	if !ok {
		return None, tile, false
	}
	if id, pos, found := objectAtOffset(objects, tile, displacement{x: 1, y: 1}, RegionMiddle); found {
		return id, pos, true
	}
	if id, pos, found := objectAtOffset(objects, tile, bottom, RegionBottom); found {
		return id, pos, true
	}
	off := displacement{x: 1, y: 0}
	if snap == SnapFlipped {
		off = displacement{x: 0, y: 1}
	}
	return objectAtOffset(objects, tile, off, RegionMiddle)
}

func objectAtOffset(probe ObjectProbe, tile world.Tile, off displacement, region uint8) (int, world.Tile, bool) {
	pos := world.Tile{X: tile.X + off.x, Y: tile.Y + off.y}
	if !world.InDungeonBounds(pos.X, pos.Y) {
		return None, tile, false
	}
	sel, ok := probe.ObjectAt(pos)
	if !ok || sel.Region&region == 0 {
		return None, tile, false
	}
	return sel.ID, pos, true
}

func selectItemCandidate(probe Probe, tile world.Tile, snap Snap) (int, world.Tile, bool) {
	items, ok := probe.(ItemProbe)
	if !ok {
		return None, tile, false
	}
	id, pos := selectItem(items, tile, snap)
	return id, pos, id != None
}

// selectItem is TrySelectItem (cursor.cpp:222-252): the four item offsets in order.
func selectItem(probe ItemProbe, tile world.Tile, snap Snap) (int, world.Tile) {
	selected, position := None, tile

	try := func(offset displacement, region uint8) {
		pos := world.Tile{X: tile.X + offset.x, Y: tile.Y + offset.y}
		if !world.InDungeonBounds(pos.X, pos.Y) {
			return
		}
		sel, ok := probe.ItemAt(pos)
		if !ok || sel.Region&region == 0 {
			return
		}
		selected, position = sel.ID, pos
	}

	if snap != SnapFlipped {
		try(displacement{x: 1, y: 0}, RegionMiddle)
	} else {
		try(displacement{x: 0, y: 1}, RegionMiddle)
	}
	try(bottom, RegionBottom)
	try(displacement{x: 1, y: 1}, RegionMiddle)

	return selected, position
}

// selectMonster is TrySelectMonster (cursor.cpp:81-107): probe the seven offsets in
// order; the LAST gate that passes wins, which is why a later, lower region can
// overwrite an earlier, higher one.
//
// Upstream's `checkPosition` writes cursPosition/pcursmonst whenever the gate passes
// and keeps going, so the outcome is the last passing probe rather than the first.
func selectMonster(probe Probe, tile world.Tile, snap Snap) (int, world.Tile) {
	selected, position := None, tile

	for _, candidate := range probeOrder(snap) {
		if id, ok := probeAt(probe, tile, candidate.offset, candidate.region); ok {
			selected, position = id, world.Tile{
				X: tile.X + candidate.offset.x,
				Y: tile.Y + candidate.offset.y,
			}
		}
	}

	return selected, position
}

// probeOrder is the seven-entry probe sequence the snap's flag selects
// (cursor.cpp:95-105). The two orders differ in exactly the two paired offsets, which
// is what makes the same scene select two different monsters.
func probeOrder(snap Snap) []probeCandidate {
	if snap == SnapFlipped {
		return flippedOrder
	}

	// SnapUnflipped, and any other value a caller invents: the unflipped order is
	// the safe default because it is the one the zero value names.
	return unflippedOrder
}

// probeAt is one checkPosition call (cursor.cpp:84-91): the offset's tile must be in
// the dungeon and hold a monster; the monster is selected only when the tile is LIT,
// the monster's type covers the region asked for, and the monster is selectable.
func probeAt(probe Probe, tile world.Tile, offset displacement, region uint8) (int, bool) {
	pos := world.Tile{X: tile.X + offset.x, Y: tile.Y + offset.y}
	if !world.InDungeonBounds(pos.X, pos.Y) {
		return None, false
	}

	selection, ok := probe.MonsterAt(pos)
	if !ok || !selection.Selectable {
		return None, false
	}

	if !probe.TileLit(pos) {
		return None, false
	}

	if selection.Region&region == 0 {
		return None, false
	}

	return selection.ID, true
}
