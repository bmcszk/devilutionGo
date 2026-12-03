package integration_test

// The reference decoder: the committed demo 0 save walked through the project's
// own readers into the session the hydrate verb takes. It is test-side on
// purpose — the production import path is the importer CLI's, and a pin does not
// need one.
//
// The walk is loadsave.cpp:2763-2935 in its own order and it works from BOTH
// ends: the fixed-size head (header, seed pairs, player block, quests, portals,
// kill counts, monster records) from the front, and the fixed-size tail
// (dropped items, unique flags, the four common grids, the dungeon grids, the
// premium block, the two automap words) from the back. The blocks between them
// are the object/light/vision blocks, whose sizes the tail walk derives, so no
// offset is a typed magic number.

import (
	"encoding/binary"
	"os"
	"path/filepath"
	"testing"

	"github.com/bmcszk/devilutionGo/internal/engine"
	"github.com/bmcszk/devilutionGo/internal/game/entities"
	"github.com/bmcszk/devilutionGo/internal/game/items"
	"github.com/bmcszk/devilutionGo/internal/game/monsters"
	"github.com/bmcszk/devilutionGo/internal/game/session"
	"github.com/bmcszk/devilutionGo/internal/game/testsupport"
	"github.com/bmcszk/devilutionGo/internal/game/world"
	"github.com/bmcszk/devilutionGo/internal/persist"
)

// portalRecordSize is the SavePortal stride: five 32-bit words
// (loadsave.cpp:1814-1826).
const portalRecordSize = 5 * 4

// referenceMode is the reference tape's mode: shareware Diablo (gbIsSpawn,
// timedemo_test.cpp:66).
var referenceMode = persist.GameMode{Spawn: true}

// referenceSpan is one decoded save's sections.
type referenceSpan struct {
	Header persist.GameHeader
	Player entities.Player
	Words  persist.PlayerBlockWords
	// MonsterRecords are the raw SaveMonster images, in the block's order.
	MonsterRecords [][]byte
	// KillCounts is MonsterKillCounts.
	KillCounts []int32
	// Seed is DungeonSeeds[currlevel].
	Seed uint32
	// Flags, MonsterCells, ItemCells and ObjectCells are the grids, indexed
	// [y*SizeX+x].
	Flags, MonsterCells, ItemCells, ObjectCells []uint8
	// DroppedItems is the floor's record set.
	DroppedItems persist.DroppedItems
	// UniqueFlags is the 128-slot unique-item array.
	UniqueFlags []bool
	// DLight is the common dLight grid.
	DLight []uint8
	// PremiumCount and PremiumLevel are the smith's counters.
	PremiumCount, PremiumLevel int32
	// PremiumItems are the smith's stock records, verbatim (the stores feature
	// owns generating a live stock; a load carries the stock the save holds).
	PremiumItems [][]byte
	// AutomapActive and AutoMapScale are the stream's last two words.
	AutomapActive bool
	AutoMapScale  int32
}

// readReferenceSpan decodes the reference game stream.
func readReferenceSpan(t *testing.T) referenceSpan {
	t.Helper()

	entry := referenceStreamEntry(t)
	span := referenceSpan{Header: readSpanHeader(t, entry), Seed: readSpanSeed(entry, 0)}
	span.readHead(t, entry)
	span.readTail(t, entry)

	return span
}

// readSpanHeader decodes the fixed header.
func readSpanHeader(t *testing.T, entry []byte) persist.GameHeader {
	t.Helper()

	header, _, err := persist.DecodeGameHeader(entry)
	if err != nil {
		t.Fatalf("DecodeGameHeader: %v", err)
	}

	return header
}

// readSpanSeed reads DungeonSeeds[level] from the seed/type pair array
// (loadsave.cpp:2824-2826): each level is a big-endian seed then a big-endian
// type.
func readSpanSeed(entry []byte, level int) uint32 {
	off := persist.GameHeaderSize + level*8

	return binary.BigEndian.Uint32(entry[off:])
}

// readHead decodes every fixed-size block from the stream's front.
func (s *referenceSpan) readHead(t *testing.T, entry []byte) {
	t.Helper()

	off := persist.GameHeaderSize + persist.LevelsDiablo*8

	var words persist.PlayerBlockWords

	player, words, err := persist.DecodePlayerBlock(entry[off:off+persist.SavePlayerSize], referenceMode)
	if err != nil {
		t.Fatalf("DecodePlayerBlock: %v", err)
	}

	s.Player, s.Words = player, words
	off += persist.SavePlayerSize
	off += persist.QuestsDiablo * persist.QuestSaveSize(referenceMode)
	off += persist.MaxPortals * portalRecordSize

	s.KillCounts = readSpanKillCounts(entry[off:])
	off += persist.MaxMonsters * 4
	off += persist.MaxMonsters * 4 // the padded ActiveMonsters id table

	count := int(s.Header.ActiveMonsters)

	for i := range count {
		start := off + i*persist.MonsterSaveSize
		s.MonsterRecords = append(s.MonsterRecords, entry[start:start+persist.MonsterSaveSize])
	}
}

// readSpanKillCounts reads MonsterKillCounts over its fixed array.
func readSpanKillCounts(block []byte) []int32 {
	counts := make([]int32, 0, persist.MaxMonsters)

	for i := range persist.MaxMonsters {
		counts = append(counts, int32(binary.BigEndian.Uint32(block[i*4:])))
	}

	return counts
}

// readTail decodes every fixed-size block from the stream's back.
func (s *referenceSpan) readTail(t *testing.T, entry []byte) {
	t.Helper()

	end := len(entry)
	s.AutoMapScale = int32(binary.BigEndian.Uint32(entry[end-4:]))
	s.AutomapActive = entry[end-5] != 0
	end -= 5

	size := persist.SaveItemSize(referenceMode)
	for i := range persist.SmithPremiumDiablo {
		start := end - (persist.SmithPremiumDiablo-i)*size
		s.PremiumItems = append(s.PremiumItems, entry[start:start+size])
	}

	end -= persist.SmithPremiumDiablo * size
	s.PremiumLevel = int32(binary.BigEndian.Uint32(entry[end-4:]))
	s.PremiumCount = int32(binary.BigEndian.Uint32(entry[end-8:]))
	end -= 8

	end = s.readDungeonGrids(entry, end)
	end = s.readCommonGrids(entry, end)
	end = s.readUniqueFlags(entry, end)
	s.readDroppedItems(t, entry, end)
}

// readDungeonGrids walks back over dMissile, AutomapView, dPreLight, dLight,
// dObject, dCorpse and dMonster (loadsave.cpp:2885-2911), keeping the three it
// needs.
func (s *referenceSpan) readDungeonGrids(entry []byte, end int) int {
	cell := world.SizeX * world.SizeY

	end -= cell                                         // dMissile (loadsave.cpp:2907-2911)
	end -= persist.AutomapWidth * persist.AutomapHeight // AutomapView (DMAXX*DMAXY)
	end -= cell                                         // dPreLight
	s.DLight = copyCells(entry[end-cell : end])
	end -= cell // dLight
	s.ObjectCells = copyCells(entry[end-cell : end])
	end -= cell // dObject
	end -= cell // dCorpse

	// dMonster is a big-endian int32 per cell (loadsave.cpp:2886-2888).
	s.MonsterCells = readBeCells(entry[end-cell*4 : end])

	return end - cell*4
}

// readCommonGrids walks back over dItem, dPlayer, dFlags and dLight
// (loadsave.cpp:2869-2884), keeping the two it needs.
func (s *referenceSpan) readCommonGrids(entry []byte, end int) int {
	cell := world.SizeX * world.SizeY

	s.ItemCells = copyCells(entry[end-cell : end])
	end -= cell // dItem
	end -= cell // dPlayer
	s.Flags = copyCells(entry[end-cell : end])
	end -= cell // dFlags

	return end - cell // dLight
}

// readUniqueFlags walks back over the 128-slot flag array.
func (s *referenceSpan) readUniqueFlags(entry []byte, end int) int {
	s.UniqueFlags = make([]bool, persist.UniqueItemFlagSlots)

	for i := range s.UniqueFlags {
		s.UniqueFlags[i] = entry[end-persist.UniqueItemFlagSlots+i] != 0
	}

	return end - persist.UniqueItemFlagSlots
}

// readDroppedItems walks back over the ActiveItems/AvailableItems tables and the
// item records (loadsave.cpp:1838-1852). The record count is the header's own
// ActiveItems, which is what the writer encoded.
func (s *referenceSpan) readDroppedItems(t *testing.T, entry []byte, end int) {
	t.Helper()

	count := int(s.Header.ActiveItems)
	size := persist.SaveItemSize(referenceMode)

	start := end - 2*persist.MaxItems - count*size
	if start < 0 {
		t.Fatalf("dropped-items block starts at %d, past the stream", start)
	}

	decoded, err := persist.DecodeDroppedItems(entry[start:end], size)
	if err != nil {
		t.Fatalf("DecodeDroppedItems: %v", err)
	}

	if decoded.ActiveCount != count {
		t.Fatalf("dropped items decoded %d records, want the header's %d", decoded.ActiveCount, count)
	}

	s.DroppedItems = decoded
}

// copyCells copies a byte grid.
func copyCells(block []byte) []uint8 {
	out := make([]uint8, len(block))
	copy(out, block)

	return out
}

// readBeCells reads a big-endian int32 grid as bytes (every dMonster cell in a
// saved level is a small non-negative id, so the low byte is the id and the
// upper three are zero).
func readBeCells(block []byte) []uint8 {
	out := make([]uint8, 0, len(block)/4)

	for i := 0; i+4 <= len(block); i += 4 {
		out = append(out, uint8(binary.BigEndian.Uint32(block[i:])))
	}

	return out
}

// loaded builds the session's Loaded value from the span.
//
// The level IMAGE is a flat, all-walkable floor: the save format carries no dPiece
// grid (memory_map/game.txt has no piece row), so the layout decides nothing about
// the exported bytes — it only satisfies the grid load, which the hydrate verb
// runs because a loaded session must be able to answer the tile predicates. The
// save's own perml level streams carry the walkable mask and are the
// level-generation wave's (named in the bean's STAYS OPEN list).
func (s referenceSpan) loaded(t *testing.T) session.Loaded {
	t.Helper()

	layout := spanLayout()

	return session.Loaded{
		World: world.LoadedState{
			Level:      int(s.Header.CurrLevel),
			LevelType:  int(s.Header.LevelType),
			LevelSeed:  s.Seed,
			HeroTile:   world.Tile{X: s.Player.Position.Tile.X, Y: s.Player.Position.Tile.Y},
			Lay:        layout,
			Flags:      s.Flags,
			Monsters:   widenCells(s.MonsterCells),
			Items:      s.ItemCells,
			Objects:    narrowCells(s.ObjectCells),
			KillCounts: s.KillCounts,
		},
		Monsters: monsters.LoadedMonsters{
			Monsters: decodeSpanMonsters(t, s.MonsterRecords), KillCounts: s.KillCounts,
		},
		Floor: items.LoadedFloor{Items: decodeSpanFloor(t, s.DroppedItems), Tiles: spanFloorTiles(s.ItemCells)},
		Hero:  &s.Player,
	}
}

// spanLayout is a flat, all-walkable level image: one piece id, no SOL flags.
func spanLayout() *world.LevelLayout {
	piece := make([]int, world.SizeX*world.SizeY)

	return &world.LevelLayout{Piece: piece, SOL: []byte{0}}
}

// decodeSpanMonsters decodes every SaveMonster image.
func decodeSpanMonsters(t *testing.T, records [][]byte) []entities.Monster {
	t.Helper()

	live := make([]entities.Monster, 0, len(records))

	for _, record := range records {
		monster, _, err := persist.DecodeMonsterSave(record)
		if err != nil {
			t.Fatalf("DecodeMonsterSave: %v", err)
		}

		live = append(live, monster)
	}

	return live
}

// decodeSpanFloor decodes every dropped-item record.
func decodeSpanFloor(t *testing.T, dropped persist.DroppedItems) []entities.Item {
	t.Helper()

	live := make([]entities.Item, 0, dropped.ActiveCount)

	for i, record := range dropped.Records {
		save, err := persist.DecodeItemSave(record, referenceMode)
		if err != nil {
			t.Fatalf("DecodeItemSave(%d): %v", i, err)
		}

		live = append(live, entities.Item{
			Seed: save.Seed, CreateInfo: uint16(save.CreateInfo), Itype: int8(save.Type),
			Position: engine.Point{X: int(save.PosX), Y: int(save.PosY)}, IDidx: int16(save.IDIdx),
			Durability: int(save.Durability), MaxDur: int(save.MaxDur), Ivalue: int(save.IValue),
			Magical: uint8(save.Magical), Loc: save.Loc, Class: save.Class,
		})
	}

	return live
}

// spanFloorTiles is where each dropped item lies, from the save's own dItem grid:
// a cell holding index+1 is item index.
func spanFloorTiles(itemCells []uint8) []world.Tile {
	tiles := make([]world.Tile, persist.MaxItems)
	seen := make([]bool, persist.MaxItems)

	for cell, value := range itemCells {
		recordFloorTile(tiles, seen, cell, value)
	}

	out := make([]world.Tile, 0, len(tiles))

	for i, tile := range tiles {
		if seen[i] {
			out = append(out, tile)
		}
	}

	return out
}

// recordFloorTile records one dItem cell's item index and tile, once per index.
func recordFloorTile(tiles []world.Tile, seen []bool, cell int, value uint8) {
	if value == 0 {
		return
	}

	index := int(value) - 1
	if index < 0 || index >= len(tiles) || seen[index] {
		return
	}

	tiles[index] = world.Tile{X: cell % world.SizeX, Y: cell / world.SizeX}
	seen[index] = true
}

// widenCells widens a byte grid to int32 cells.
func widenCells(cells []uint8) []int32 {
	out := make([]int32, len(cells))
	for i, cell := range cells {
		out[i] = int32(cell)
	}

	return out
}

// narrowCells narrows a byte grid to int8 cells.
func narrowCells(cells []uint8) []int8 {
	out := make([]int8, len(cells))
	for i, cell := range cells {
		out[i] = int8(cell)
	}

	return out
}

// referenceStreamEntry returns the reference archive's game entry, codec-decoded
// into the plaintext the memory map describes.
func referenceStreamEntry(t *testing.T) []byte {
	t.Helper()

	dump, err := os.ReadFile(parityReferenceHex)
	if err != nil {
		t.Fatalf("read committed reference dump: %v", err)
	}

	raw, err := testsupport.DecodeXXD(dump)
	if err != nil {
		t.Fatalf("decode committed reference dump: %v", err)
	}

	path := filepath.Join(t.TempDir(), "reference_single_0.sv")
	if err := os.WriteFile(path, raw, 0o600); err != nil {
		t.Fatalf("write reference archive: %v", err)
	}

	entry, err := persist.ReadArchiveEntry(persist.LegacySVStore{Path: path, Mode: referenceMode}, persist.GameEntryName)
	if err != nil {
		t.Fatalf("read reference game entry: %v", err)
	}

	return entry
}
