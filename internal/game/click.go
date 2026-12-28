package game

import (
	"github.com/bmcszk/devilutionGo/internal/engine/demo"
	"github.com/bmcszk/devilutionGo/internal/game/kernel"
	"github.com/bmcszk/devilutionGo/internal/game/world"
)

// leftButton is the recorded left mouse button (SDL_BUTTON_LEFT).
const leftButton = 1

// TileAt resolves a recorded pointer position to the dungeon tile under it. The
// camera is presentation state, so the host owns this mapping and the replay
// stays free of scroll offsets.
type TileAt func(x, y uint16) world.Tile

// ResolvedAt resolves a recorded pointer position to the WHOLE cursor state: the
// tile the diamond snap lands on, the flip flag, and the monster the seven-offset
// probe selected there (cursor.Resolve). It is the tape-true replacement for TileAt,
// which could only see the clicked tile — upstream's selection is a probe over
// seven of them, gated by light and by the monster's selection region.
//
// A host that wires this gets upstream's resolution; a host that wires only TileAt
// gets the old single-tile behaviour and its recorded deviation.
type ResolvedAt func(x, y uint16) CursorState

// VerbRow turns a resolved cursor into the command the click means. It is the DIABLO
// layer's LeftMouseCmd row (inputbridge.MousePathCommandForCursor) injected here, so
// this package owns no verb decision at all: upstream's row lives in exactly one
// place, and the tape path and the live click path cannot disagree about it (the
// layer law — game must not import diablo).
//
// nil means "no resolver path": the router then uses the single-tile mapping.
type VerbRow func(state CursorState) (kernel.Command, bool)

// CursorState is the resolved pointer state the click router reads. It mirrors
// cursor.Cursor without importing the package, so this layer stays free of the
// resolution mechanism.
type CursorState struct {
	// Tile is cursPosition: the tile the cursor stands on, which the walk row
	// names.
	Tile world.Tile
	// Monster is pcursmonst, -1 for none.
	Monster int
	// Item is pcursitem, -1 for none.
	Item int
	// HasItem reports that Item names a selected floor item.
	HasItem bool
	// Object is the object id under the cursor, -1 for none.
	Object int
	// HasObject reports that Object names a selected object.
	HasObject bool
	// Held reports that a held button kept the previous target.
	Held bool
}

// ClickRouter turns a recorded demo stream into the gameplay commands its clicks
// raise: a left press resolves the cursor, and either attacks the monster the probe
// selected or walks to the tile the cursor stands on. The gate decides whether the
// command may run.
type ClickRouter struct {
	view     world.View
	tileAt   TileAt
	resolved ResolvedAt
	verbRow  VerbRow
}

// NewClickRouter binds the mapping to the state view it targets and to the
// host's pointer-to-tile resolver.
func NewClickRouter(view world.View, tileAt TileAt) *ClickRouter {
	return &ClickRouter{view: view, tileAt: tileAt}
}

// WithResolver binds the tape-true cursor resolver AND the verb row that turns its
// answer into a command: together they REPLACE the single-tile mapping, which is what
// makes a click select the monster upstream's seven-offset probe selects and raise
// the command upstream's LeftMouseCmd raises. Passing a nil row leaves the resolver
// wired with no verb row, which raises nothing — the honest answer for a host that
// has no bridge.
func (r *ClickRouter) WithResolver(resolved ResolvedAt, row VerbRow) *ClickRouter {
	r.resolved = resolved
	r.verbRow = row

	return r
}

// Command maps one demo record to the command it raises. Records that are not a
// left button press raise no gameplay command; the raw input path already
// carries those (DemoReplay).
//
// With a resolver wired the command is the one the injected VERB ROW builds from the
// resolved cursor — the bridge's own LeftMouseCmd row, not a second copy of it. A
// held button keeps its target, so the record raises nothing at all.
func (r *ClickRouter) Command(rec demo.Record) (kernel.Command, bool) {
	click, ok := rec.(demo.MouseButtonRecord)
	if !ok || !click.Down || click.Button != leftButton {
		return kernel.Command{}, false
	}

	if r.resolved != nil {
		return r.resolvedCommand(r.resolved(click.X, click.Y))
	}

	tile := r.tileAt(click.X, click.Y)

	return kernel.Command{Kind: r.clickKind(tile), A: int32(tile.X), B: int32(tile.Y)}, true
}

// Cursor resolves one record and reports the cursor state, so a caller that wants the
// resolution WITHOUT a command (the sticky pcurstemp pass, the presentation cursor)
// reads the same answer the command path does. ok=false for a record that is not a
// left press.
func (r *ClickRouter) Cursor(rec demo.Record) (CursorState, bool) {
	click, ok := rec.(demo.MouseButtonRecord)
	if !ok || !click.Down || click.Button != leftButton || r.resolved == nil {
		return CursorState{}, false
	}

	return r.resolved(click.X, click.Y), true
}

// resolvedCommand runs the injected verb row over the resolved cursor (CheckMouseHold
// first: a held button raises no new command).
func (r *ClickRouter) resolvedCommand(cursor CursorState) (kernel.Command, bool) {
	if cursor.Held || r.verbRow == nil {
		return kernel.Command{}, false
	}

	return r.verbRow(cursor)
}

// clickKind is the verb the click means: an attack when a live target stands on
// the tile, a walk otherwise (diablo.cpp click handling).
func (r *ClickRouter) clickKind(tile world.Tile) kernel.Kind {
	if alive, ok := r.view.TargetAt(tile); ok && alive {
		return kernel.KindPlayerAttack
	}

	return kernel.KindPlayerMove
}
