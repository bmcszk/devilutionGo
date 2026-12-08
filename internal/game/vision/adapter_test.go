package vision_test

// Slice 3a: the committed vision trace through the SESSION adapter.
//
// The pure port's golden (TestVisionRaysGolden, internal/light) pins the ray walk
// over a scripted boundary. This file pins the ADAPTER: the same committed frame,
// the same players, the same walls — but every read and write goes through
// world.State, so the flags land on the session grid the kernel session exports.
//
// The fixture is the trace the light package's own golden reads
// (internal/testdata/light/vision_trace.tsv); this parser is deliberately its own
// (the light package's helper is private to its test package) and reads only the
// parts the session surface is answerable for: dFlags.

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/bmcszk/devilutionGo/internal/game/vision"
	"github.com/bmcszk/devilutionGo/internal/game/world"
	"github.com/bmcszk/devilutionGo/internal/light"
)

const (
	// traceFixturePath is the committed vision trace (the golden's own fixture).
	traceFixturePath = "../../testdata/light/vision_trace.tsv"
	// traceSide is the trace grid's extent: 25x25 tiles (the fixture header).
	traceSide = 25
	// traceWallPiece is the SOL slot the scenario's walls carry; traceSolFloor and
	// traceSolBlockLight are the two slots' record bytes (dun_tile.hpp:106-114,
	// BlockLight = 1 << 1).
	traceWallPiece          = 1
	traceSolFloor      byte = 0
	traceSolBlockLight byte = 1 << 1
	// traceSolSolid is TileProperties::Solid (dun_tile.hpp:106-114).
	traceSolSolid byte = 1 << 0
	// savedFlags is DungeonFlag::SavedFlags (dun_tile_data.hpp:50):
	// Populated | Lit | Explored, the mask the save writes.
	savedFlags uint8 = 0xC8
)

// tracePlayer is the PlayerView one slot of the committed scenario scripts.
type tracePlayer struct {
	id                 int
	myPlayer, friendly bool
	plractive, onLevel bool
	lvlChanging        bool
}

// ID implements light.PlayerView.
func (p tracePlayer) ID() int { return p.id }

// MyPlayer implements light.PlayerView.
func (p tracePlayer) MyPlayer() bool { return p.myPlayer }

// Plractive implements light.PlayerView.
func (p tracePlayer) Plractive() bool { return p.plractive }

// OnActiveLevel implements light.PlayerView.
func (p tracePlayer) OnActiveLevel() bool { return p.onLevel }

// LvlChanging implements light.PlayerView.
func (p tracePlayer) LvlChanging() bool { return p.lvlChanging }

// FriendlyMode implements light.PlayerView.
func (p tracePlayer) FriendlyMode() bool { return p.friendly }

// TestGridVisionRevealsTheCommittedTrace is slice 3a's RED: the adapter writes the
// SAME Lit/Visible set the pure port writes, cell for cell, over the session grid.
func TestGridVisionRevealsTheCommittedTrace(t *testing.T) {
	// given the committed frame's scenario on a session grid
	state := traceState(t)
	adapter := vision.NewGridVision(state)
	list := traceVisionList()

	// when one reveal runs through the adapter's boundary
	list.ProcessVisionList(tracePlayers(), adapter.Boundary())

	// then every tile of the trace window carries the fixture's own flags
	want := readTraceFlags(t, "frame1.flags")
	assertTraceFlags(t, state, want)

	// and the transparency regions the reveal touched are the fixture's
	assertTraceRegions(t, adapter, "frame1.translist 3 7 9")
}

// TestGridVisionBlockLightStopsTheRays is the BlockLight half: a tile behind a
// BlockLight piece is NOT lit, and the tile in front of it is — the property the
// SOL record's dropped BlockLight bit hid from the session (grid.go:132-141).
func TestGridVisionBlockLightStopsTheRays(t *testing.T) {
	// given a corridor split by one BlockLight wall three tiles east of the hero
	state := corridorState(t, 3)
	adapter := vision.NewGridVision(state)
	list := light.NewVisionList()
	list.Activate(light.Point{X: 10, Y: 10}, 8, 0)

	// when the reveal runs
	list.ProcessVisionList([]light.PlayerView{
		tracePlayer{id: 0, myPlayer: true, plractive: true, onLevel: true},
	}, adapter.Boundary())

	// then the near side is visible and lit, the wall's far side is neither
	if !state.Grid().IsTileLit(9, 10) || !state.Grid().IsTileVisible(9, 10) {
		t.Fatal("tile (9,10) in front of the wall is not lit+visible, want the corridor revealed")
	}

	if state.Grid().IsTileLit(14, 10) || state.Grid().IsTileVisible(14, 10) {
		t.Fatal("tile (14,10) behind the BlockLight wall is lit or visible, want the ray stopped")
	}
}

// traceState builds the committed scenario's dungeon on a session grid: the
// BlockLight walls and the three transparency regions the fixture header lists.
func traceState(t *testing.T) *world.State {
	t.Helper()

	state := world.NewState()

	layout := &world.LevelLayout{
		Piece: make([]int, world.SizeX*world.SizeY),
		SOL:   []byte{traceSolFloor, traceSolBlockLight},
		Trans: make([]int8, world.SizeX*world.SizeY),
	}

	for x := 3; x <= 10; x++ {
		setTraceWall(layout, x, 7)
	}

	for y := 6; y <= 18; y++ {
		setTraceWall(layout, 16, y)
	}

	for _, corner := range [][2]int{{10, 16}, {20, 12}, {2, 2}} {
		setTraceWall(layout, corner[0], corner[1])
	}

	spawn := world.Tile{X: 12, Y: 12}

	fillTraceRegion(layout, 4, 4, 8, 8, 3)
	fillTraceRegion(layout, 18, 16, 22, 20, 7)
	fillTraceRegion(layout, 20, 2, 22, 4, 9)

	loadTraceCorridor(t, state, layout, spawn)

	return state
}

// corridorState is a straight corridor with one BlockLight wall, gap tiles away
// from the hero on (10,10).
func corridorState(t *testing.T, gap int) *world.State {
	t.Helper()

	state := world.NewState()

	layout := &world.LevelLayout{
		Piece: make([]int, world.SizeX*world.SizeY),
		SOL:   []byte{traceSolFloor, traceSolBlockLight},
	}

	spawn := world.Tile{X: 10, Y: 10}

	setTraceWall(layout, 10+gap, 10)
	// a wall is also solid, which the light pool's "hidden in a wall" skip reads
	// (lighting.cpp:392): the SOL byte carries Solid as well as BlockLight.
	layout.SOL[traceWallPiece] = traceSolBlockLight | traceSolSolid

	loadTraceCorridor(t, state, layout, spawn)

	return state
}

// loadTraceCorridor loads a level image at the hero's spawn tile.
func loadTraceCorridor(t *testing.T, state *world.State, layout *world.LevelLayout, spawn world.Tile) {
	t.Helper()

	if _, ok := state.LoadLevel(layout, spawn, 1, 1); !ok {
		t.Fatal("the trace scenario's level did not load")
	}
}

// setTraceWall makes one tile the BlockLight wall piece (Piece is x-major,
// dun_tile_data.hpp:99).
func setTraceWall(layout *world.LevelLayout, x, y int) {
	layout.Piece[x*world.SizeY+y] = traceWallPiece
}

// fillTraceRegion stamps one transparency region over an inclusive rectangle.
func fillTraceRegion(layout *world.LevelLayout, fromX, fromY, toX, toY int, region int8) {
	for x := fromX; x <= toX; x++ {
		for y := fromY; y <= toY; y++ {
			layout.Trans[x*world.SizeY+y] = region
		}
	}
}

// traceVisionList is the fixture's four vision slots (frame1: id0 MyPlayer at
// (12,12) r6, id1 friendly (6,6) r5, id2 and id3 hostile r5).
func traceVisionList() *light.VisionList {
	list := light.NewVisionList()
	list.Activate(light.Point{X: 12, Y: 12}, 6, 0)
	list.Activate(light.Point{X: 6, Y: 6}, 5, 1)
	list.Activate(light.Point{X: 18, Y: 18}, 5, 2)
	list.Activate(light.Point{X: 20, Y: 6}, 5, 3)

	return list
}

// tracePlayers is frame1's player set.
func tracePlayers() []light.PlayerView {
	return []light.PlayerView{
		tracePlayer{id: 0, myPlayer: true, plractive: true, onLevel: true},
		tracePlayer{id: 1, plractive: true, onLevel: true, friendly: true},
		tracePlayer{id: 2, plractive: true, onLevel: true},
		tracePlayer{id: 3, plractive: true, onLevel: true},
	}
}

// readTraceFlags parses one "<frame>.flags" section of the committed trace: 25
// rows of 25 hex bytes per y, x = 0..24 (the fixture's own layout).
func readTraceFlags(t *testing.T, section string) [traceSide][traceSide]light.DungeonFlag {
	t.Helper()

	rows := readTraceSection(t, section)
	if len(rows) != traceSide {
		t.Fatalf("fixture section %s has %d rows, want %d", section, len(rows), traceSide)
	}

	var flags [traceSide][traceSide]light.DungeonFlag
	for y, row := range rows {
		parseTraceRow(t, section, y, row, &flags)
	}

	return flags
}

// parseTraceRow decodes one fixture row into the column-major flag array.
func parseTraceRow(t *testing.T, section string, y int, row string, flags *[traceSide][traceSide]light.DungeonFlag) {
	t.Helper()

	if len(row) != 2*traceSide {
		t.Fatalf("fixture row %d of %s is %d chars, want %d", y, section, len(row), 2*traceSide)
	}

	for x := range traceSide {
		value, err := strconv.ParseUint(row[2*x:2*x+2], 16, 8)
		if err != nil {
			t.Fatalf("fixture row %d cell %d: %v", y, x, err)
		}

		flags[x][y] = light.DungeonFlag(value)
	}
}

// readTraceSection returns the data lines of one fixture section, up to the next
// section header.
func readTraceSection(t *testing.T, section string) []string {
	t.Helper()

	lines := traceLines(t)
	start := traceSectionStart(t, lines, section)

	return traceSectionRows(lines[start:])
}

// traceLines reads the committed trace into its lines.
func traceLines(t *testing.T) []string {
	t.Helper()

	raw, err := os.ReadFile(filepath.Join(traceFixturePath))
	if err != nil {
		t.Fatalf("read committed trace %s: %v", traceFixturePath, err)
	}

	return strings.Split(string(raw), "\n")
}

// traceSectionStart is the index of the line after section's header.
func traceSectionStart(t *testing.T, lines []string, section string) int {
	t.Helper()

	for i, line := range lines {
		if strings.TrimRight(line, "\r") == section {
			return i + 1
		}
	}

	t.Fatalf("fixture section %q not found in %s", section, traceFixturePath)

	return 0
}

// traceSectionRows collects a section's data lines: blank lines are skipped and
// the next header (or a comment) ends the section.
func traceSectionRows(lines []string) []string {
	var rows []string

	for _, line := range lines {
		trimmed := strings.TrimRight(line, "\r")
		if trimmed == "" {
			continue
		}

		if strings.HasPrefix(trimmed, "frame") || strings.HasPrefix(trimmed, "#") {
			break
		}

		rows = append(rows, trimmed)
	}

	return rows
}

// assertTraceFlags compares the session grid's flags against the fixture's, over
// the trace window only: the adapter answers for the whole 112x112 dungeon, and
// the fixture's window is what its producer walked.
func assertTraceFlags(t *testing.T, state *world.State, want [traceSide][traceSide]light.DungeonFlag) {
	t.Helper()

	grid := state.Grid()

	for y := range traceSide {
		for x := range traceSide {
			got, expect := uint8(grid.Flags[y][x]), uint8(want[x][y])
			// Only the reveal bits and the automap bit are compared: the fixture
			// projects dFlags through DungeonFlag::SavedFlags.
			if got&savedFlags != expect&savedFlags {
				t.Fatalf("tile (%d,%d) flags = %#x, want the fixture's %#x", x, y, got, expect)
			}
		}
	}
}

// assertTraceRegions pins the TransList the reveal raised against the fixture's
// "<frame>.translist" row.
func assertTraceRegions(t *testing.T, adapter *vision.GridVision, want string) {
	t.Helper()

	const header = "frame1.translist "

	if !strings.HasPrefix(want, header) {
		t.Fatalf("want row %q is not a translist row", want)
	}

	regions := adapter.TransList()
	got := make([]string, 0, len(regions))

	for region, set := range regions {
		if set {
			got = append(got, strconv.Itoa(region))
		}
	}

	if strings.Join(got, " ") != strings.TrimPrefix(want, header) {
		t.Fatalf("TransList = %v, want the fixture's %q", got, strings.TrimPrefix(want, header))
	}
}
