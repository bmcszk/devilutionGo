package game_test

import (
	"bytes"
	"testing"

	"github.com/bmcszk/devilutionGo/internal/game"
	"github.com/bmcszk/devilutionGo/internal/game/kernel"
	gametestsupport "github.com/bmcszk/devilutionGo/internal/game/testsupport"
	"github.com/bmcszk/devilutionGo/internal/game/world"
)

// unflushedTrailingPress is how many presses the tape leaves buffered: its final
// record is a button-down with no tick or render record after it, and a pass is what
// flushes the buffer (demo.go:pass). The record itself is still counted — only the
// command it resolves to is never dispatched.
const unflushedTrailingPress = 1

// TestTheDemoPathResolvesItsClicks pins that the resolver is ON the replay path: a
// demo replayed WITH a click router submits the gameplay command every recorded left
// press resolves to, beside the raw button record — so the tape drives the game, not
// just the input bus.
//
// Without the router the same tape carries its raw button records alone, which is the
// regression the review found (the resolver was wired into tests and nothing else).
func TestTheDemoPathResolvesItsClicks(t *testing.T) {
	// given the committed tape and a router that turns every press into a walk
	raw := readDemoTape(t)

	routed := game.NewDemoReplay(kernel.New(nil, nil)).WithClickRouter(
		game.NewClickRouter(nil, nil).WithResolver(
			func(x, y uint16) game.CursorState {
				return game.CursorState{Tile: world.Tile{X: int(x) / 32, Y: int(y) / 32}, Monster: -1}
			},
			walkRow,
		),
	)
	bare := game.NewDemoReplay(kernel.New(nil, nil))

	// when both replays run the same tape
	routedCommands := replayCommandCount(t, routed, raw)
	bareCommands := replayCommandCount(t, bare, raw)

	// then the routed replay submitted one walk per resolved press and the bare one
	// submitted nothing extra
	want := bareCommands + buttonDowns(t) - unflushedTrailingPress
	if routedCommands != want {
		t.Fatalf("routed replay submitted %d commands, want %d (the bare %d plus one per press)",
			routedCommands, want, bareCommands)
	}
}

// walkRow is the verb row the test injects: every resolved cursor walks to its tile.
func walkRow(cursor game.CursorState) (kernel.Command, bool) {
	return kernel.Command{Kind: kernel.KindMouseWalk, A: int32(cursor.Tile.X), B: int32(cursor.Tile.Y)}, true
}

// replayCommandCount runs one replay over the tape and reports the command count.
func replayCommandCount(t *testing.T, replay *game.DemoReplay, raw []byte) int {
	t.Helper()

	if _, err := replay.ReplayUpstream(bytes.NewReader(raw)); err != nil {
		t.Fatalf("ReplayUpstream: %v", err)
	}

	return replay.Stats().Commands
}

// buttonDowns reads the tape's committed left-button-press count.
func buttonDowns(t *testing.T) int {
	t.Helper()

	table := gametestsupport.MetricTable(t, demoTapeStatsPath)

	return gametestsupport.MetricInt(t, table, "records_mouse_button_down")
}
