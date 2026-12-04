package persist_test

import (
	"bytes"
	"os"
	"strconv"
	"strings"
	"testing"

	"github.com/bmcszk/devilutionGo/internal/engine"
	"github.com/bmcszk/devilutionGo/internal/game/entities"
	"github.com/bmcszk/devilutionGo/internal/persist"
)

// referenceItemsPath is the census of the reference archive's player block, its
// hero pack, the quests, the dropped items and the header counters (produced once
// offline through this project's own readers; the values below are READ from it,
// never literals in the test body).
const referenceItemsPath = "../testdata/demo/demo_0.reference_items.tsv"

// decodedBlock holds one reference player-block decode.
type decodedBlock struct {
	player entities.Player
	words  persist.PlayerBlockWords
}

// referenceRow is one row of the census TSV.
type referenceRow struct {
	kind   string
	block  string
	field  string
	values []string
}

// referenceStream is the reference game stream as the decoder walk sees it: one
// section per offset, so the monster block can be decoded without a second
// parser.
type referenceStream struct {
	Header   persist.GameHeader
	Monsters [][]byte
}

// TestDecodePlayerBlockRoundTripsTheComposedBlock pins the decoder as the exact
// inverse of ComposePlayerBlock: a block composed from a scripted hero decodes
// back into an image that composes to the same bytes, and the fields the entity
// carries come back at their own values.
func TestDecodePlayerBlockRoundTripsTheComposedBlock(t *testing.T) {
	// given a hero carrying every field the block writes
	player := scriptedBlockPlayer()
	env := persist.PlayerBlockEnv{AnimWidth: 128, BaseToBlock: 5, NextExperience: 2000, Difficulty: 1}
	words := scriptedBlockWords()
	block := persist.ComposePlayerBlockWithWords(player, env, words)

	// when it is decoded and composed again
	decoded, gotWords, err := persist.DecodePlayerBlock(block, persist.GameMode{})
	if err != nil {
		t.Fatalf("DecodePlayerBlock: %v", err)
	}

	again := persist.ComposePlayerBlockWithWords(decoded, env, gotWords)

	// then the image survives the round trip byte for byte
	if !bytes.Equal(block, again) {
		t.Fatalf("round trip changed the block: first differing byte at %d",
			firstDifference(block, again))
	}

	// and the entity's own words are the scripted hero's
	for _, check := range []struct {
		name string
		got  int
		want int
	}{
		{"Mode", int(decoded.Mode), int(player.Mode)},
		{"Gold", decoded.Gold, player.Gold},
		{"Level", int(decoded.Level), int(player.Level)},
		{"PlrLevel", int(decoded.PlrLevel), int(player.PlrLevel)},
		{"Experience", int(decoded.Experience), int(player.Experience)},
		{"NumInv", decoded.NumInv, player.NumInv},
		{"Strength", decoded.Strength, player.Strength},
		{"Dexterity", decoded.Dexterity, player.Dexterity},
		{"HitPoints", decoded.HitPoints, player.HitPoints},
		{"MaxMana", decoded.MaxMana, player.MaxMana},
		{"IMinDam", decoded.IMinDam, player.IMinDam},
		{"IAC", decoded.IAC, player.IAC},
		{"Position.Tile.X", decoded.Position.Tile.X, player.Position.Tile.X},
		{"Direction", int(decoded.Direction), int(player.Direction)},
		{"LightID", decoded.LightID, player.LightID},
		{"RSpell", int(decoded.RSpell), int(player.RSpell)},
		{"InvBody[4].Seed", int(decoded.InvBody[4].Seed), int(player.InvBody[4].Seed)},
		{"HoldItem.IDidx", int(decoded.HoldItem.IDidx), int(player.HoldItem.IDidx)},
		{"DungMsgs", int(decoded.DungMsgs), int(player.DungMsgs)},
		{"TownWarps", int(decoded.TownWarps), int(player.TownWarps)},
	} {
		if check.got != check.want {
			t.Fatalf("%s = %d, want %d", check.name, check.got, check.want)
		}
	}

	// and the words the entity cannot hold are the block's own
	if gotWords != words {
		t.Fatalf("decoded words = %+v, want %+v", gotWords, words)
	}
}

// TestDecodePlayerBlockRejectsShortRecords pins the length guard: a block one
// byte short is not a block, and the decoder says so instead of reading zeros.
func TestDecodePlayerBlockRejectsShortRecords(t *testing.T) {
	// given a block trimmed by one byte
	block := persist.ComposePlayerBlock(entities.Player{}, persist.PlayerBlockEnv{})

	// when it is decoded
	_, _, err := persist.DecodePlayerBlock(block[:len(block)-1], persist.GameMode{})

	// then the short record is reported
	if err == nil {
		t.Fatal("a short player block decoded without an error")
	}
}

// TestDecodeReferencePlayerBlockCarriesTheCensusValues is the slice's oracle: the
// reference archive's own player block, decoded through DecodePlayerBlock, must
// yield every load-state word the census recorded — read from the committed TSV
// at runtime, never typed as a literal here.
func TestDecodeReferencePlayerBlockCarriesTheCensusValues(t *testing.T) {
	// given the reference archive's game entry and its player block
	entry, err := persist.ReadArchiveEntry(referenceStore(t), persist.GameEntryName)
	if err != nil {
		t.Fatalf("read reference game entry: %v", err)
	}

	block := referencePlayerBlock(t, entry)

	// when the block is decoded
	blocked := decodeReferenceBlock(t, block)

	// then every census scalar is the block's own value
	rows := readReferenceItems(t)
	assertCensusScalars(t, blocked.player, rows)
	assertCensusGrid(t, blocked.player, rows)
	assertCensusItems(t, blocked.player, block, rows)

	// and the block's dungeon level is the save's own currlevel — the hero
	// stands where the header says it is — while the character level is the
	// other word family (loadsave.cpp:1268 plrlevel, :1377 _pLevel)
	assertPlrLevelIsTheSaveLevel(t, entry, blocked)
}

// TestDecodeReferenceMonsterBlockCarriesTheCensusMonsters is the monster half's
// oracle: the 88 records the reference game stream carries decode, every one of
// them with a non-zero rndItemSeed — a fresh spawn writes zero, so a decode that
// returned blank monsters fails here.
func TestDecodeReferenceMonsterBlockCarriesTheCensusMonsters(t *testing.T) {
	// given the reference game stream's monster block
	stream := referenceGameStream(t)

	// when every record is decoded
	monsters := decodeReferenceMonsters(t, stream)

	// then the header's own count came back
	if want := int(stream.Header.ActiveMonsters); len(monsters) != want {
		t.Fatalf("decoded %d monsters, want the header's %d", len(monsters), want)
	}

	// and not one of them is the blank a fresh spawn writes
	for i, monster := range monsters {
		if monster.RndItemSeed == 0 {
			t.Fatalf("monster %d decoded with a zero rndItemSeed", i)
		}
	}
}

// TestDecodeMonsterSaveRoundTripsTheRecord pins the monster decoder as the
// inverse of MonsterRecord.Encode, derived words included.
func TestDecodeMonsterSaveRoundTripsTheRecord(t *testing.T) {
	// given a monster record with every field the format writes
	record := scriptedMonsterRecord()
	derived := persist.MonsterDerived{Level: 7, Experience: 1234, ToHit: 40, ToHitSpecial: 30}
	image := record.Encode(derived, persist.MonsterWalking{})

	// when it is decoded
	monster, gotDerived, err := persist.DecodeMonsterSave(image)
	if err != nil {
		t.Fatalf("DecodeMonsterSave: %v", err)
	}

	// then the record's own words are back
	if gotDerived != derived {
		t.Fatalf("derived = %+v, want %+v", gotDerived, derived)
	}

	for _, check := range []struct {
		name string
		got  int
		want int
	}{
		{"LevelType", int(monster.LevelType), int(record.LevelType)},
		{"Mode", int(monster.Mode), int(record.Mode)},
		{"Goal", int(monster.Goal), int(record.Goal)},
		{"Tile.X", monster.Position.Tile.X, int(record.TileX)},
		{"Direction", int(monster.Direction), int(record.Direction)},
		{"HitPoints", monster.HitPoints, int(record.HitPoints)},
		{"MaxHitPoints", monster.MaxHitPoints, int(record.MaxHitPoints)},
		{"RndItemSeed", int(monster.RndItemSeed), int(record.RndItemSeed)},
		{"AiSeed", int(monster.AiSeed), int(record.AiSeed)},
		{"UniqueType", int(monster.UniqueType), int(record.UniqueType)},
		{"CorpseID", int(monster.CorpseID), int(record.CorpseID)},
		{"TalkMsg", int(monster.TalkMsg), int(record.TalkMsg)},
		{"Resistance", int(monster.Resistance), int(record.Resistance)},
		{"CurrentFrame", int(monster.AnimInfo.CurrentFrame), int(record.CurrentFrame)},
	} {
		if check.got != check.want {
			t.Fatalf("%s = %d, want %d", check.name, check.got, check.want)
		}
	}

	// and re-encoding the decoded monster reproduces the image
	again := persist.MonsterRecordFromEntities(monster).Encode(gotDerived, persist.MonsterWalking{})
	if !bytes.Equal(again, image) {
		t.Fatalf("re-encoded monster differs at byte %d", firstDifference(image, again))
	}
}

// TestDecodeMonsterSaveRejectsShortRecords pins the three-bytes-short case: the
// record's tail cannot be read, so the decoder refuses it.
func TestDecodeMonsterSaveRejectsShortRecords(t *testing.T) {
	// given a record trimmed by three bytes
	image := persist.MonsterRecord{}.Encode(persist.MonsterDerived{}, persist.MonsterWalking{})

	// when it is decoded
	_, _, err := persist.DecodeMonsterSave(image[:len(image)-3])

	// then the short record is reported
	if err == nil {
		t.Fatal("a three-bytes-short monster record decoded without an error")
	}
}

// assertPlrLevelIsTheSaveLevel pins the two level words apart: plrlevel is the
// save header's currlevel (loadsave.cpp:1268, :2783-2787), and a decoder that
// reads either word into both slots fails here or on the character-level census
// row, never silently.
func assertPlrLevelIsTheSaveLevel(t *testing.T, entry []byte, blocked decodedBlock) {
	t.Helper()

	header, _, err := persist.DecodeGameHeader(entry)
	if err != nil {
		t.Fatalf("DecodeGameHeader: %v", err)
	}

	if blocked.player.PlrLevel != uint8(header.CurrLevel) {
		t.Fatalf("plrlevel = %d, want the header's currlevel %d",
			blocked.player.PlrLevel, header.CurrLevel)
	}
}

// assertCensusScalars compares every scalar census row of the game block: each
// compared field names the decoded word it reads, so the table below is the
// test's whole expectation.
func assertCensusScalars(t *testing.T, player entities.Player, rows []referenceRow) {
	t.Helper()

	decoded := censusScalarWords(player)

	for _, row := range censusScalars(rows) {
		if decoded[row.field] != row.scalar(t) {
			t.Fatalf("%s = %d, want the census's %d", row.field, decoded[row.field], row.scalar(t))
		}
	}
}

// censusScalarWords is the decoded half of the scalar table: the load-state words
// this slice owns, by their census key.
func censusScalarWords(player entities.Player) map[string]int {
	return map[string]int{
		"_pGold":       player.Gold,
		"Level":        int(player.Level),
		"_pExperience": int(player.Experience),
		"_pNumInv":     player.NumInv,
		"_pIMinDam":    player.IMinDam,
		"_pIMaxDam":    player.IMaxDam,
		"_pIAC":        player.IAC,
	}
}

// isCensusScalar reports a game-block player row that carries one value.
func isCensusScalar(row referenceRow) bool {
	if row.kind != "player" || row.block != "game" || len(row.values) != 1 {
		return false
	}

	return !strings.Contains(row.values[0], ",")
}

// censusScalars selects the game block's scalar player rows.
func censusScalars(rows []referenceRow) []referenceRow {
	var scalars []referenceRow

	for _, row := range rows {
		if !isCensusScalar(row) {
			continue
		}

		scalars = append(scalars, row)
	}

	return scalars
}

// assertCensusGrid compares the inventory grid cell for cell.
func assertCensusGrid(t *testing.T, player entities.Player, rows []referenceRow) {
	t.Helper()

	for _, row := range rows {
		if row.kind == "player" && row.block == "game" && row.field == "InvGrid" {
			assertGridCells(t, player.InvGrid[:], row.columns())
		}
	}
}

// assertGridCells compares one decoded grid against the census's cells.
func assertGridCells(t *testing.T, grid []int8, columns []string) {
	t.Helper()

	if len(columns) != len(grid) {
		t.Fatalf("census InvGrid has %d cells, want %d", len(columns), len(grid))
	}

	for i, column := range columns {
		cell, err := strconv.Atoi(column)
		if err != nil {
			t.Fatalf("InvGrid cell %d: %v", i, err)
		}

		if int(grid[i]) != int(int8(cell)) {
			t.Fatalf("InvGrid[%d] = %d, want the census's %d", i, grid[i], int8(cell))
		}
	}
}

// assertCensusItems compares the nine items the game block carries: the slots,
// the identities, the five words the census recorded per row, and the record
// image itself.
//
// The census's IDidx column is the ON-DISK index (a mapping id, loadsave.cpp:1165-1176
// remaps it per mode), while the decoded entity carries the current table's row.
// The two are compared through the production encoder instead of by eye: the
// re-encoded record must be the block's own bytes, index word included.
func assertCensusItems(t *testing.T, player entities.Player, block []byte, rows []referenceRow) {
	t.Helper()

	named := 0

	for _, row := range rows {
		if row.kind != "player" || row.block != "game" {
			continue
		}

		item, ok := itemSlot(player, row.field, row.slot(t))
		if !ok {
			continue
		}

		named++

		assertItemRow(t, row, item)
		assertItemImage(t, block, row, item)
	}

	// Every item row the census records is one slot of the decoded hero: the
	// census's own count, read from the TSV rather than typed here.
	if want := len(censusItemRows(rows)); named != want {
		t.Fatalf("the census's item rows covered %d items, want %d", named, want)
	}
}

// assertItemRow compares one census item row against the decoded item.
func assertItemRow(t *testing.T, row referenceRow, item entities.Item) {
	t.Helper()

	columns := row.columns()
	if len(columns) < 8 {
		t.Fatalf("item row %v has %d columns, want 8", row, len(columns))
	}

	for _, check := range []struct {
		name string
		got  int
		at   int
	}{
		{"_iSeed", int(item.Seed), 2},
		{"_iCreateInfo", int(item.CreateInfo), 3},
		{"_itype", int(item.Itype), 4},
		{"_iMagical", int(item.Magical), 5},
		{"_iDurability", item.Durability, 6},
		{"_iMaxDur", item.MaxDur, 7},
	} {
		want, err := strconv.Atoi(columns[check.at])
		if err != nil {
			t.Fatalf("%s column %q: %v", check.name, columns[check.at], err)
		}

		if check.got != want {
			t.Fatalf("%s %s = %d, want the census's %d", row.field, check.name, check.got, want)
		}
	}
}

// assertItemImage pins the identity half: the census records the ON-DISK mapping
// id (loadsave.cpp:1165-1176), so the row's IDidx column is compared against the
// block's own index word — the bytes, not the decoder's opinion of them.
func assertItemImage(t *testing.T, block []byte, row referenceRow, item entities.Item) {
	t.Helper()

	start := itemRecordOffset(row.field, row.slot(t))
	size := persist.SaveItemSize(spawnSingle())

	if start+size > len(block) {
		t.Fatalf("%s slot %d lies past the block", row.field, row.slot(t))
	}

	// The index word is the record's second-to-last field (loadsave.cpp:1237-1260:
	// .. _iStatFlag, idx, dwBuff).
	indexOff := start + size - 8

	want, err := strconv.Atoi(row.columns()[1])
	if err != nil {
		t.Fatalf("%s slot %d IDidx: %v", row.field, row.slot(t), err)
	}

	if got := int32(persist.ReadLE32(block, indexOff)); got != int32(want) {
		t.Fatalf("%s slot %d stored index word = %d, want the census's %d", row.field, row.slot(t), got, want)
	}

	// And the decoded entity re-encodes that word, so the round trip is closed.
	encoded := persist.ItemSaveFromEntities(item).Encode(spawnSingle())
	if got := int32(persist.ReadLE32(encoded, size-8)); got != int32(want) {
		t.Fatalf("%s slot %d re-encoded index word = %d, want the census's %d", row.field, row.slot(t), got, want)
	}
}

// itemRecordOffset is the walk offset of one item array's slot
// (loadsave.cpp:1468-1498): the seven body slots, then the forty inventory
// slots, then the count and the grid, then the eight belt slots, then the
// cursor item.
func itemRecordOffset(field string, slot int) int {
	size := persist.SaveItemSize(persist.GameMode{})

	switch field {
	case "InvList":
		return itemBlockOff + (entities.NumInvLoc+slot)*size
	case "SpdList":
		return spdBlockOff + slot*size
	case "HoldItem":
		return holdItemOff
	default:
		return itemBlockOff + slot*size
	}
}

// censusItemRows selects the census rows that describe one inventory slot of
// the game block (the pack block's rows describe the 1266-byte hero entry, a
// different record).
func censusItemRows(rows []referenceRow) []referenceRow {
	var items []referenceRow

	for _, row := range rows {
		if row.block != "game" {
			continue
		}

		switch row.field {
		case "InvBody", "InvList", "SpdList", "HoldItem":
			items = append(items, row)
		default:
		}
	}

	return items
}

// itemSlot returns the decoded item a census row names.
func itemSlot(player entities.Player, field string, slot int) (entities.Item, bool) {
	switch field {
	case "InvBody":
		return player.InvBody[slot], true
	case "InvList":
		return player.InvList[slot], true
	case "SpdList":
		return player.SpdList[slot], true
	case "HoldItem":
		return player.HoldItem, true
	default:
		return entities.Item{}, false
	}
}

// referencePlayerBlock slices SavePlayer's image out of the game entry: the
// header, then one (seed, type) pair per level, then the block
// (loadsave.cpp:2765-2816).
func referencePlayerBlock(t *testing.T, entry []byte) []byte {
	t.Helper()

	start := persist.GameHeaderSize + persist.LevelsDiablo*8
	if start+persist.SavePlayerSize > len(entry) {
		t.Fatalf("game entry is %d bytes, too short for the player block at %d", len(entry), start)
	}

	return entry[start : start+persist.SavePlayerSize]
}

// decodeReferenceBlock decodes the reference block in the archive's own mode.
func decodeReferenceBlock(t *testing.T, block []byte) decodedBlock {
	t.Helper()

	player, words, err := persist.DecodePlayerBlock(block, spawnSingle())
	if err != nil {
		t.Fatalf("DecodePlayerBlock: %v", err)
	}

	return decodedBlock{player: player, words: words}
}

// columns returns the row's value columns: a comma-joined value column (InvGrid)
// is split into its cells, everything else stays one column per field.
func (r referenceRow) columns() []string {
	columns := make([]string, 0, len(r.values))

	for _, column := range r.values {
		columns = append(columns, strings.Split(column, ",")...)
	}

	return columns
}

// slot parses the row's slot column.
func (r referenceRow) slot(t *testing.T) int {
	t.Helper()

	slot, err := strconv.Atoi(r.columns()[0])
	if err != nil {
		t.Fatalf("row %v slot: %v", r, err)
	}

	return slot
}

// scalar parses the row's single value column.
func (r referenceRow) scalar(t *testing.T) int {
	t.Helper()

	value, err := strconv.Atoi(r.columns()[0])
	if err != nil {
		t.Fatalf("row %v value: %v", r, err)
	}

	return value
}

// readReferenceItems parses the census TSV.
func readReferenceItems(t *testing.T) []referenceRow {
	t.Helper()

	body, err := os.ReadFile(referenceItemsPath)
	if err != nil {
		t.Fatalf("read the committed census: %v", err)
	}

	rows := make([]referenceRow, 0, len(strings.Split(string(body), "\n")))

	for _, line := range strings.Split(string(body), "\n") {
		row, ok := censusRow(t, line)
		if ok {
			rows = append(rows, row)
		}
	}

	if len(rows) == 0 {
		t.Fatal("the committed census is empty")
	}

	return rows
}

// censusRow parses one census line; ok=false for a blank or comment line.
func censusRow(t *testing.T, line string) (referenceRow, bool) {
	t.Helper()

	if line == "" || strings.HasPrefix(line, "#") {
		return referenceRow{}, false
	}

	columns := strings.Split(line, "\t")
	if len(columns) < 3 {
		t.Fatalf("census row %q has %d columns", line, len(columns))
	}

	return referenceRow{kind: columns[0], block: columns[1], field: columns[2], values: columns[3:]}, true
}

// scriptedBlockPlayer is a hero carrying every field the block writes.
func scriptedBlockPlayer() entities.Player {
	var player entities.Player

	scriptedIdentity(&player)
	scriptedVitals(&player)
	scriptedSpells(&player)
	scriptedFlags(&player)
	scriptedInventory(&player)

	return player
}

// scriptedIdentity fills the hero's identity, position and animation half.
func scriptedIdentity(player *entities.Player) {
	player.Name = [entities.PlayerNameLength]byte{'A', 'r', 'i', 'a', 'n'}
	player.Class = 0
	player.Level = 2
	// The dungeon level is its own word (loadsave.cpp:1270): it differs from the
	// character level here on purpose, so a writer that puts one into both slots
	// cannot round-trip.
	player.PlrLevel = 1
	player.Experience = 2299
	player.Gold = 226
	player.NumInv = 1
	player.Mode = entities.Mode(1)
	player.Active = true
	player.DestAction = 5
	player.DestParam1 = 11
	player.Position = entities.ActorPosition{
		Tile: enginePoint(49, 63), Future: enginePoint(50, 63), Last: enginePoint(48, 63),
		Old: enginePoint(47, 63), Temp: enginePoint(49, 64),
	}
	player.Walkpath[0] = 3
	player.Direction = 4
	player.AnimInfo.NumberOfFrames = 10
	player.AnimInfo.CurrentFrame = 3
	player.AnimInfo.TicksPerFrame = 4
	player.AnimInfo.TickCounterOfCurrentFrame = 2
	player.AnimationFrameCounts = [9]int8{10, 8, 16, 16, 1, 1, 1, 1, 1}
}

// scriptedVitals fills the attributes and the ten item words.
func scriptedVitals(player *entities.Player) {
	player.Strength = 20
	player.BaseStr = 30
	player.Dexterity = 25
	player.BaseDex = 20
	player.Vitality = 18
	player.BaseVit = 18
	player.HitPoints = 300
	player.MaxHP = 300
	player.HPBase = 300
	player.MaxHPBase = 300
	player.Mana = 40
	player.MaxMana = 40
	player.ManaBase = 40
	player.MaxManaBase = 40
	player.IMinDam = 2
	player.IMaxDam = 6
	player.IAC = 3
	player.IFlags = 4
	player.ISpells = 1 << 2
	player.IGetHit = 1
	player.IEnAc = 1
	player.IFMinDam = 1
	player.IFMaxDam = 2
	player.ILMinDam = 1
	player.ILMaxDam = 2
}

// scriptedSpells fills the spell and hotkey block.
func scriptedSpells(player *entities.Player) {
	player.LightRad = 10
	player.LightID = 1
	player.ExecutedSpell = entities.SpellCastInfo{SpellID: 3, SpellType: 1, SpellFrom: -1, SpellLevel: 2}
	player.InventorySpell = 2
	player.RSpell = 4
	player.SBkSpell = 5
	player.SplLvl[3] = 1
	player.MemSpells = 1 << 3
	player.AblSpells = 1 << 5
	player.ScrlSpells = 1 << 7
	player.SpellFlags = 1
	player.SplHotKey[0] = 3
	player.SplTHotKey[0] = 1
	player.SplHotKey[1] = 4
	player.SplTHotKey[1] = 2
	player.SplHotKey[2] = 5
	player.SplTHotKey[2] = 1
	player.SplHotKey[3] = 6
	player.SplTHotKey[3] = 2
}

// scriptedFlags fills the flag, resist and tail block.
func scriptedFlags(player *entities.Player) {
	player.BlockFlag = true
	player.Invincible = true
	player.LvlChanging = true
	player.ArmorClass = 5
	player.MagResist = 1
	player.FireResist = 2
	player.LghtResist = 3
	player.InfraFlag = true
	player.TempDirection = 1
	player.LvlVisited[1] = true
	player.LvlVisited[2] = true
	player.SLvlVisited[3] = true
	player.OilType = 1
	player.TownWarps = 1
	player.DungMsgs = 3
	player.LvlLoad = 1
	player.ManaShield = true
	player.DungMsgs2 = 4
	player.OriginalCathedral = true
	player.DiabloKillLevel = 2
	player.Reflections = 3
	player.DamAcFlags = 1
}

// scriptedInventory fills the grid and the four item arrays.
func scriptedInventory(player *entities.Player) {
	player.InvGrid[0] = -2
	player.InvGrid[1] = -2
	player.InvBody[4] = entities.Item{Seed: 2010246970, IDidx: 1, Itype: 1, Durability: 23, MaxDur: 24}
	player.InvList[0] = entities.Item{Seed: 3636341, IDidx: 0, Itype: 11, Ivalue: 226}
	player.SpdList[0] = entities.Item{Seed: 1693426627, IDidx: 24, Itype: -1}
	player.HoldItem = entities.Item{Seed: 431895297, IDidx: 2, Itype: 5, Durability: 15, MaxDur: 16}
}

// scriptedBlockWords is a loaded block's derived words.
func scriptedBlockWords() persist.PlayerBlockWords {
	return persist.PlayerBlockWords{
		AFNum: 9, SFNum: 12, AnimWidth: 128, AnimWidth2: 32,
		NWidth: 96, WWidth: 96, AWidth: 96, SWidth: 96, HWidth: 96, DWidth: 96, BWidth: 96,
		BaseToBlock: 5, NextExperience: 2000, Difficulty: 1,
	}
}

// scriptedMonsterRecord is one monster record with every written field set.
func scriptedMonsterRecord() persist.MonsterRecord {
	return persist.MonsterRecord{
		LevelType: 1, Mode: 3, Goal: 4, GoalVar1: 5, GoalVar2: 6, GoalVar3: 7, PathCount: 2,
		TileX: 10, TileY: 20, FutureX: 10, FutureY: 20, OldX: 9, OldY: 20,
		Direction: 3, Enemy: 1, EnemyPosX: 10, EnemyPosY: 21,
		TicksPerFrame: 1, TickCounter: 0, NumberOfFrames: 8, CurrentFrame: 3,
		IsInvalid: 1, Var1: 2, Var2: 3, Var3: 4, TempX: 10, TempY: 20,
		MaxHitPoints: 40, HitPoints: 30, AI: 1, Intelligence: 2, Flags: 3, ActiveForTicks: 4,
		LastX: 8, LastY: 20, RndItemSeed: 12345, AiSeed: 67890,
		UniqueType: 2, UniqTrans: 1, CorpseID: 4, WhoHit: 5,
		MinDamage: 1, MaxDamage: 4, MinDamageSpecial: 2, MaxDamageSpecial: 6,
		ArmorClass: 8, Resistance: 12, TalkMsg: 33, Leader: 1, LeaderRelation: 2, PackSize: 3,
		LightID: 7,
	}
}

// enginePoint builds one tile coordinate pair.
func enginePoint(x, y int) engine.Point {
	return engine.Point{X: x, Y: y}
}

// firstDifference reports the first byte two images disagree on, or -1.
func firstDifference(a, b []byte) int {
	for i := range min(len(a), len(b)) {
		if a[i] != b[i] {
			return i
		}
	}

	if len(a) != len(b) {
		return min(len(a), len(b))
	}

	return -1
}

// referenceGameStream walks the reference game entry's fixed sections up to and
// including the monster records (loadsave.cpp:2765-2850).
func referenceGameStream(t *testing.T) referenceStream {
	t.Helper()

	entry, err := persist.ReadArchiveEntry(referenceStore(t), persist.GameEntryName)
	if err != nil {
		t.Fatalf("read reference game entry: %v", err)
	}

	header, _, err := persist.DecodeGameHeader(entry)
	if err != nil {
		t.Fatalf("DecodeGameHeader: %v", err)
	}

	off := persist.GameHeaderSize + persist.LevelsDiablo*8 + persist.SavePlayerSize +
		persist.QuestsDiablo*persist.QuestSaveSize(persist.GameMode{Spawn: true}) +
		persist.MaxPortals*24 + persist.MaxMonsters*4 + persist.MaxMonsters*4

	count := int(header.ActiveMonsters)

	if off+count*persist.MonsterSaveSize > len(entry) {
		t.Fatalf("game entry is %d bytes, monster block at %d with %d records overruns it",
			len(entry), off, count)
	}

	stream := referenceStream{Header: header}

	for i := range count {
		start := off + i*persist.MonsterSaveSize
		stream.Monsters = append(stream.Monsters, entry[start:start+persist.MonsterSaveSize])
	}

	return stream
}

// decodeReferenceMonsters decodes every record of the stream's monster block.
func decodeReferenceMonsters(t *testing.T, stream referenceStream) []entities.Monster {
	t.Helper()

	monsters := make([]entities.Monster, 0, len(stream.Monsters))

	for _, record := range stream.Monsters {
		monster, _, err := persist.DecodeMonsterSave(record)
		if err != nil {
			t.Fatalf("DecodeMonsterSave: %v", err)
		}

		monsters = append(monsters, monster)
	}

	return monsters
}
