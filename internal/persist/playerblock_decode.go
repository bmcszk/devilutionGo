package persist

import (
	"fmt"

	"github.com/bmcszk/devilutionGo/internal/game/entities"
)

// savePlayerCoreTail is the number of the four walking offsets the core block
// writes as zero for a standing hero (loadsave.cpp:1280-1296).
const savePlayerCoreTail = 4

// PlayerBlockWords carries the words SavePlayer's block writes that
// entities.Player does not hold: the two action-frame counts, the seven
// per-animation width words and the block's own sprite width pair. They are
// derived at load time by SetPlrAnims/CalculateSpriteTileCenterX upstream
// (player.cpp:5945-5990, :1802), so the entity has no home for them and the
// loaded path must carry them verbatim: a block written without them compares
// unequal on exactly those words.
//
// The BaseToBlock word is here for the same reason — the block writes it
// (loadsave.cpp:1367) and the entity does not keep it; the caller passes it back
// through PlayerBlockEnv when it re-composes the block.
type PlayerBlockWords struct {
	// AFNum is _pAFNum: the frame of the current animation that lands the hit
	// (player.cpp:779-796).
	AFNum int32
	// SFNum is _pSFNum, the shield-block frame (player.cpp:1802).
	SFNum int32
	// AnimWidth and AnimWidth2 are the block's _pAnimWidth and _pAnimWidth2
	// (loadsave.cpp:1305-1306): the standing animation's sprite width, then
	// CalculateSpriteTileCenterX's half-tile offset. Zero means "the
	// vanilla-compatible 96/16 pair", which is what an unsaved hero writes.
	AnimWidth, AnimWidth2 int32
	// NWidth, WWidth, AWidth, SWidth, HWidth, DWidth and BWidth are the seven
	// per-animation width words (loadsave.cpp:1431-1466).
	NWidth, WWidth, AWidth, SWidth, HWidth, DWidth, BWidth int32
	// BaseToBlock is _pBaseToBlk, the class's unarmed block chance
	// (loadsave.cpp:1367).
	BaseToBlock int32
	// NextExperience is _pNextExper as the block carries it (loadsave.cpp:1382):
	// upstream writes the level ladder's threshold for backwards compatibility,
	// so a block read back must write the SAME word — recomputing it from the
	// level would drop a word the save actually holds.
	NextExperience uint32
	// Difficulty is sgGameInitInfo.nDifficulty as the block carries it
	// (loadsave.cpp:1501). It is an environment value, not hero state, so it
	// lives here rather than on the entity.
	Difficulty uint32
	// PlrLevel is plrlevel, the DUNGEON level the hero stands on
	// (loadsave.cpp:1268). It is NOT the character level: upstream writes
	// _pLevel, getCharacterLevel(), into a different word (:1377), and the
	// reference save carries 1 here against 2 there. Writing one word into both
	// slots compares unequal on exactly the other slot, so this one is kept
	// apart from entities.Player.Level.
	PlrLevel uint32
}

// DecodePlayerBlock is the exact inverse of ComposePlayerBlock: it reads
// SavePlayer's 21680-byte image (loadsave.cpp:1257-1504) and reproduces every
// field entities.Player carries plus every PlayerBlockWords word.
//
// The mode is required because the item records' index field is written through
// the Diablo and spawn remaps (loadsave.cpp:1165-1176): a decoder that assumed
// one table would hand back an index the exporter remaps again.
//
// Recorded deviation: an item whose saved index is IDI_GOLD (0) reads back as
// IDI_GOLD with its stored __itype, because loadsave.cpp:1165-1176 maps IDI_NONE
// onto that pair and the image cannot tell the two apart.
func DecodePlayerBlock(buf []byte, mode GameMode) (entities.Player, PlayerBlockWords, error) {
	if len(buf) != SavePlayerSize {
		return entities.Player{}, PlayerBlockWords{}, fmt.Errorf(
			"persist: player block is %d bytes, want %d: %w", len(buf), SavePlayerSize, ErrShortRecord)
	}

	in := recordReader{buf: buf}

	var player entities.Player

	var words PlayerBlockWords

	decodePlayerCore(&in, &player, &words)
	decodePlayerAnim(&in, &player, &words)
	decodePlayerSpells(&in, &player)
	decodePlayerFlags(&in, &player)
	decodePlayerStats(&in, &player, &words)
	decodePlayerProgress(&in, &player, &words)
	decodePlayerMisc(&in, &player)
	decodePlayerVisited(&in, &player)
	decodePlayerAnimationCounts(&in, &player, &words)

	if err := decodePlayerItems(&in, &player, mode); err != nil {
		return entities.Player{}, PlayerBlockWords{}, err
	}

	decodePlayerItemWords(&in, &player)
	decodePlayerTail(&in, &player, &words)

	if in.err != nil {
		return entities.Player{}, PlayerBlockWords{}, in.err
	}

	return player, words, nil
}

// DecodeItemSave is the inverse of ItemSave.Encode: it reads one SaveItem record
// (loadsave.cpp:1164-1260) and undoes the index remap the encoder applied for
// the mode.
//
// Recorded deviation: the encoder maps IDI_NONE onto IDI_GOLD with
// ItemType::None (loadsave.cpp:1165-1176) and the image cannot recover which of
// the two it was, so a decoded gold record carries IDidx 0.
func DecodeItemSave(buf []byte, mode GameMode) (ItemSave, error) {
	if len(buf) != SaveItemSize(mode) {
		return ItemSave{}, fmt.Errorf("persist: item record is %d bytes, want %d: %w",
			len(buf), SaveItemSize(mode), ErrShortRecord)
	}

	in := recordReader{buf: buf}

	var save ItemSave

	decodeItemHead(&in, &save)
	in.skip(1) // Alignment after Loc/Class
	decodeItemStats(&in, &save)
	decodeItemTail(&in, &save)
	save.IDIdx = savedItemIdxToEntity(readI32(&in), mode)
	in.skip(4) // DwBuff
	// Hellfire's _iDamAcFlags is absent from a Diablo record.

	if in.err != nil {
		return ItemSave{}, in.err
	}

	return save, nil
}

// readI32 reads one little-endian int32 (WriteLE<int32_t>).
func readI32(in *recordReader) int32 { return int32(in.le32()) }

// readFlag reads one byte as a bool the format writes as 0/1.
func readFlag(in *recordReader) bool { return in.u8() != 0 }

// decodePlayerCore reads the mode, walk path, destination and position block
// (loadsave.cpp:1259-1296).
func decodePlayerCore(in *recordReader, player *entities.Player, words *PlayerBlockWords) {
	player.Mode = entities.Mode(readI32(in))

	for i := range savePlayerWalkPath {
		player.Walkpath[i] = int8(in.u8())
	}

	player.Active = readFlag(in)
	in.skip(2) // Alignment

	player.DestAction = int8(readI32(in))
	player.DestParam1 = int(readI32(in))
	player.DestParam2 = int(readI32(in))
	player.DestParam3 = int(readI32(in))
	player.DestParam4 = int(readI32(in))
	words.PlrLevel = in.le32()
	player.Position.Tile.X = int(readI32(in))
	player.Position.Tile.Y = int(readI32(in))
	player.Position.Future.X = int(readI32(in))
	player.Position.Future.Y = int(readI32(in))
	// The target pair is the walk's destination, a play-state word
	// (player.cpp:427-428). The destination machine owns it; the block writes
	// it back from the future tile until that slice lands.
	in.skip(4)
	in.skip(4)
	player.Position.Last.X = int(readI32(in))
	player.Position.Last.Y = int(readI32(in))
	player.Position.Old.X = int(readI32(in))
	player.Position.Old.Y = int(readI32(in))

	for range savePlayerCoreTail {
		in.skip(4) // the four walking offsets, standing for a saved hero
	}
}

// decodePlayerAnim reads the direction, frame counts and the two derived widths
// (loadsave.cpp:1297-1330).
func decodePlayerAnim(in *recordReader, player *entities.Player, words *PlayerBlockWords) {
	player.Direction = uint8(readI32(in))
	in.skip(4) // Unused
	player.AnimationFrameCounts[0] = int8(in.le32())
	in.skip(4) // Skip pointer _pAnimData
	player.AnimInfo.TicksPerFrame = int8(readI32(in) + 1)
	player.AnimInfo.TickCounterOfCurrentFrame = int8(readI32(in))
	player.AnimInfo.NumberOfFrames = int8(readI32(in))
	player.AnimInfo.CurrentFrame = int8(readI32(in) - 1)

	words.AnimWidth = readI32(in)
	words.AnimWidth2 = readI32(in)
	in.skip(4) // Skip _peflag
	player.LightID = int(readI32(in))
	in.skip(4) // _pvid, a constant 1 upstream
}

// decodePlayerSpells reads the spell block (loadsave.cpp:1332-1352).
func decodePlayerSpells(in *recordReader, player *entities.Player) {
	player.ExecutedSpell.SpellID = readI32(in)
	player.ExecutedSpell.SpellType = in.u8()
	player.ExecutedSpell.SpellFrom = int8(in.u8())
	in.skip(2) // Alignment
	player.InventorySpell = readI32(in)
	in.skip(1) // Skip _pTSplType
	in.skip(3) // Alignment
	player.RSpell = readI32(in)
	player.RSplType = in.u8()
	in.skip(3) // Alignment
	player.SBkSpell = readI32(in)
	in.skip(1) // Skip _pSBkSplType

	for i := range savePlayerSpellLevels {
		player.SplLvl[i] = in.u8()
	}

	in.skip(7) // Alignment
	player.MemSpells = in.le64()
	player.AblSpells = in.le64()
	player.ScrlSpells = in.le64()
	player.SpellFlags = in.u8()
	in.skip(3) // Alignment

	for i := range savePlayerHotkeys {
		player.SplHotKey[i] = readI32(in)
	}

	for i := range savePlayerHotkeys {
		player.SplTHotKey[i] = in.u8()
	}
}

// decodePlayerFlags reads the six flag words and the name block
// (loadsave.cpp:1353-1362).
func decodePlayerFlags(in *recordReader, player *entities.Player) {
	in.skip(4) // _pwtype, derived from the weapon row
	player.BlockFlag = readFlag(in)
	player.Invincible = readFlag(in)
	player.LightRad = int8(in.u8())
	player.LvlChanging = readFlag(in)
	copy(player.Name[:], in.bytes(entities.PlayerNameLength))
	player.Class = in.u8()
	in.skip(3) // Alignment
}

// decodePlayerStats reads the attribute and vitals block (loadsave.cpp:1363-1391).
func decodePlayerStats(in *recordReader, player *entities.Player, words *PlayerBlockWords) {
	for _, field := range []*int{
		&player.Strength, &player.BaseStr, &player.Magic, &player.BaseMag,
		&player.Dexterity, &player.BaseDex, &player.Vitality, &player.BaseVit,
		&player.StatPts, &player.DamageMod,
	} {
		*field = int(readI32(in))
	}

	words.BaseToBlock = readI32(in)

	for _, field := range []*int{
		&player.HPBase, &player.MaxHPBase, &player.HitPoints, &player.MaxHP,
	} {
		*field = int(readI32(in))
	}

	in.skip(4) // Skip _pHPPer
	player.ManaBase = int(readI32(in))
	player.MaxManaBase = int(readI32(in))
	player.Mana = int(readI32(in))
	player.MaxMana = int(readI32(in))
	in.skip(4) // Skip _pManaPer
}

// decodePlayerProgress reads the level, experience and gold block
// (loadsave.cpp:1394-1400).
func decodePlayerProgress(in *recordReader, player *entities.Player, words *PlayerBlockWords) {
	player.Level = in.u8()
	in.skip(1) // Skip _pMaxLevel — uninitialised upstream
	in.skip(2) // Alignment
	player.Experience = in.le32()
	in.skip(4) // Skip _pMaxExp
	words.NextExperience = in.le32()
	player.ArmorClass = int8(in.u8())
	player.MagResist = int8(in.u8())
	player.FireResist = int8(in.u8())
	player.LghtResist = int8(in.u8())
	player.Gold = int(readI32(in))
	player.InfraFlag = in.le32() != 0
}

// decodePlayerMisc reads the temp position, the executed spell's level and the
// two skipped offsets (loadsave.cpp:1402-1419).
func decodePlayerMisc(in *recordReader, player *entities.Player) {
	player.Position.Temp.X = int(readI32(in))
	player.Position.Temp.Y = int(readI32(in))
	player.TempDirection = uint8(readI32(in))
	player.ExecutedSpell.SpellLevel = int(readI32(in))
	in.skip(4) // skip _pVar5
	in.skip(4) // offset2.deltaX
	in.skip(4) // offset2.deltaY
	in.skip(4) // Skip _pVar8
}

// decodePlayerVisited reads the two level-visited arrays (loadsave.cpp:1420-1428).
func decodePlayerVisited(in *recordReader, player *entities.Player) {
	for i := range savePlayerLevels {
		player.LvlVisited[i] = readFlag(in)
	}

	for i := range savePlayerLevels {
		player.SLvlVisited[i] = readFlag(in)
	}

	in.skip(2) // Alignment
}

// decodePlayerAnimationCounts reads the per-animation frame table
// (loadsave.cpp:1430-1466).
func decodePlayerAnimationCounts(in *recordReader, player *entities.Player, words *PlayerBlockWords) {
	in.skip(4)             // Skip _pGFXLoad
	decodePointerBlock(in) // Skip pointers _pNAnim
	player.AnimationFrameCounts[0] = int8(readI32(in))
	words.NWidth = readI32(in)
	decodePointerBlock(in) // Skip pointers _pWAnim
	player.AnimationFrameCounts[1] = int8(readI32(in))
	words.WWidth = readI32(in)
	decodePointerBlock(in) // Skip pointers _pAAnim
	player.AnimationFrameCounts[2] = int8(readI32(in))
	words.AWidth = readI32(in)
	words.AFNum = readI32(in)
	decodePointerBlock(in) // Skip pointers _pLAnim
	decodePointerBlock(in) // Skip pointers _pFAnim
	decodePointerBlock(in) // Skip pointers _pTAnim
	player.AnimationFrameCounts[3] = int8(readI32(in))
	words.SWidth = readI32(in)
	words.SFNum = readI32(in)
	decodePointerBlock(in) // Skip pointers _pHAnim
	player.AnimationFrameCounts[4] = int8(readI32(in))
	words.HWidth = readI32(in)
	decodePointerBlock(in) // Skip pointers _pDAnim
	player.AnimationFrameCounts[5] = int8(readI32(in))
	words.DWidth = readI32(in)
	decodePointerBlock(in) // Skip pointers _pBAnim
	player.AnimationFrameCounts[6] = int8(readI32(in))
	words.BWidth = readI32(in)
}

// decodePointerBlock skips one eight-pointer block (loadsave.cpp:1431-1465).
func decodePointerBlock(in *recordReader) {
	in.skip(savePlayerPointerArray)
}

// decodePlayerItems reads the seven body slots, the forty inventory slots, the
// count, the grid, the eight belt slots and the cursor item
// (loadsave.cpp:1468-1498).
func decodePlayerItems(in *recordReader, player *entities.Player, mode GameMode) error {
	if err := decodeItemSlots(in, player.InvBody[:], mode); err != nil {
		return err
	}

	if err := decodeItemSlots(in, player.InvList[:], mode); err != nil {
		return err
	}

	player.NumInv = int(readI32(in))

	for i := range player.InvGrid {
		player.InvGrid[i] = int8(in.u8())
	}

	if err := decodeItemSlots(in, player.SpdList[:], mode); err != nil {
		return err
	}

	item, err := DecodeItemSave(in.take(SaveItemSize(mode)), mode)
	if err != nil {
		return err
	}

	player.HoldItem = itemFromSave(item)

	return nil
}

// decodeItemSlots reads one SaveItem record per slot.
func decodeItemSlots(in *recordReader, slots []entities.Item, mode GameMode) error {
	for i := range slots {
		item, err := DecodeItemSave(in.take(SaveItemSize(mode)), mode)
		if err != nil {
			return err
		}

		slots[i] = itemFromSave(item)
	}

	return nil
}

// decodePlayerItemWords reads the ten derived item words (loadsave.cpp:1499-1519).
func decodePlayerItemWords(in *recordReader, player *entities.Player) {
	for _, field := range []*int{
		&player.IMinDam, &player.IMaxDam, &player.IAC, &player.IBonusDam,
		&player.IBonusToHit, &player.IBonusAC, &player.IBonusDamMod,
	} {
		*field = int(readI32(in))
	}

	in.skip(4) // Alignment
	player.ISpells = in.le64()
	player.IFlags = in.le32()
	player.IGetHit = int(readI32(in))
	in.skip(1) // _pISplLvlAdd
	in.skip(1) // Skip _pISplCost
	in.skip(2) // Alignment
	in.skip(4) // _pISplDur
	player.IEnAc = int(readI32(in))
	player.IFMinDam = int(readI32(in))
	player.IFMaxDam = int(readI32(in))
	player.ILMinDam = int(readI32(in))
	player.ILMaxDam = int(readI32(in))
	player.OilType = int8(readI32(in))
}

// decodePlayerTail reads the flags and difficulty tail (loadsave.cpp:1501-1504).
func decodePlayerTail(in *recordReader, player *entities.Player, words *PlayerBlockWords) {
	player.TownWarps = in.u8()
	player.DungMsgs = in.u8()
	player.LvlLoad = in.u8()
	player.DungMsgs2 = in.u8()
	player.ManaShield = readFlag(in)
	player.OriginalCathedral = readFlag(in)
	in.skip(2) // Available bytes
	player.Reflections = in.le16()
	in.skip(14) // Available bytes
	player.DiabloKillLevel = uint8(in.le32())
	words.Difficulty = in.le32()
	player.DamAcFlags = uint8(in.le32())
	in.skip(savePlayerTrailing)
}

// savedItemIdxToEntity inverts SaveItemEnv.remappedIdx: the spawn table, then
// the Diablo table, back to the entity's current-table index
// (loadsave.cpp:1165-1176).
func savedItemIdxToEntity(idx int32, mode GameMode) int32 {
	if mode.Spawn && idx < itemIndexNumDefaultItems {
		idx = int32(RemapItemIdxFromSpawn(int16(idx)))
	}

	if !mode.Hellfire && idx < itemIndexNumDefaultItems {
		idx = int32(RemapItemIdxFromDiablo(int16(idx)))
	}

	return idx
}

// decodeItemHead reads seed through IName (loadsave.cpp:1176-1201).
func decodeItemHead(in *recordReader, save *ItemSave) {
	save.Seed = in.le32()
	save.CreateInfo = int16(in.le16())
	in.skip(2) // Alignment
	save.Type = readI32(in)
	save.PosX = readI32(in)
	save.PosY = readI32(in)
	save.AnimFlag = in.le32()
	in.skip(4) // _iAnimData pointer
	save.NumFrames = readI32(in)
	save.CurFrame = readI32(in) - 1
	in.skip(4) // _iAnimWidth, a derived constant
	in.skip(4) // _iAnimWidth2, a derived constant
	in.skip(4) // _delFlag, unused since 1.02
	save.Selection = in.u8()
	in.skip(3) // Alignment
	save.PostDraw = in.le32()
	save.Identified = in.le32()
	save.Magical = int8(in.u8())
	copy(save.Name[:], in.bytes(SaveItemNameLength))
	copy(save.IName[:], in.bytes(SaveItemNameLength))
	save.Loc = int8(in.u8())
	save.Class = in.u8()
}

// decodeItemStats reads curs through PLLight (loadsave.cpp:1202-1236).
func decodeItemStats(in *recordReader, save *ItemSave) {
	save.Curs = readI32(in)
	save.Value = readI32(in)
	save.IValue = readI32(in)
	save.MinDam = readI32(in)
	save.MaxDam = readI32(in)
	save.AC = readI32(in)
	save.Flags = in.le32()
	save.MiscID = readI32(in)
	save.Spell = readI32(in)
	save.Charges = readI32(in)
	save.MaxCharges = readI32(in)
	save.Durability = readI32(in)
	save.MaxDur = readI32(in)
	// The ten _iPL* words (loadsave.cpp:1218-1233).
	for _, field := range []*int32{
		&save.PLDam, &save.PLToHit, &save.PLAC, &save.PLStr, &save.PLMag,
		&save.PLDex, &save.PLVit, &save.PLFR, &save.PLLR, &save.PLMR,
	} {
		*field = readI32(in)
	}

	save.PLMana = readI32(in)
	save.PLHP = readI32(in)
	save.PLDamMod = readI32(in)
	save.PLGetHit = readI32(in)
	save.PLLight = readI32(in)
}

// decodeItemTail reads splLvlAdd through the stat flags
// (loadsave.cpp:1237-1260).
func decodeItemTail(in *recordReader, save *ItemSave) {
	save.SplLvlAdd = int8(in.u8())
	save.Request = int8(in.u8())
	in.skip(2) // Alignment
	save.UniqueItem = readI32(in)
	save.FMinDam = readI32(in)
	save.FMaxDam = readI32(in)
	save.LMinDam = readI32(in)
	save.LMaxDam = readI32(in)
	save.PLEnAc = readI32(in)
	save.PrePower = int8(in.u8())
	save.SufPower = int8(in.u8())
	in.skip(2) // Alignment
	save.VAdd1 = readI32(in)
	save.VMult1 = readI32(in)
	save.VAdd2 = readI32(in)
	save.VMult2 = readI32(in)
	save.MinStr = int8(in.u8())
	save.MinMag = in.u8()
	save.MinDex = int8(in.u8())
	in.skip(1) // Alignment
	save.StatFlag = in.le32()
}

// itemFromSave projects a SaveItem record onto the live entity — the inverse of
// ItemSaveFromEntities for every field the entity holds. The narrowing widths are
// the entity's own (int8/uint8/int16/int); a record whose value does not fit
// truncates exactly as the struct does.
func itemFromSave(save ItemSave) entities.Item {
	var item entities.Item

	item.Seed = save.Seed
	item.CreateInfo = uint16(save.CreateInfo)
	item.Itype = int8(save.Type)
	copy(item.Name[:], save.Name[:])
	copy(item.IName[:], save.IName[:])

	itemFromSaveHead(&item, save)
	itemFromSaveStats(&item, save)
	itemFromSaveTail(&item, save)

	return item
}

// itemFromSaveHead writes the identity and placement half of the entity, the
// three records' head block (loadsave.cpp:1176-1201).
func itemFromSaveHead(item *entities.Item, save ItemSave) {
	item.AnimFlag = save.AnimFlag != 0
	item.AnimInfo.NumberOfFrames = int8(save.NumFrames)
	item.AnimInfo.CurrentFrame = int8(save.CurFrame)
	item.Position.X = int(save.PosX)
	item.Position.Y = int(save.PosY)
	item.SelectionRegion = save.Selection
	item.PostDraw = save.PostDraw != 0
	item.Identified = save.Identified != 0
	item.Magical = uint8(save.Magical)
	item.Loc = save.Loc
	item.Class = save.Class
}

// itemFromSaveStats writes the stat block (loadsave.cpp:1202-1236). The three
// width groups are the entity's own, so the narrowing happens once per group.
func itemFromSaveStats(item *entities.Item, save ItemSave) {
	item.Flags = save.Flags
	item.Spell = save.Spell
	item.MiscId = int8(save.MiscID)

	for _, wide := range []struct {
		to   *int
		from int32
	}{
		{&item.Value, save.Value},
		{&item.Ivalue, save.IValue},
		{&item.Charges, save.Charges},
		{&item.MaxCharges, save.MaxCharges},
		{&item.Durability, save.Durability},
		{&item.MaxDur, save.MaxDur},
	} {
		*wide.to = int(wide.from)
	}

	for _, byteWide := range []struct {
		to   *uint8
		from int32
	}{
		{&item.Curs, save.Curs},
		{&item.MinDam, save.MinDam},
		{&item.MaxDam, save.MaxDam},
	} {
		*byteWide.to = uint8(byteWide.from)
	}

	for _, wordWide := range []struct {
		to   *int16
		from int32
	}{
		{&item.AC, save.AC},
		{&item.PLDam, save.PLDam},
		{&item.PLToHit, save.PLToHit},
		{&item.PLAC, save.PLAC},
		{&item.PLStr, save.PLStr},
		{&item.PLMag, save.PLMag},
		{&item.PLDex, save.PLDex},
		{&item.PLVit, save.PLVit},
		{&item.PLFR, save.PLFR},
		{&item.PLLR, save.PLLR},
		{&item.PLMR, save.PLMR},
		{&item.PLMana, save.PLMana},
		{&item.PLHP, save.PLHP},
		{&item.PLDamMod, save.PLDamMod},
		{&item.PLGetHit, save.PLGetHit},
		{&item.PLLight, save.PLLight},
	} {
		*wordWide.to = int16(wordWide.from)
	}
}

// itemFromSaveTail writes the trailing block (loadsave.cpp:1237-1260).
func itemFromSaveTail(item *entities.Item, save ItemSave) {
	item.SplLvlAdd = save.SplLvlAdd
	item.Request = save.Request != 0
	item.Uid = int(save.UniqueItem)
	item.FMinDam = int16(save.FMinDam)
	item.FMaxDam = int16(save.FMaxDam)
	item.LMinDam = int16(save.LMinDam)
	item.LMaxDam = int16(save.LMaxDam)
	item.PLEnAc = int16(save.PLEnAc)
	item.PrePower = save.PrePower
	item.SufPower = save.SufPower
	item.VAdd1 = int(save.VAdd1)
	item.VMult1 = int(save.VMult1)
	item.VAdd2 = int(save.VAdd2)
	item.VMult2 = int(save.VMult2)
	item.MinStr = save.MinStr
	item.MinMag = save.MinMag
	item.MinDex = save.MinDex
	item.StatFlag = save.StatFlag != 0
	item.IDidx = int16(save.IDIdx)
	item.Buff = save.DwBuff
	item.DamAcFlags = uint8(save.DamAcFlags)
}
