package gamesave

// The load wiring for the level's world-tile image: the save carries no dPiece and no
// SOL record, so a load regenerates the geometry from the save's own seeds and the
// retail level records, then hands the session a world.LevelLayout.

import (
	"encoding/binary"
	"fmt"

	"github.com/bmcszk/devilutionGo/internal/diablo/levels"
	"github.com/bmcszk/devilutionGo/internal/engine"
	"github.com/bmcszk/devilutionGo/internal/game/world"
	"github.com/bmcszk/devilutionGo/internal/persist"
)

// cathedralLevelType is DTYPE_CATHEDRAL: the one type levels.GenerateL1 generates.
const cathedralLevelType = 1

// loadEntry is ENTRY_LOAD, the entry LoadGame passes. It moves no tile: a load takes
// its view position from the save header instead.
const loadEntry levels.Entry = 4

// LevelAssets are the two retail level records a rebuild reads. The caller owns where
// the bytes come from — this package never opens a file.
type LevelAssets struct {
	// MegaTiles is the whole .til record: 8 bytes per mega tile, four little-endian
	// micro tile ids in file order.
	MegaTiles []byte
	// SOL is one TileProperties byte per piece id, the level type's hand patches
	// ALREADY applied: that step belongs to the render layer this package may not
	// import (ADR-017 sim purity).
	SOL []byte
}

// LevelImage rebuilds the level the save was played in: the piece grid Pass3 expands,
// the SOL classification it indexes, and the transparency regions the generator
// filled. It is pure: the seeds and records are the only inputs, and the generator
// runs on its own LCG so no package-level RNG state moves.
//
// seeds is the archive's levelseeds entry. The span does not decode the quest block,
// so quest availability — which decides the cathedral's set pieces — is the caller's
// input.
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

// dungeonSeed is DungeonSeeds[currlevel], the word LoadGame reads for every level.
func (s GameSpan) dungeonSeed(level int) (uint32, error) {
	if level < 0 || level >= len(s.DungeonSeeds) {
		return 0, fmt.Errorf("gamesave: level image: level %d is outside the %d-word DungeonSeeds table",
			level, len(s.DungeonSeeds))
	}

	return s.DungeonSeeds[level], nil
}

// levelSeedFor is LevelSeeds[level], or 0 when the save recorded none.
func levelSeedFor(seeds persist.LevelSeeds, level int) uint32 {
	if level < 0 || level >= len(seeds) || !seeds[level].Present {
		return 0
	}

	return seeds[level].Seed
}

// generateLevel runs CreateL5Dungeon + Pass3 over a local generator.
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

// lcgRnd is the generator's RNG over one private LCG value, so the game's
// package-level stream never moves.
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

// flattenPieces is dPiece in the layout's own x-major order, index x*SizeY+y.
func flattenPieces(pieces [levels.MAXDUNX][levels.MAXDUNY]uint16) []int {
	out := make([]int, 0, levels.MAXDUNX*levels.MAXDUNY)

	for x := range levels.MAXDUNX {
		for y := range levels.MAXDUNY {
			out = append(out, int(pieces[x][y]))
		}
	}

	return out
}

func flattenTrans(trans [levels.MAXDUNX][levels.MAXDUNY]int8) []int8 {
	out := make([]int8, 0, levels.MAXDUNX*levels.MAXDUNY)

	for x := range levels.MAXDUNX {
		for y := range levels.MAXDUNY {
			out = append(out, trans[x][y])
		}
	}

	return out
}

// parseMegaTiles reads the .til record: four little-endian micro ids per mega tile.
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

// solRecord copies the SOL record: entries it does not reach stay zero, like the
// upstream array's own default, and the grid's predicates then read no flags.
func solRecord(data []byte) []byte {
	sol := make([]byte, len(data))
	copy(sol, data)

	return sol
}
