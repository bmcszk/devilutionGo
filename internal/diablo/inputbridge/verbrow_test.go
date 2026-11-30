package inputbridge_test

import (
	"testing"

	"github.com/bmcszk/devilutionGo/internal/diablo/controls"
	"github.com/bmcszk/devilutionGo/internal/diablo/inputbridge"
	"github.com/bmcszk/devilutionGo/internal/game/kernel"
)

// bridgeRow is one LeftMouseCmd expectation.
type bridgeRow struct {
	name      string
	input     controls.MousePathInput
	wantKind  kernel.Kind
	wantA     int32
	wantB     int32
	wantC     int32
	wantFired bool
}

// TestLeftMouseCmdDungeonRows pins RED D4: the verb row a resolved cursor produces
// goes through the EXISTING LeftMouseCmd bridge (no second decision core), so the
// command words are the bridge's own (inputbridge/mousepath.go; diablo.cpp:266-316).
//
// The table is LeftMouseCmd's dungeon branch at an unequipped melee hero: a selected
// monster with no shift is the plain id attack, shift is the tile attack, an item under
// the hand beats the monster, and an empty click walks to cursPosition.
func TestLeftMouseCmdDungeonRows(t *testing.T) {
	tests := []bridgeRow{
		{
			name: "monster, no shift -> the id attack",
			input: controls.MousePathInput{
				Cursor: controls.CursorHand, Monster: 7, Player: -1, Item: -1, Object: -1,
			},
			wantKind: kernel.KindMouseAttack, wantA: 0, wantB: 0, wantC: 7, wantFired: true,
		},
		{
			name: "monster, shift -> the tile attack",
			input: controls.MousePathInput{
				Cursor: controls.CursorHand, Monster: 7, Player: -1, Item: -1, Object: -1, Shift: true,
			},
			// the tile row names no id — upstream sends CMD_SATTACKXY with the
			// TILE, so C stays the zero the recorder leaves (mousepath.go's attack)
			wantKind: kernel.KindMouseAttack, wantA: 0, wantB: 1, wantC: 0, wantFired: true,
		},
		{
			name: "no monster, shift -> the tile attack on the cursor tile",
			input: controls.MousePathInput{
				Cursor: controls.CursorHand, Monster: -1, Player: -1, Item: -1, Object: -1, Shift: true,
			},
			wantKind: kernel.KindMouseAttack, wantA: 0, wantB: 1, wantC: 0, wantFired: true,
		},
		{
			name: "item under the hand beats the monster",
			input: controls.MousePathInput{
				Cursor: controls.CursorHand, Monster: 7, Player: -1, Item: 3, Object: -1,
			},
			wantKind: kernel.KindMousePickup, wantA: 3, wantB: 0, wantFired: true,
		},
		{
			name: "nothing selected -> walk to cursPosition",
			input: controls.MousePathInput{
				Cursor: controls.CursorHand, Monster: -1, Player: -1, Item: -1, Object: -1,
			},
			wantKind: kernel.KindMouseWalk, wantA: 41, wantB: 40, wantFired: true,
		},
	}

	// when each row re-decides through the bridge
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) { assertBridgeRow(t, test) })
	}

	// then the table covers every dungeon verb the branch can raise
	if len(tests) != 5 {
		t.Fatalf("the table holds %d rows, want the five dungeon verb rows", len(tests))
	}
}

// assertBridgeRow drives one row through the bridge.
func assertBridgeRow(t *testing.T, test bridgeRow) {
	t.Helper()

	// when the bridge re-decides the row
	command, ok := inputbridge.MousePathCommand(test.input, controls.MousePathTarget{X: 41, Y: 40})

	// then the command is the row's own
	if ok != test.wantFired {
		t.Fatalf("fired = %v, want %v", ok, test.wantFired)
	}

	if !ok {
		return
	}

	if command.Kind != test.wantKind || command.A != test.wantA || command.B != test.wantB ||
		command.C != test.wantC {
		t.Fatalf("command = (%s, %d, %d, %d), want (%s, %d, %d, %d)",
			command.Kind, command.A, command.B, command.C,
			test.wantKind, test.wantA, test.wantB, test.wantC)
	}
}
