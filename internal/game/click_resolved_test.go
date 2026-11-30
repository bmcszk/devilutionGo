package game_test

import (
	"testing"

	"github.com/bmcszk/devilutionGo/internal/engine/demo"
	"github.com/bmcszk/devilutionGo/internal/game"
	"github.com/bmcszk/devilutionGo/internal/game/kernel"
	"github.com/bmcszk/devilutionGo/internal/game/world"
)

// TestClickRouterResolvesTheProbedMonster pins the resolver seam: with a resolver
// wired the router turns a click into the command the RESOLVED cursor means — an id
// attack when the seven-offset probe selected a monster, a walk to cursPosition when
// it did not.
func TestClickRouterResolvesTheProbedMonster(t *testing.T) {
	// given a router whose resolver answers with a selected monster
	hit := game.NewClickRouter(nil, nil).WithResolver(func(_, _ uint16) game.CursorState {
		return game.CursorState{Tile: world.Tile{X: 41, Y: 40}, Monster: 7}
	}, stubVerbRow)

	// when a left press arrives
	command, ok := hit.Command(demo.MouseButtonRecord{Button: 1, X: 100, Y: 200, Down: true})

	// then the command is the id attack on the monster the probe selected
	if !ok || command.Kind != kernel.KindMouseAttack || command.C != 7 || command.B != 0 {
		t.Fatalf("command = (%s, %d, %d, %d), want the plain id attack on monster 7",
			command.Kind, command.A, command.B, command.C)
	}
}

// TestClickRouterWalksWhenNothingIsSelected is the other half: an empty resolution
// walks to the tile the cursor stands on (the snapped one, not the raw click).
func TestClickRouterWalksWhenNothingIsSelected(t *testing.T) {
	// given a router whose resolver selects nothing
	miss := game.NewClickRouter(nil, nil).WithResolver(func(_, _ uint16) game.CursorState {
		return game.CursorState{Tile: world.Tile{X: 41, Y: 39}, Monster: -1}
	}, stubVerbRow)

	// when
	command, ok := miss.Command(demo.MouseButtonRecord{Button: 1, X: 100, Y: 200, Down: true})

	// then
	if !ok || command.Kind != kernel.KindMouseWalk || command.A != 41 || command.B != 39 {
		t.Fatalf("command = (%s, %d, %d), want a walk to the snapped tile (41,39)",
			command.Kind, command.A, command.B)
	}
}

// TestClickRouterKeepsAHeldTarget pins CheckMouseHold's consequence at the router: a
// held button's record raises NO command, so the target in force is not retargeted
// mid-swing (cursor.cpp:783-795).
func TestClickRouterKeepsAHeldTarget(t *testing.T) {
	// given a resolver that reports the button as held
	held := game.NewClickRouter(nil, nil).WithResolver(func(_, _ uint16) game.CursorState {
		return game.CursorState{Tile: world.Tile{X: 41, Y: 40}, Monster: 7, Held: true}
	}, stubVerbRow)

	// when
	command, ok := held.Command(demo.MouseButtonRecord{Button: 1, X: 100, Y: 200, Down: true})

	// then no command is raised
	if ok {
		t.Fatalf("command = %+v, want none while the button is held", command)
	}
}

// stubVerbRow is the smallest faithful verb row: a selected monster is the plain id
// attack, anything else walks to cursPosition. It stands in for the bridge's own row
// (inputbridge.MousePathCommandForCursor), which the game package cannot import; the
// row itself is pinned in internal/diablo/inputbridge.
func stubVerbRow(cursor game.CursorState) (kernel.Command, bool) {
	if cursor.Monster >= 0 {
		return kernel.Command{Kind: kernel.KindMouseAttack, A: 0, B: 0, C: int32(cursor.Monster)}, true
	}

	return kernel.Command{Kind: kernel.KindMouseWalk, A: int32(cursor.Tile.X), B: int32(cursor.Tile.Y)}, true
}
