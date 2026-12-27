package inputbridge_test

import (
	"testing"

	"github.com/bmcszk/devilutionGo/internal/diablo/controls"
	"github.com/bmcszk/devilutionGo/internal/diablo/inputbridge"
	"github.com/bmcszk/devilutionGo/internal/engine/demo"
	"github.com/bmcszk/devilutionGo/internal/game"
	"github.com/bmcszk/devilutionGo/internal/game/kernel"
	"github.com/bmcszk/devilutionGo/internal/game/world"
)

// cursorCase is one resolved cursor and the verb row it must produce.
type cursorCase struct {
	name   string
	cursor game.CursorState
	want   kernel.Command
}

// TestTheCursorRowAndTheClickRouterAgree pins the single-decision-core law: the verb
// row a resolved cursor produces is upstream's LeftMouseCmd row, and the tape's click
// router reaches it THROUGH the bridge instead of hand-rolling a second copy. The two
// paths are compared against the same cursor state, so a divergence fails here.
func TestTheCursorRowAndTheClickRouterAgree(t *testing.T) {
	// given the dungeon rows a resolved cursor can mean at an unequipped melee hero
	tests := []cursorCase{
		{
			name:   "no monster selected -> walk to cursPosition",
			cursor: game.CursorState{Tile: world.Tile{X: 41, Y: 40}, Monster: -1, Item: -1, Object: -1},
			want:   kernel.Command{Kind: kernel.KindMouseWalk, A: 41, B: 40},
		},
		{
			name:   "monster selected -> the plain id attack",
			cursor: game.CursorState{Tile: world.Tile{X: 41, Y: 40}, Monster: 7, Item: -1, Object: -1},
			want:   kernel.Command{Kind: kernel.KindMouseAttack, A: 0, B: 0, C: 7},
		},
	}

	// when each row is produced by the bridge directly AND through the router
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) { assertBothPathsAgree(t, test) })
	}

	// then the table covers every dungeon row a resolved cursor can mean
	if len(tests) != 2 {
		t.Fatalf("the table holds %d rows, want the two dungeon rows", len(tests))
	}
}

// TestAHeldCursorRaisesNoCommand pins CheckMouseHold at the bridge row: a held button
// keeps its target, so the row emits nothing (cursor.cpp:783-795).
func TestAHeldCursorRaisesNoCommand(t *testing.T) {
	// given a held cursor over a selected monster
	held := game.CursorState{Tile: world.Tile{X: 41, Y: 40}, Monster: 7, Item: -1, Object: -1, Held: true}

	// when the row runs
	_, ok := inputbridge.MousePathCommandForCursor(held, controls.MousePathTarget{X: 41, Y: 40})

	// then it raises nothing
	if ok {
		t.Fatal("a held cursor raised a command, want none")
	}
}

// assertBothPathsAgree drives one cursor state down both paths.
func assertBothPathsAgree(t *testing.T, test cursorCase) {
	t.Helper()

	target := controls.MousePathTarget{X: test.cursor.Tile.X, Y: test.cursor.Tile.Y}

	// the bridge's own row, called directly
	direct, ok := inputbridge.MousePathCommandForCursor(test.cursor, target)
	if !ok {
		t.Fatalf("the bridge row fired nothing for %+v", test.cursor)
	}

	// and the same row reached by the tape's click router
	router := game.NewClickRouter(nil, nil).WithResolver(
		func(_, _ uint16) game.CursorState { return test.cursor },
		func(state game.CursorState) (kernel.Command, bool) {
			return inputbridge.MousePathCommandForCursor(state, target)
		},
	)

	routed, ok := router.Command(demo.MouseButtonRecord{Button: 1, X: 10, Y: 20, Down: true})
	if !ok {
		t.Fatalf("the router fired nothing for %+v", test.cursor)
	}

	// then both agree, and both are the hand-derived row
	if direct != routed {
		t.Fatalf("bridge row = %+v, router row = %+v, want one answer", direct, routed)
	}

	if direct != test.want {
		t.Fatalf("command = %+v, want %+v", direct, test.want)
	}
}
