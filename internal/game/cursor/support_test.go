// The tape-true cursor replay (goal5 slice D): the committed demo 0 stream through
// the REAL resolver with a scripted camera and a scripted monster set, so every one
// of the tape's button-downs resolves to a Cursor and the trace is stable twice.
package cursor_test

import (
	"bufio"
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/bmcszk/devilutionGo/internal/engine/demo"
	"github.com/bmcszk/devilutionGo/internal/engine/tilemap"
	"github.com/bmcszk/devilutionGo/internal/game/cursor"
	gametestsupport "github.com/bmcszk/devilutionGo/internal/game/testsupport"
	"github.com/bmcszk/devilutionGo/internal/game/world"
)

// screenWidth/screenHeight are the demo's 640x480 surface, and the main panel is the
// 640x128 rectangle CalculatePanelAreas builds (control/control_panel.cpp:243-250).
const (
	screenWidth  = 640
	screenHeight = 480
	panelWidth   = 640
	panelHeight  = 128
	// tapeSleepCamera is the camera the replay scripts: the hero stands still, so the
	// view centres on one tile for the whole tape (the real one interpolates with the
	// hero's walk, which needs the loaded save — see the recorded deviation).
	tapeHeroX = 49
	tapeHeroY = 63
)

var (
	// tapeHexPath is the committed demo 0 tape.
	tapeHexPath = filepath.Join("..", "..", "testdata", "demo", "demo_0.dmo.hex")
	// tapeStatsPath is its committed accounting, whose button-down count the replay
	// must reproduce.
	tapeStatsPath = filepath.Join("..", "..", "testdata", "demo", "demo_0.replay_stats.tsv")
	// cursorStatsPath is the committed histogram the replay writes.
	cursorStatsPath = filepath.Join("..", "..", "testdata", "demo", "demo_0.cursor_stats.tsv")
)

// cursorOutcome is one replay's result.
type cursorOutcome struct {
	// Resolved is how many button-downs the resolver saw.
	Resolved int
	// Selected is how many of them selected a monster.
	Selected int
	// Signature folds every resolved Cursor's (tile, monster, flip) so two runs are
	// comparable without holding the whole slice.
	Signature uint64
}

// cursorConsumer resolves every recorded button-down and folds the outcomes.
type cursorConsumer struct {
	probe   cursor.Probe
	camera  tilemap.View
	outcome cursorOutcome
	x, y    int
}

// TestRealTapeCursorTraceIsDeterministic pins RED D6: the real demo_0 tape replays
// through the resolver, every one of the tape's button-down records resolves to a
// Cursor, the (monster selected) histogram is committed, and the outcome is identical
// on two independent runs.
//
// The committed histogram is a SELF-CONSISTENCY pin of the RESOLVER, not a parity
// claim: the monsters' real positions come from level generation plus the AI, neither
// of which this script supplies.
func TestRealTapeCursorTraceIsDeterministic(t *testing.T) {
	// given the committed tape and its accounting
	raw := readTape(t)
	table := gametestsupport.MetricTable(t, tapeStatsPath)
	wantDowns := gametestsupport.MetricInt(t, table, "records_mouse_button_down")

	// when the tape replays twice through the resolver with a scripted camera
	first := replayCursor(t, raw)
	second := replayCursor(t, raw)

	// then every button-down resolved, and both runs agree
	if first.Resolved != wantDowns {
		t.Fatalf("resolved %d button-downs, want the tape's committed %d", first.Resolved, wantDowns)
	}

	if first.Signature != second.Signature {
		t.Fatalf("cursor signature = %x on the first run, %x on the second, want equal",
			first.Signature, second.Signature)
	}

	// and the committed histogram matches this run
	assertCommittedCursorStats(t, first)
}

// Tick implements demo.Consumer; a render-only frame is the same pass here.
func (*cursorConsumer) Tick(uint8)   {}
func (*cursorConsumer) Custom(uint8) {}
func (*cursorConsumer) Quit()        {}
func (*cursorConsumer) QuitPass()    {}

// Render implements demo.Consumer's optional render extension.
func (*cursorConsumer) Render(uint8) {}

// MouseMotion records the pointer position the next button record carries.
func (c *cursorConsumer) MouseMotion(x, y uint16) { c.x, c.y = int(x), int(y) }

// MouseWheel records nothing: the wheel drives no cursor resolution.
func (*cursorConsumer) MouseWheel(_, _ int16, _ uint16) {}

// MouseButton resolves one recorded press and ignores the release. EVERY button is
// resolved, not just the left one: the AC's measure is the tape's own
// records_mouse_button_down, and the resolver's job is the pointer position, not the
// verb (diablo.cpp:247's LeftMouseCmd is one caller of it).
//
//nolint:revive // "down" is the recorded event direction (demomode.cpp:833-840).
func (c *cursorConsumer) MouseButton(_ uint8, x, y, _ uint16, down bool) {
	if !down {
		return
	}

	resolved := cursor.Resolve(c.camera, cursor.Pixel{X: int(x), Y: int(y)}, c.probe, world.SizeX, world.SizeY)

	c.outcome.Resolved++
	if resolved.Monster != cursor.None {
		c.outcome.Selected++
	}

	c.outcome.Signature = foldCursor(c.outcome.Signature, resolved)
}

// Key records nothing: the tape's key records gate menus, not the cursor.
func (*cursorConsumer) Key(uint32, uint16, bool) {}

// replayCursor runs the tape through the resolver.
func replayCursor(t *testing.T, raw []byte) cursorOutcome {
	t.Helper()

	consumer := &cursorConsumer{probe: scriptedProbe(), camera: scriptedCamera()}
	if err := demo.NewPlaybackFramed(bytes.NewReader(raw), consumer, demo.UpstreamFraming).Run(); err != nil {
		t.Fatalf("playback: %v", err)
	}

	return consumer.outcome
}

// foldCursor mixes one resolved Cursor into a running signature (FNV-1a over the
// tile, the monster id and the flip flag).
func foldCursor(hash uint64, resolved cursor.Cursor) uint64 {
	const (
		fnvOffset = 14695981039346656037
		fnvPrime  = 1099511628211
	)

	if hash == 0 {
		hash = fnvOffset
	}

	words := []uint64{
		uint64(resolved.Tile.X), uint64(resolved.Tile.Y),
		uint64(uint32(resolved.Monster + 1)), flipWord(resolved),
	}

	for _, word := range words {
		hash ^= word
		hash *= fnvPrime
	}

	return hash
}

// flipWord is the flip flag as a 0/1 word.
func flipWord(resolved cursor.Cursor) uint64 {
	if resolved.Flip {
		return 1
	}

	return 0
}

// scriptedProbe is the committed L1 roster placed on a fixed patch of the dungeon:
// four Fallen (Bottom|Middle) and two Scenarios' worth of Skeletons, so the probe has
// something to find under the tape's clicks.
func scriptedProbe() cursor.Probe {
	probe := newProbe()

	// The seed's entry tile is (49,63) (the reference census's ViewX/ViewY); the
	// scripted pack stands on the 20x20 patch south-east of it, which is where the
	// tape's clicks cluster.
	placements := []struct {
		x, y   int
		region uint8
	}{
		{55, 60, cursor.RegionBottom | cursor.RegionMiddle},
		{58, 62, cursor.RegionBottom | cursor.RegionMiddle},
		{61, 65, cursor.RegionBottom | cursor.RegionMiddle},
		{64, 67, cursor.RegionBottom | cursor.RegionMiddle},
		{56, 68, cursor.RegionMiddle | cursor.RegionTop},
		{62, 70, cursor.RegionMiddle | cursor.RegionTop},
	}

	for id, placement := range placements {
		probe.monsters[world.Tile{X: placement.x, Y: placement.y}] = cursor.Selection{
			ID: id, Region: placement.region, Selectable: true,
		}
	}

	return probe
}

// scriptedCamera is the tape's camera: a still hero, so the view is fixed for the
// whole tape. The tile counts are the 640x480 geometry less the main panel
// (tilemap.TilesInView + RowsCoveredByPanel, scrollrt.cpp:1605-1674).
func scriptedCamera() tilemap.View {
	columns, rows := tilemap.TilesInView(screenWidth, screenHeight)
	lowRows := rows - tilemap.RowsCoveredByPanel(screenWidth, panelWidth, panelHeight)

	return tilemap.View{Columns: columns, LowRows: lowRows, ViewX: tapeHeroX, ViewY: tapeHeroY}
}

// readTape decodes the committed xxd dump of the demo tape.
func readTape(t *testing.T) []byte {
	t.Helper()

	dump, err := os.ReadFile(tapeHexPath)
	if err != nil {
		t.Fatalf("read committed tape: %v", err)
	}

	raw, err := gametestsupport.DecodeXXD(dump)
	if err != nil {
		t.Fatalf("decode committed tape: %v", err)
	}

	return raw
}

// assertCommittedCursorStats checks the committed histogram against this run.
func assertCommittedCursorStats(t *testing.T, got cursorOutcome) {
	t.Helper()

	file, err := os.Open(cursorStatsPath)
	if err != nil {
		t.Fatalf("read committed cursor stats: %v", err)
	}
	defer func() { _ = file.Close() }()

	values := readCursorStats(t, file)

	for _, want := range []struct {
		key   string
		value int
	}{
		{"button_downs_resolved", got.Resolved},
		{"monster_selected", got.Selected},
		{"cursor_signature", int(got.Signature & 0x7fffffff)},
	} {
		if values[want.key] != want.value {
			t.Fatalf("committed %s = %d, want %d (regenerate the file with the resolver's own run)",
				want.key, values[want.key], want.value)
		}
	}
}

// readCursorStats parses the committed histogram.
func readCursorStats(t *testing.T, file *os.File) map[string]int {
	t.Helper()

	values := map[string]int{}

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()
		if line == "" || line[0] == '#' {
			continue
		}

		var key string

		var value int

		if _, err := fmt.Sscanf(line, "%s\t%d", &key, &value); err != nil {
			t.Fatalf("committed cursor stats row %q: %v", line, err)
		}

		values[key] = value
	}

	if err := scanner.Err(); err != nil {
		t.Fatalf("scan committed cursor stats: %v", err)
	}

	return values
}
