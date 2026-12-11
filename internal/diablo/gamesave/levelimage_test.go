package gamesave_test

// The level-image rebuild's own gates: the guards a span decoder must refuse, the
// purity contract (two rebuilds of one stream are equal and the game's RNG stream
// does not move), and the retail records the rebuild reads. The geometry's
// cross-check against the boot save lives in the integration gate
// (internal/integration/liveboot_levelimage_test.go), which is where the session
// boots.

import (
	"encoding/binary"
	"encoding/csv"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"testing"

	"github.com/bmcszk/devilutionGo/internal/diablo/gamesave"
	"github.com/bmcszk/devilutionGo/internal/diablo/levels"
	"github.com/bmcszk/devilutionGo/internal/engine"
	"github.com/bmcszk/devilutionGo/internal/game/testsupport"
	"github.com/bmcszk/devilutionGo/internal/game/world"
	"github.com/bmcszk/devilutionGo/internal/persist"
	"github.com/bmcszk/devilutionGo/internal/render"
)

// The retail level records the rebuild reads, from the committed corpora the
// DRLG and render parity gates own.
const (
	levelImageMegaTilePath = "../../testdata/drlg/assets/l1.til.csv"
	levelImageSOLPath      = "../../testdata/render/tiles/sol/l1.sol.hex"
)

// TestLevelImageRefusesWhatItCannotRebuild is the guard table: a span whose level
// no ported generator serves, or whose seed table has no word for its level, must
// be an error — never a silently empty image.
func TestLevelImageRefusesWhatItCannotRebuild(t *testing.T) {
	assets := levelImageAssets(t)

	tests := []struct {
		name string
		span gamesave.GameSpan
	}{
		{
			name: "catacombs level type",
			span: gamesave.GameSpan{
				Header:       persist.GameHeader{CurrLevel: 5, LevelType: 2},
				DungeonSeeds: []uint32{0, 0, 0, 0, 0, 1},
			},
		},
		{
			name: "level outside the seed table",
			span: gamesave.GameSpan{
				Header:       persist.GameHeader{CurrLevel: 7, LevelType: 1},
				DungeonSeeds: []uint32{0, 1},
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			// when the rebuild is asked for an image it cannot produce
			image, err := test.span.LevelImage(nil, levels.Quests{}, assets)

			// then it refuses instead of serving a blank level
			assertLevelImageRefused(t, image, err)
		})
	}
}

// TestLevelImageRefusesAMalformedMegaTileTable pins the .til guard: the record is
// a whole number of four-micro-id tiles (diablo.cpp:1360-1385).
func TestLevelImageRefusesAMalformedMegaTileTable(t *testing.T) {
	// given a span the rebuild could otherwise serve
	span := gamesave.GameSpan{
		Header:       persist.GameHeader{CurrLevel: 1, LevelType: 1},
		DungeonSeeds: []uint32{0, 1545811660},
	}

	// when the mega-tile record is three bytes, not a whole tile
	assets := gamesave.LevelAssets{MegaTiles: []byte{1, 2, 3}, SOL: levelImageSOL(t)}

	// then the rebuild refuses it
	if _, err := span.LevelImage(nil, levels.Quests{}, assets); err == nil {
		t.Fatal("LevelImage accepted a 3-byte mega tile table")
	}
}

// TestLevelImageIsPure is the determinism contract: the same stream and the same
// records give the same image twice, and the rebuild leaves the game's
// package-level RNG stream where it found it — the generator runs on its own LCG
// (gamesave/levelimage.go lcgRnd).
func TestLevelImageIsPure(t *testing.T) {
	// given a span whose level the ported cathedral generator serves
	span := gamesave.GameSpan{
		Header:       persist.GameHeader{CurrLevel: 1, LevelType: 1},
		DungeonSeeds: []uint32{1900345647, 1545811660},
	}
	assets := levelImageAssets(t)
	seeds := persist.LevelSeeds{{}, {Present: true, Seed: 2688303048}}

	// and a pinned engine RNG state
	engine.SetRndSeed(0x5EED)
	before := engine.GetLCGEngineState()

	// when the image is rebuilt twice
	first := levelImage(t, span, seeds, assets)
	second := levelImage(t, span, seeds, assets)

	// then both are the same value
	if !slices.Equal(first.Piece, second.Piece) {
		t.Fatal("two rebuilds of one stream produced different piece grids")
	}

	if !slices.Equal(first.SOL, second.SOL) || !slices.Equal(first.Trans, second.Trans) {
		t.Fatal("two rebuilds of one stream produced different SOL or transparency records")
	}

	// and the engine's own stream did not advance
	if after := engine.GetLCGEngineState(); after != before {
		t.Fatalf("the rebuild moved the engine RNG stream: %#x → %#x", before, after)
	}
}

// TestLevelImageCarriesTheRetailSOLRecord pins the classification the image hands
// the grid: MAXTILES entries with the cathedral hand patches applied
// (levels/dun_tile_data.cpp:100-164) and the level's own piece ids inside it.
func TestLevelImageCarriesTheRetailSOLRecord(t *testing.T) {
	// given the rebuild of a cathedral level
	span := gamesave.GameSpan{
		Header:       persist.GameHeader{CurrLevel: 1, LevelType: 1},
		DungeonSeeds: []uint32{0, 1545811660},
	}
	// when the level is rebuilt
	image := levelImage(t, span, nil, levelImageAssets(t))

	// then the record covers the whole piece range
	if len(image.SOL) != render.MaxTiles {
		t.Fatalf("the image's SOL record is %d entries, want MAXTILES %d", len(image.SOL), render.MaxTiles)
	}

	// and it carries the three hand patches upstream marks by name: arched tiles
	// 9/15/16 gain BlockLight|BlockMissile, and the mis-marked wall 450 too
	assertSOLPatched(t, image.SOL)

	// and the grids are one level image, every piece inside the record
	assertLevelGrids(t, image)
}

// assertSOLPatched fails on a hand patch the cathedral record must carry
// (levels/dun_tile_data.cpp:107-133).
func assertSOLPatched(t *testing.T, sol []byte) {
	t.Helper()

	patch := byte(render.TilePropertiesBlockLight | render.TilePropertiesBlockMissile)

	for _, index := range []int{9, 15, 16, 450} {
		if sol[index]&patch != patch {
			t.Fatalf("SOL[%d] = %#02x, want the cathedral patch %#02x", index, sol[index], patch)
		}
	}
}

// assertLevelGrids fails when the piece or transparency grid is not one level
// image, or a piece indexes outside the SOL record.
func assertLevelGrids(t *testing.T, image *world.LevelLayout) {
	t.Helper()

	tiles := world.SizeX * world.SizeY

	if len(image.Piece) != tiles {
		t.Fatalf("the piece grid is %d tiles, want %d", len(image.Piece), tiles)
	}

	if len(image.Trans) != tiles {
		t.Fatalf("the transparency grid is %d tiles, want %d", len(image.Trans), tiles)
	}

	for i, piece := range image.Piece {
		if piece < 0 || piece >= len(image.SOL) {
			t.Fatalf("piece %d at tile %d indexes outside the SOL record", piece, i)
		}
	}
}

// assertLevelImageRefused fails when the rebuild serves an image for a span it
// cannot rebuild, or serves one beside an error.
func assertLevelImageRefused(t *testing.T, image *world.LevelLayout, err error) {
	t.Helper()

	if err == nil {
		t.Fatalf("LevelImage = %v, want an error", image)
	}

	if image != nil {
		t.Fatalf("LevelImage returned an image beside the error: %v", image.Piece[:4])
	}
}

// levelImage rebuilds one image and fails the test on error.
func levelImage(
	t *testing.T, span gamesave.GameSpan, seeds persist.LevelSeeds, assets gamesave.LevelAssets,
) *world.LevelLayout {
	t.Helper()

	image, err := span.LevelImage(seeds, levels.Quests{}, assets)
	if err != nil {
		t.Fatalf("LevelImage: %v", err)
	}

	return image
}

// levelImageAssets supplies the cathedral's retail records from the committed
// corpora.
func levelImageAssets(t *testing.T) gamesave.LevelAssets {
	t.Helper()

	return gamesave.LevelAssets{MegaTiles: levelImageMegaTiles(t), SOL: levelImageSOL(t)}
}

// levelImageMegaTiles rebuilds the .til record from the committed mega-tile table.
func levelImageMegaTiles(t *testing.T) []byte {
	t.Helper()

	records := levelImageCSV(t, levelImageMegaTilePath)
	if len(records) != 2 {
		t.Fatalf("%s: %d records, want 2", levelImageMegaTilePath, len(records))
	}

	count, err := strconv.Atoi(records[0][0])
	if err != nil {
		t.Fatalf("%s: header count: %v", levelImageMegaTilePath, err)
	}

	if got := len(records[1]); got != count*4 {
		t.Fatalf("%s: %d micro ids, want %d", levelImageMegaTilePath, got, count*4)
	}

	out := make([]byte, 0, count*8)

	for _, field := range records[1] {
		micro, err := strconv.ParseUint(field, 10, 16)
		if err != nil {
			t.Fatalf("%s: micro id %q: %v", levelImageMegaTilePath, field, err)
		}

		out = binary.LittleEndian.AppendUint16(out, uint16(micro))
	}

	return out
}

// levelImageCSV parses one committed comma-separated corpus file.
func levelImageCSV(t *testing.T, path string) [][]string {
	t.Helper()

	file, err := os.Open(filepath.Clean(path))
	if err != nil {
		t.Fatalf("open corpus %s: %v", path, err)
	}

	defer func() { _ = file.Close() }()

	reader := csv.NewReader(file)
	reader.FieldsPerRecord = -1

	records, err := reader.ReadAll()
	if err != nil {
		t.Fatalf("parse corpus %s: %v", path, err)
	}

	return records
}

// levelImageSOL loads the committed cathedral SOL record and applies the level
// type's hand patches: the production rebuild takes the PATCHED record (this
// package may not import the render layer that ports the patch table, ADR-017),
// so the caller here is the one that runs render.LoadSOLData +
// render.ApplySOLHandPatches, exactly like the town layout source.
// levelImageSOL decodes the committed cathedral SOL record.
func levelImageSOL(t *testing.T) []byte {
	t.Helper()

	dump, err := os.ReadFile(filepath.Clean(levelImageSOLPath))
	if err != nil {
		t.Fatalf("read committed SOL record: %v", err)
	}

	sol, err := testsupport.DecodeXXD(dump)
	if err != nil {
		t.Fatalf("decode committed SOL record: %v", err)
	}

	values, err := render.LoadSOLData(sol)
	if err != nil {
		t.Fatalf("LoadSOLData: %v", err)
	}

	patched := render.ApplySOLHandPatches(values, render.LevelCathedral)

	out := make([]byte, render.MaxTiles)
	for i, entry := range patched {
		out[i] = byte(entry)
	}

	return out
}
