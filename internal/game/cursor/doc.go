// Package cursor ports the tile-true cursor resolution: a recorded pointer position
// becomes a dungeon tile, and that tile becomes a SELECTED MONSTER by upstream's
// seven-offset probe (TrySelectMonster, cursor.cpp:69-92).
//
// The law this package exists for is the one the mhw0 draft got wrong: upstream does
// NOT select the monster on the clicked tile. It probes SEVEN neighbouring tiles in a
// fixed order, gated by the tile's LIGHT (IsTileLit) and by the monster's own
// selectionRegion, and the first gate that passes wins. The `flipflag` the diamond
// snap produces decides which of two pairs is probed at all, so the same scene with
// the two flags can select two different monsters.
//
// TrySelectPixelBased returns false whenever a demo is playing or recording
// (cursor.cpp:256-262: "Never use sprites for selection when handling demos"), so the
// tape's resolution is PURELY tile-based and needs no sprite data — which is why this
// seam needs only a tile view.
//
// The camera is presentation state and stays out of this package: the caller supplies
// a tilemap.View and the two pixel adjustments (cursor.cpp:699-723), so the sim owns
// no scroll offset.
//
// Where it is wired: the demo path. game.ClickRouter.WithResolver takes this package's
// resolver plus the DIABLO layer's verb row (inputbridge.MousePathCommandForCursor),
// and game.DemoReplay.WithClickRouter resolves every recorded left press through them —
// so the tape's clicks drive the kernel (`TestTheDemoPathResolvesItsClicks`), and the
// windowed boot does NOT construct either yet: the live cursor is the presenter's
// slice, because the camera and the panel state it needs belong to the screen.
//
// Recorded deviations, each with its home:
//
//   - The item, object, player and towner selections (TrySelectItem,
//     TrySelectObject, TrySelectPlayer, TrySelectTowner, cursor.cpp:109-268) are not
//     ported: the tape's dungeon clicks need the monster probe, and the other four
//     need the item/object/player state the load-the-save bean owns. A scene with an
//     item under the cursor therefore resolves as a walk here. Home: the item and
//     object selection slice, filed under the gameplay epic.
//   - TrySelectPixelBased is not ported at all, because upstream turns it off under
//     demo playback AND under headless mode (cursor.cpp:256-262). A windowed,
//     non-demo caller would need it for pixel-perfect selection; that is the
//     presenter's slice.
//   - The sticky `pcurstemp` re-selection (cursor.cpp:872-883) is a SECOND probe pass
//     the caller runs with the previous target's id as an extra validity clause. The
//     Cursor carries the previous target, so the caller can express it; the pass
//     itself is not folded into Resolve because upstream runs it BEFORE the plain
//     pass and only when a target is already known.
//   - The camera the demo path scripts is STILL: the hero does not move, so ViewX/ViewY
//     are fixed for the tape. The real view interpolates with the hero's walk, which
//     needs the loaded save (the C1 blocker). Home: the presenter's slice.
package cursor
