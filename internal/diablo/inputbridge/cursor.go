package inputbridge

import (
	"github.com/bmcszk/devilutionGo/internal/diablo/controls"
	"github.com/bmcszk/devilutionGo/internal/game"
	"github.com/bmcszk/devilutionGo/internal/game/kernel"
)

// noTarget is upstream's "nothing under the cursor" sentinel (-1).
const noTarget = -1

// MousePathCommandForCursor is LeftMouseCmd's dungeon branch over a RESOLVED cursor:
// the tape-true replacement for the hand-rolled verb row a cursor consumer would
// otherwise write. It builds the bridge's own MousePathInput from the cursor and
// hands it to MousePathCommand, so there is exactly ONE copy of the row in the tree.
//
// The state the resolved cursor cannot answer is the caller's: an item, object or
// player under the cursor, the shift key and the weapon type all belong to
// presentation state the resolution does not carry yet (the cursor package's recorded
// deviation), so they stay the "none present" values — a plain melee click on the
// world.
func MousePathCommandForCursor(cursor game.CursorState, target controls.MousePathTarget) (kernel.Command, bool) {
	if cursor.Held {
		return kernel.Command{}, false
	}

	return MousePathCommand(controls.MousePathInput{
		Cursor:  controls.CursorHand,
		Monster: cursor.Monster,
		Player:  noTarget,
		Item:    noTarget,
		Object:  noTarget,
	}, target)
}
