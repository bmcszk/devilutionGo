package game_test

import (
	"bytes"
	"testing"

	"github.com/bmcszk/devilutionGo/internal/engine/demo"
	"github.com/bmcszk/devilutionGo/internal/game"
	"github.com/bmcszk/devilutionGo/internal/game/kernel"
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
	want := bareCommands + buttonDowns(t, raw) - unflushedTrailingPress
	if routedCommands != want {
		t.Fatalf("routed replay submitted %d commands, want %d (the bare %d plus one per press)",
			routedCommands, want, bareCommands)
	}
}

// TestTheDemoPathRoutesOnlyLeftPresses pins that only left presses resolve.
func TestTheDemoPathRoutesOnlyLeftPresses(t *testing.T) {
	// given a minimal engine-framed tape with one right and one left press
	var encoded bytes.Buffer
	if err := demo.WriteHeader(&encoded, 0); err != nil {
		t.Fatalf("WriteHeader: %v", err)
	}
	writer := demo.NewWriter(&encoded)
	for _, rec := range []demo.Record{
		demo.MouseButtonRecord{Button: 3, X: 40, Y: 20, Down: true},
		demo.MouseButtonRecord{Button: 1, X: 40, Y: 20, Down: true},
		demo.TickRecord{Progress: 10},
	} {
		if err := writer.WriteRecord(rec); err != nil {
			t.Fatalf("WriteRecord: %v", err)
		}
	}
	if err := writer.Flush(); err != nil {
		t.Fatalf("Flush: %v", err)
	}
	stream := bytes.NewReader(encoded.Bytes())
	resolved := 0
	replay := game.NewDemoReplay(kernel.New(nil, nil)).WithClickRouter(
		game.NewClickRouter(nil, nil).WithResolver(
			func(_, _ uint16) game.CursorState {
				resolved++
				return game.CursorState{Tile: world.Tile{}, Monster: -1}
			},
			walkRow,
		),
	)

	// when the stream replays
	if _, err := replay.Replay(stream); err != nil {
		t.Fatalf("Replay: %v", err)
	}

	// then only the left press reached the resolver
	if resolved != 1 {
		t.Fatalf("resolver calls = %d, want 1 (the right press is not a left click)", resolved)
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

// buttonDowns counts the tape's left-button presses through the demo reader.
func buttonDowns(t *testing.T, raw []byte) int {
	t.Helper()

	records := tapeRecordReader(t, raw)
	left := 0
	for rec := nextTapeRecord(t, records); rec != nil; rec = nextTapeRecord(t, records) {
		if isLeftButtonDown(rec) {
			left++
		}
	}
	return left
}

// tapeRecordReader reads the upstream framing past the committed tape's header.
func tapeRecordReader(t *testing.T, raw []byte) *demo.Reader {
	t.Helper()

	reader := bytes.NewReader(raw)
	if _, err := demo.ReadHeader(reader); err != nil {
		t.Fatalf("read header: %v", err)
	}
	if _, err := demo.ReadSettings(reader); err != nil {
		t.Fatalf("read settings: %v", err)
	}
	return demo.NewReader(reader)
}

// nextTapeRecord returns the next record, failing on a decode error.
func nextTapeRecord(t *testing.T, records *demo.Reader) demo.Record {
	t.Helper()

	rec, err := records.NextRecord()
	if err != nil {
		t.Fatalf("next record: %v", err)
	}
	return rec
}

// isLeftButtonDown reports a recorded left-button press.
func isLeftButtonDown(rec demo.Record) bool {
	button, ok := rec.(demo.MouseButtonRecord)
	return ok && button.Down && button.Button == leftClickButton
}
