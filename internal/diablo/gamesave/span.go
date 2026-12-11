// Package gamesave decodes one SaveGameData ("game") stream into the value the
// session's hydrate verb takes, so the tape boot and the import pin read a save
// through ONE production path instead of a test-side copy of the walk.
//
// The walk is loadsave.cpp:2763-2935 in its own order and it works from BOTH
// ends: the fixed-size head (header, seed pairs, player block, quests, portals,
// kill counts, monster records) from the stream's front, and the fixed-size tail
// (dropped items, unique flags, the four common grids, the dungeon grids, the
// premium block, the two automap words) from the back. The blocks between the two
// ends are the object/light/vision blocks, whose sizes the tail walk derives, so
// no offset is a typed magic number.
//
// Layer law (ADR-022): this package reads BYTES. It never opens a file, reads a
// clock or iterates a map, so two decodes of the same stream are equal (the
// determinism contract); the caller owns where the bytes come from.
package gamesave

import (
	"encoding/binary"
	"fmt"

	"github.com/bmcszk/devilutionGo/internal/game/entities"
	"github.com/bmcszk/devilutionGo/internal/persist"
)

// portalRecordSize is the SavePortal stride: five 32-bit words
// (loadsave.cpp:1814-1826).
const portalRecordSize = 5 * 4

// townLevelType is DTYPE_TOWN: a town stream carries no monster block and no
// dungeon grids (loadsave.cpp:2845, :2885), so this walk does not apply to it.
const townLevelType = 0

// GameSpan is one decoded SaveGameData stream: every block the load path reads,
// as the save holds them.
type GameSpan struct {
	// Mode is the game mode the stream was encoded in: it selects the quest
	// record width and the item record's index remap (loadsave.cpp:2114-2115).
	Mode persist.GameMode
	// Header is the stream's own header.
	Header persist.GameHeader
	// Player and Words are the player block's entity and its block-only words
	// (loadsave.cpp:1257-1504).
	Player entities.Player
	Words  persist.PlayerBlockWords
	// MonsterRecords are the raw SaveMonster images, in the block's order.
	MonsterRecords [][]byte
	// KillCounts is MonsterKillCounts (loadsave.cpp:2811-2816).
	KillCounts []int32
	// Seed is the stream's first DungeonSeeds word: what the exporter re-writes
	// at index 0 (the per-level table below is what a level REBUILD reads).
	Seed uint32
	// DungeonSeeds is the whole per-level seed table, one word per level
	// (loadsave.cpp:2517-2521). DungeonSeeds[currlevel] is the seed the level was
	// generated from (diablo.cpp:1441-1443) — what LevelImage regenerates it with.
	DungeonSeeds []uint32
	// Flags, MonsterCells, ItemCells and ObjectCells are the grids, indexed
	// [y*SizeX+x]. MonsterCells keeps the record's int32 so a negative cell
	// (a monster in flight, monster.cpp:5045-5050) keeps its sign.
	Flags, ItemCells, ObjectCells []uint8
	MonsterCells                  []int32
	// DLight is the common dLight grid (the stream writes it twice; this is the
	// common section's copy, and the dungeon tail's is the same image).
	DLight []uint8
	// PreLights is dPreLight, the shade a light's footprint returns to
	// (loadsave.cpp:2640-2643).
	PreLights []uint8
	// AutomapView is the explored map over DMAXX*DMAXY, row-outer
	// [y*AutomapWidth+x], the stream's own bytes (loadsave.cpp:2644-2649).
	AutomapView []uint8
	// DroppedItems is the floor's record set (loadsave.cpp:1838-1852).
	DroppedItems persist.DroppedItems
	// UniqueFlags is the 128-slot unique-item array.
	UniqueFlags []bool
	// PremiumCount and PremiumLevel are the smith's counters.
	PremiumCount, PremiumLevel int32
	// PremiumItems are the smith's stock records, verbatim (the stores feature
	// owns generating a live stock; a load carries the stock the save holds).
	PremiumItems [][]byte
	// AutomapActive and AutoMapScale are the stream's last two words
	// (loadsave.cpp:2925-2926).
	AutomapActive bool
	AutoMapScale  int32
}

// tail is the backwards walk's cursor: end is the first byte not yet consumed.
type tail struct {
	entry []byte
	end   int
}

// back consumes the n bytes before the cursor and returns them.
func (t *tail) back(n int) ([]byte, error) {
	if n < 0 || t.end-n < 0 {
		return nil, fmt.Errorf("gamesave: tail block of %d bytes runs past the stream's %d: %w",
			n, len(t.entry), persist.ErrShortRecord)
	}

	t.end -= n

	return t.entry[t.end : t.end+n], nil
}

// ReadGameSpan decodes one game stream. It rejects a stream that is too short for
// the blocks it claims and a TOWN stream, whose layout this walk does not
// describe.
func ReadGameSpan(entry []byte, mode persist.GameMode) (GameSpan, error) {
	header, _, err := persist.DecodeGameHeader(entry)
	if err != nil {
		return GameSpan{}, fmt.Errorf("gamesave: header: %w", err)
	}

	if header.LevelType == townLevelType {
		return GameSpan{}, fmt.Errorf("gamesave: level type %d is town, whose stream carries no dungeon blocks: %w",
			header.LevelType, persist.ErrShortRecord)
	}

	span := GameSpan{Mode: mode, Header: header, Seed: readSeed(entry, 0), DungeonSeeds: readDungeonSeeds(entry)}

	if err := span.readHead(entry); err != nil {
		return GameSpan{}, err
	}

	if err := span.readTail(entry); err != nil {
		return GameSpan{}, err
	}

	return span, nil
}

// readSeed reads DungeonSeeds[level]: each level is a big-endian seed then a
// big-endian type (loadsave.cpp:2824-2826).
func readSeed(entry []byte, level int) uint32 {
	off := persist.GameHeaderSize + level*8
	if off+4 > len(entry) {
		return 0
	}

	return binary.BigEndian.Uint32(entry[off:])
}

// readDungeonSeeds reads the per-level seed table: giNumberOfLevels pairs of a
// big-endian seed and a big-endian type (loadsave.cpp:2517-2521). The bound is
// the Diablo count, the same one readHead's player-block offset uses (a Hellfire
// stream's 25-level table is the recorded gap of the Hellfire mode, not a second
// width to invent here).
func readDungeonSeeds(entry []byte) []uint32 {
	seeds := make([]uint32, 0, persist.LevelsDiablo)

	for level := range persist.LevelsDiablo {
		off := persist.GameHeaderSize + level*8
		if off+4 > len(entry) {
			return seeds
		}

		seeds = append(seeds, binary.BigEndian.Uint32(entry[off:]))
	}

	return seeds
}

// readHead decodes every fixed-size block from the stream's front.
func (s *GameSpan) readHead(entry []byte) error {
	off := persist.GameHeaderSize + persist.LevelsDiablo*8

	blockEnd, err := spanBlock(entry, off, persist.SavePlayerSize)
	if err != nil {
		return fmt.Errorf("gamesave: player block: %w", err)
	}

	player, words, err := persist.DecodePlayerBlock(entry[off:blockEnd], s.Mode)
	if err != nil {
		return fmt.Errorf("gamesave: player block: %w", err)
	}

	s.Player, s.Words = player, words

	off = blockEnd + persist.QuestsDiablo*persist.QuestSaveSize(s.Mode) + persist.MaxPortals*portalRecordSize

	countsEnd, err := spanBlock(entry, off, persist.MaxMonsters*8)
	if err != nil {
		return fmt.Errorf("gamesave: monster counts: %w", err)
	}

	s.KillCounts = readKillCounts(entry[off:countsEnd])

	return s.readMonsterRecords(entry, countsEnd)
}

// readMonsterRecords slices the header's ActiveMonsters records out of the
// stream (loadsave.cpp:2845-2847).
func (s *GameSpan) readMonsterRecords(entry []byte, off int) error {
	count := int(s.Header.ActiveMonsters)

	end, err := spanBlock(entry, off, count*persist.MonsterSaveSize)
	if err != nil {
		return fmt.Errorf("gamesave: %d monster records: %w", count, err)
	}

	s.MonsterRecords = make([][]byte, 0, count)

	for start := off; start < end; start += persist.MonsterSaveSize {
		s.MonsterRecords = append(s.MonsterRecords, entry[start:start+persist.MonsterSaveSize])
	}

	return nil
}

// spanBlock reports the end of a block of n bytes starting at off.
func spanBlock(entry []byte, off, n int) (int, error) {
	if off < 0 || n < 0 || off+n > len(entry) {
		return 0, fmt.Errorf("block of %d bytes at %d runs past the stream's %d: %w",
			n, off, len(entry), persist.ErrShortRecord)
	}

	return off + n, nil
}

// readKillCounts reads MonsterKillCounts over its fixed array.
func readKillCounts(block []byte) []int32 {
	counts := make([]int32, 0, persist.MaxMonsters)

	for i := range persist.MaxMonsters {
		counts = append(counts, int32(binary.BigEndian.Uint32(block[i*4:])))
	}

	return counts
}

// readTail decodes every fixed-size block from the stream's back.
func (s *GameSpan) readTail(entry []byte) error {
	walk := &tail{entry: entry, end: len(entry)}

	words, err := walk.back(5) // AutomapActive, AutoMapScale (loadsave.cpp:2925-2926)
	if err != nil {
		return err
	}

	s.AutomapActive = words[0] != 0
	s.AutoMapScale = int32(binary.BigEndian.Uint32(words[1:]))

	stock, err := walk.back(persist.SmithPremiumDiablo * persist.SaveItemSize(s.Mode))
	if err != nil {
		return fmt.Errorf("gamesave: premium stock: %w", err)
	}

	s.PremiumItems = splitPremiumRecords(stock, persist.SaveItemSize(s.Mode))

	counters, err := walk.back(8) // PremiumItemCount, PremiumItemLevel (:2918-2919)
	if err != nil {
		return err
	}

	s.PremiumCount = int32(binary.BigEndian.Uint32(counters[:4]))
	s.PremiumLevel = int32(binary.BigEndian.Uint32(counters[4:]))

	return s.readGrids(walk)
}

// splitPremiumRecords cuts the stock block into one record image per smith slot.
func splitPremiumRecords(stock []byte, size int) [][]byte {
	records := make([][]byte, 0, persist.SmithPremiumDiablo)

	for start := 0; start+size <= len(stock); start += size {
		records = append(records, stock[start:start+size])
	}

	return records
}

// readGrids walks back over the dungeon and common grids
// (loadsave.cpp:2869-2911), keeping the four it needs, then over the unique
// flags and the dropped-items block.
func (s *GameSpan) readGrids(walk *tail) error {
	cell := gridCells()

	if err := s.readDungeonGrids(walk, cell); err != nil {
		return err
	}

	if err := s.readCommonGrids(walk, cell); err != nil {
		return err
	}

	flags, err := walk.back(persist.UniqueItemFlagSlots)
	if err != nil {
		return fmt.Errorf("gamesave: unique flags: %w", err)
	}

	s.UniqueFlags = make([]bool, persist.UniqueItemFlagSlots)

	for i := range s.UniqueFlags {
		s.UniqueFlags[i] = flags[i] != 0
	}

	return s.readDroppedItems(walk)
}

// readDungeonGrids walks back over dMissile, AutomapView, dPreLight, dLight,
// dObject, dCorpse and dMonster (loadsave.cpp:2885-2911), keeping the grids the
// session restores (AutomapView, dPreLight, dLight, dObject) and dMonster.
func (s *GameSpan) readDungeonGrids(walk *tail, cell int) error {
	if _, err := walk.back(cell); err != nil {
		return fmt.Errorf("gamesave: dMissile (loadsave.cpp:2907-2911): %w", err)
	}

	automap, err := walk.back(persist.AutomapWidth * persist.AutomapHeight)
	if err != nil {
		return fmt.Errorf("gamesave: AutomapView (DMAXX*DMAXY): %w", err)
	}

	s.AutomapView = copyCells(automap)

	preLight, err := walk.back(cell)
	if err != nil {
		return fmt.Errorf("gamesave: dPreLight: %w", err)
	}

	s.PreLights = copyCells(preLight)

	light, err := walk.back(cell)
	if err != nil {
		return fmt.Errorf("gamesave: dLight: %w", err)
	}

	s.DLight = copyCells(light)

	objects, err := walk.back(cell)
	if err != nil {
		return fmt.Errorf("gamesave: dObject: %w", err)
	}

	s.ObjectCells = copyCells(objects)

	if _, err := walk.back(cell); err != nil { // dCorpse
		return fmt.Errorf("gamesave: dCorpse: %w", err)
	}

	return s.readMonsterCells(walk, cell)
}

// readMonsterCells reads the dMonster grid: a big-endian INT32 per cell
// (loadsave.cpp:2886-2888), sign kept — a dead-but-announced monster is a
// negative cell upstream (monster.cpp:5045-5050).
func (s *GameSpan) readMonsterCells(walk *tail, cell int) error {
	block, err := walk.back(cell * 4)
	if err != nil {
		return fmt.Errorf("gamesave: dMonster: %w", err)
	}

	s.MonsterCells = make([]int32, 0, cell)

	for i := 0; i+4 <= len(block); i += 4 {
		s.MonsterCells = append(s.MonsterCells, int32(binary.BigEndian.Uint32(block[i:])))
	}

	return nil
}

// readCommonGrids walks back over dItem, dPlayer, dFlags and the COMMON dLight
// the stream saves a second time (loadsave.cpp:2871-2884; the other dLight is
// inside the dungeon block above), keeping the two it needs.
func (s *GameSpan) readCommonGrids(walk *tail, cell int) error {
	items, err := walk.back(cell)
	if err != nil {
		return fmt.Errorf("gamesave: dItem: %w", err)
	}

	s.ItemCells = copyCells(items)

	if _, err := walk.back(cell); err != nil { // dPlayer
		return fmt.Errorf("gamesave: dPlayer: %w", err)
	}

	flags, err := walk.back(cell)
	if err != nil {
		return fmt.Errorf("gamesave: dFlags: %w", err)
	}

	s.Flags = copyCells(flags)

	if _, err := walk.back(cell); err != nil { // dLight
		return fmt.Errorf("gamesave: dLight: %w", err)
	}

	return nil
}

// readDroppedItems reads the block the cursor now points at: the
// ActiveItems/AvailableItems tables then the item records
// (loadsave.cpp:1838-1852). The record count is the header's own ActiveItems,
// which is what the writer encoded.
func (s *GameSpan) readDroppedItems(walk *tail) error {
	count := int(s.Header.ActiveItems)
	size := persist.SaveItemSize(s.Mode)

	start := walk.end - 2*persist.MaxItems - count*size

	block, err := walk.back(walk.end - start)
	if err != nil {
		return fmt.Errorf("gamesave: dropped items: %w", err)
	}

	decoded, err := persist.DecodeDroppedItems(block, size)
	if err != nil {
		return fmt.Errorf("gamesave: dropped items: %w", err)
	}

	if decoded.ActiveCount != count {
		return fmt.Errorf("gamesave: dropped items decoded %d records, want the header's %d: %w",
			decoded.ActiveCount, count, persist.ErrShortRecord)
	}

	s.DroppedItems = decoded

	return nil
}

// gridCells is the level grid's cell count, MAXDUNX*MAXDUNY.
func gridCells() int { return persist.DungeonWidth * persist.DungeonHeight }

// copyCells copies a byte grid.
func copyCells(block []byte) []uint8 {
	out := make([]uint8, len(block))
	copy(out, block)

	return out
}
