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

// CursorState is the resolved pointer state the click router reads. It mirrors
// cursor.Cursor without importing the package, so this layer stays free of the
// resolution mechanism.
type CursorState struct {
	// Tile is cursPosition: the tile the cursor stands on, which the walk row
	// names.
	Tile world.Tile
	// Monster is pcursmonst, -1 for none.
	Monster int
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
}

// NewClickRouter binds the mapping to the state view it targets and to the
// host's pointer-to-tile resolver.
func NewClickRouter(view world.View, tileAt TileAt) *ClickRouter {
	return &ClickRouter{view: view, tileAt: tileAt}
}

// WithResolver binds the tape-true cursor resolver: when one is wired the router
// uses it INSTEAD of the single-tile mapping, which is what makes a click select the
// monster upstream's seven-offset probe would select.
func (r *ClickRouter) WithResolver(resolved ResolvedAt) *ClickRouter {
	r.resolved = resolved

	return r
}

// Command maps one demo record to the command it raises. Records that are not a
// left button press raise no gameplay command; the raw input path already
// carries those (DemoReplay).
//
// With a resolver wired the command is the resolved cursor's: a selected monster is
// an id attack (KindMouseAttack, C the id — the verb the bridge's own recorder
// emits), anything else walks to cursPosition. A held button keeps its target, so
// the record raises nothing at all.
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

// resolvedCommand turns a resolved cursor into the command its verb row means.
func (*ClickRouter) resolvedCommand(cursor CursorState) (kernel.Command, bool) {
	if cursor.Held {
		return kernel.Command{}, false
	}

	if cursor.Monster >= 0 {
		return kernel.Command{
			Kind: kernel.KindMouseAttack, A: 0, B: 0, C: int32(cursor.Monster),
		}, true
	}

	return kernel.Command{
		Kind: kernel.KindMouseWalk, A: int32(cursor.Tile.X), B: int32(cursor.Tile.Y),
	}, true
}

// clickKind is the verb the click means: an attack when a live target stands on
// the tile, a walk otherwise (diablo.cpp click handling).
func (r *ClickRouter) clickKind(tile world.Tile) kernel.Kind {
	if alive, ok := r.view.TargetAt(tile); ok && alive {
		return kernel.KindPlayerAttack
	}

	return kernel.KindPlayerMove
}
