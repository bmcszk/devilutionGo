package gamesave

// This file REBUILDS the level's world-tile image the way LoadGame does. The
// save's level stream carries no dPiece and no SOL record (LoadLevel reads
// dCorpse, the counts, the monster/object/item blocks, dFlags, dItem, dMonster,
// dObject, dLight, dPreLight and AutomapView — loadsave.cpp:2013-2042,
// :2076-2108); upstream regenerates the geometry at load time from the save's
// own seed words and the level's retail tile records:
//
//	LoadGame -> LoadGameLevel(firstflag, ENTRY_LOAD)      loadsave.cpp:2542
//	LoadGameLevelStandardLevel -> CreateLevel(lvldir)     diablo.cpp:3319-3321
//	CreateLevel -> CreateDungeon(DungeonSeeds[currlevel]) diablo.cpp:1441-1443
//	CreateL5Dungeon -> SetRndSeed + GenerateLevel + Pass3 levels/drlg_l1.cpp:1298-1313
//	GenerateLevel re-anchors to LevelSeeds[currlevel]     levels/drlg_l1.cpp:1166-1169
//	LoadLevelSOLData                                       diablo.cpp:3402-3416
//	pMegaTiles from levels/l1data/l1.til                   diablo.cpp:1360-1385
//	Pass3 = DRLG_LPass3 + InitDungeonPieces                levels/gendung.cpp:591-624
//
// The generator, the Pass3 expansion and the SOL hand patches are already ported
// and parity-pinned (internal/diablo/levels, internal/render); this file is the
// LOAD wiring — it feeds them the boot save's own seeds and the retail level
// records, and hands the session a world.LevelLayout.

import (
	"encoding/binary"
	"fmt"

	"github.com/bmcszk/devilutionGo/internal/diablo/levels"
	"github.com/bmcszk/devilutionGo/internal/engine"
	"github.com/bmcszk/devilutionGo/internal/game/world"
	"github.com/bmcszk/devilutionGo/internal/persist"
)

// cathedralLevelType is DTYPE_CATHEDRAL (levels/gendung_defs.hpp:15-26): the one
// level type CreateL5Dungeon serves and levels.GenerateL1 generates today. Each
// other type is its own generator, and none of them is wired to a boot yet.
const cathedralLevelType = 1

// loadEntry is ENTRY_LOAD (levels/gendung_defs.hpp:28-38), the entry LoadGame
// passes to CreateLevel (loadsave.cpp:2542). It changes no tile: the cathedral
// stairs' entry branches only move ViewPosition (levels/drlg_l1.cpp:1073-1111),
// and a load takes its view position from the save header instead.
const loadEntry levels.Entry = 4

// LevelAssets are the two retail level records the rebuild reads, both loaded by
// the game before a level is entered: the mega-tile table LoadLvlGFX reads
// (diablo.cpp:1360-1385, `levels\l1data\l1.til`) and the SOL record
// LoadLevelSOLData reads (levels/dun_tile_data.cpp:100-164,
// `levels\l1data\l1.sol`). The caller owns where the bytes come from — the span
// decoder never opens a file (ADR-022).
type LevelAssets struct {
	// MegaTiles is the whole .til record: 8 bytes per mega tile, four
	// little-endian micro tile ids in file order (dun_tile_data.hpp:56-61).
	MegaTiles []byte
	// SOL is the record LoadLevelSOLData hands the level: one TileProperties
	// byte per piece id, the level type's hand patches ALREADY applied. The
	// patch step is the caller's, like the town layout's record, because this
	// package is simulation code and may not import the render layer that ports
	// it (ADR-017 sim purity; render.LoadSOLData + render.ApplySOLHandPatches are
	// the port, levels/dun_tile_data.cpp:100-164).
	SOL []byte
}

// LevelImage rebuilds the level the save was played in: the piece grid Pass3
// expands, the SOL classification LoadLevelSOLData gives it, and the
// transparency regions the generator filled. It is what a load installs instead
// of an empty grid, and it is pure: the seeds and records are the only inputs,
// and the generator runs on its own LCG so no package-level RNG state moves.
//
// seeds is the archive's `levelseeds` entry (loadsave.cpp:1919-1932): a level
// that recorded one is re-generated from it (levels/drlg_l1.cpp:1166-1169) and
// a level without one from DungeonSeeds[currlevel] (diablo.cpp:1441-1443). The
// span does not decode the quest block, so quest availability — which decides
// the cathedral's set pieces (levels/drlg_l1.cpp:1073-1111, :1294) — is the
// caller's input; for level 1 every cathedral quest is level-gated away
// (levels/tables/questdat.cpp:64-75).
func (s GameSpan) LevelImage(
	seeds persist.LevelSeeds, quests levels.Quests, assets LevelAssets,
) (*world.LevelLayout, error) {
	level := int(s.Header.CurrLevel)

	if s.Header.LevelType != cathedralLevelType {
		return nil, fmt.Errorf("gamesave: level image for dungeon type %d (level %d): the level-type "+
			"generator wiring is the home of every type but the cathedral", s.Header.LevelType, level)
	}

	seed, err := s.dungeonSeed(level)
	if err != nil {
		return nil, err
	}

	megaTiles, err := parseMegaTiles(assets.MegaTiles)
	if err != nil {
		return nil, fmt.Errorf("gamesave: level image: %w", err)
	}

	pieces, trans, err := generateLevel(
		level, seed, levelSeedFor(seeds, level), quests, s.Player.OriginalCathedral, megaTiles)
	if err != nil {
		return nil, err
	}

	return &world.LevelLayout{Piece: pieces, SOL: solRecord(assets.SOL), Trans: trans}, nil
}

// dungeonSeed is DungeonSeeds[currlevel] (diablo.cpp:1441-1443): the word
// LoadGame reads for every level (loadsave.cpp:2517-2521).
func (s GameSpan) dungeonSeed(level int) (uint32, error) {
	if level < 0 || level >= len(s.DungeonSeeds) {
		return 0, fmt.Errorf("gamesave: level image: level %d is outside the %d-word DungeonSeeds table",
			level, len(s.DungeonSeeds))
	}

	return s.DungeonSeeds[level], nil
}

// levelSeedFor is LevelSeeds[level], or 0 when the save recorded none: the
// generator re-seeds from it only when present (levels/drlg_l1.cpp:1166-1169).
func levelSeedFor(seeds persist.LevelSeeds, level int) uint32 {
	if level < 0 || level >= len(seeds) || !seeds[level].Present {
		return 0
	}

	return seeds[level].Seed
}

// generateLevel runs CreateL5Dungeon + Pass3 over a LOCAL generator, so the
// catalogue's RNG stream is untouched by a decode.
func generateLevel(
	level int, seed, levelSeed uint32, quests levels.Quests, originalCathedral bool, megaTiles []levels.MegaTile,
) ([]int, []int8, error) {
	dungeon := levels.NewDungeon(levels.Cathedral, level)
	dungeon.Rnd = lcgRnd(seed)
	dungeon.LevelSeed = levelSeed

	err := levels.GenerateL1(dungeon, levels.Options{
		Entry:             loadEntry,
		OriginalCathedral: originalCathedral,
		Quests:            quests,
	})
	if err != nil {
		return nil, nil, fmt.Errorf("gamesave: level image: GenerateL1(level %d, seed %d): %w", level, seed, err)
	}

	grid := levels.ExpandPieces(dungeon, megaTiles)

	return flattenPieces(grid.Piece), flattenTrans(dungeon.Trans), nil
}

// lcgRnd is the generator's RNG over one private LCG value: CreateL5Dungeon's
// SetRndSeed(rseed) (levels/drlg_l1.cpp:1298-1300) without touching the game's
// package-level stream (engine/random.go).
func lcgRnd(seed uint32) levels.Rnd {
	lcg := engine.LCG{}
	lcg.Seed(seed)

	return levels.Rnd{
		GenerateRnd:       lcg.GenerateRnd,
		RandomIntLessThan: func(v int32) int32 { return max(lcg.GenerateRnd(v), 0) },
		FlipCoin:          func(v uint) bool { return lcg.GenerateRnd(int32(v)) == 0 },
		Discard:           lcg.Discard,
		Seed:              lcg.Seed,
		State:             lcg.State,
	}
}

// flattenPieces is dPiece in the layout's own order: x-major, index x*SizeY+y
// (world/layout.go, the upstream [x][y] indexing of dun_tile_data.hpp:99).
func flattenPieces(pieces [levels.MAXDUNX][levels.MAXDUNY]uint16) []int {
	out := make([]int, 0, levels.MAXDUNX*levels.MAXDUNY)

	for x := range levels.MAXDUNX {
		for y := range levels.MAXDUNY {
			out = append(out, int(pieces[x][y]))
		}
	}

	return out
}

// flattenTrans is dTransVal in the same x-major order as dPiece.
func flattenTrans(trans [levels.MAXDUNX][levels.MAXDUNY]int8) []int8 {
	out := make([]int8, 0, levels.MAXDUNX*levels.MAXDUNY)

	for x := range levels.MAXDUNX {
		for y := range levels.MAXDUNY {
			out = append(out, trans[x][y])
		}
	}

	return out
}

// parseMegaTiles reads the .til record: an array of MegaTile, four
// little-endian micro ids each, loaded whole by LoadFileInMem<MegaTile>
// (diablo.cpp:1360-1385).
func parseMegaTiles(data []byte) ([]levels.MegaTile, error) {
	const megaTileBytes = 4 * 2

	if len(data) == 0 || len(data)%megaTileBytes != 0 {
		return nil, fmt.Errorf("mega tile table of %d bytes is not four little-endian ids per tile",
			len(data))
	}

	tiles := make([]levels.MegaTile, 0, len(data)/megaTileBytes)

	for off := 0; off+megaTileBytes <= len(data); off += megaTileBytes {
		tiles = append(tiles, levels.MegaTile{
			Micro1: binary.LittleEndian.Uint16(data[off:]),
			Micro2: binary.LittleEndian.Uint16(data[off+2:]),
			Micro3: binary.LittleEndian.Uint16(data[off+4:]),
			Micro4: binary.LittleEndian.Uint16(data[off+6:]),
		})
	}

	return tiles, nil
}

// solRecord copies the SOL record the level's pieces index. Entries the record
// does not reach stay unwritten, exactly like the upstream SOLData[MAXTILES]
// array's own zero default, and the grid's predicates then read no flags.
func solRecord(data []byte) []byte {
	sol := make([]byte, len(data))
	copy(sol, data)

	return sol
}
