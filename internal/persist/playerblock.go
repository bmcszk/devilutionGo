package persist

import (
	"github.com/bmcszk/devilutionGo/internal/game/entities"
)

// SavePlayer block constants.
const (
	// SavePlayerSize is the byte length of SavePlayer's image for a Diablo game
	// (loadsave.cpp:1257-1504, the player.txt memory-map walk): 21502 bytes of
	// fields plus the 17-level visited arrays. It is NOT PlayerPackSize — the
	// 1266-byte PlayerPack is the HERO ENTRY, a different record.
	SavePlayerSize = 21680
	// savePlayerWalkPath is PlayerWalkPathSizeForSaveGame (loadsave.cpp:1259).
	savePlayerWalkPath = 25
	// savePlayerSpellLevels is the _pSplLvl array the block writes: the whole
	// 64-slot array (player.h's _pSplLvl[MAX_SPELLS]), NOT the 37 the hero pack
	// keeps for compatibility.
	savePlayerSpellLevels = 64
	// savePlayerPointerArray is one skipped animation pointer block: eight
	// uint32 pointers (`file.Skip<uint32_t>(8)`, loadsave.cpp:1431-1465).
	savePlayerPointerArray = 32
	// savePlayerHotkeys is the four hotkey pairs the body writes; the rest ride
	// SaveHotkeys (loadsave.cpp:1338-1345).
	savePlayerHotkeys = 4
	// savePlayerAnimWidth is the _pAnimWidth the block writes for vanilla
	// compatibility. CalculateSpriteTileCenterX(96) is (96-64)/2.
	savePlayerAnimWidth = 96
	// savePlayerVid is the `_pvid` upstream writes as a constant 1.
	savePlayerVid = 1
	// savePlayerLevels is giNumberOfLevels without Hellfire, the size of the two
	// visited arrays in a Diablo game.
	savePlayerLevels = LevelsDiablo
	// savePlayerTrailing is the 20-byte tail after pDamAcFlags (:1502).
	savePlayerTrailing = 20
)

// PlayerBlockEnv carries the inputs SavePlayer reads that are not the player
// itself: the difficulty word and the two animation-derived widths.
type PlayerBlockEnv struct {
	// AnimWidth is player.getSpriteWidth(): the sprite width of the standing
	// animation (loadsave.cpp:1305). Zero writes the vanilla-compatible 96.
	AnimWidth int
	// BaseToBlock is player.getBaseToBlock() (:1367).
	BaseToBlock int
	// NextExperience is player.getNextExperienceThreshold() (:1382).
	NextExperience uint32
	// Difficulty is sgGameInitInfo.nDifficulty (:1501).
	Difficulty uint32
	// Mode is the game mode the block's item records are encoded in (gbIsSpawn /
	// gbIsHellfire gate SaveItem's index remaps and its record width,
	// loadsave.cpp:1165-1176, :2114-2115). The zero value is retail Diablo, which
	// is what an unsaved hero writes.
	Mode GameMode
}

// ComposePlayerBlock writes SavePlayer's own image: the block SaveGameData
// places right after the level-seed loop (loadsave.cpp:2816). Every field cites
// the line that writes it; the Skips are upstream's alignment and pointer
// placeholders and carry no state.
//
// This is the block the compared `game` stream carries, and the reason the
// exporter writes it instead of the 1266-byte hero pack: the two records hold
// different fields, and the item block below (InvBody/InvList/InvGrid/SpdList/
// HoldItem) is the half the hero entry CANNOT carry — PackItem drops an item
// whose _itype is None (pack.cpp:118), so a loaded hero's block and its pack
// disagree by exactly those slots (the S0 census measures five items in the pack
// against nine in the stream).
func ComposePlayerBlock(player entities.Player, env PlayerBlockEnv) []byte {
	return ComposePlayerBlockWithWords(player, env, PlayerBlockWords{})
}

// ComposePlayerBlockWithWords is ComposePlayerBlock over the words a loaded block
// carries that the entity cannot: the two action-frame counts, the seven
// per-animation widths and the block's sprite width pair (PlayerBlockWords). A
// session that never loaded a block passes the zero value and writes the
// vanilla-compatible image ComposePlayerBlock always wrote.
func ComposePlayerBlockWithWords(player entities.Player, env PlayerBlockEnv, words PlayerBlockWords) []byte {
	var out recordWriter

	writePlayerCore(&out, player, words)
	writePlayerAnim(&out, player, env, words)
	writePlayerSpells(&out, player)
	writePlayerFlags(&out, player)
	writePlayerStats(&out, player, env)
	writePlayerProgress(&out, player, env)
	writePlayerMisc(&out, player)
	writePlayerVisited(&out, player)
	writePlayerAnimationCounts(&out, player, words)
	writePlayerItems(&out, player, env.Mode)
	writePlayerItemWords(&out, player)
	writePlayerTail(&out, player, env)

	return out.buf
}

// ComposePlayerBlockFrom is ComposePlayerBlock over a player and the derived
// words read off the session: the level ladder's next threshold and the standing
// animation's sprite width.
func ComposePlayerBlockFrom(player entities.Player, ladder func(level int) uint32, animWidth int,
	difficulty uint32,
) []byte {
	env := PlayerBlockEnv{
		AnimWidth: animWidth, NextExperience: ladder(int(player.Level)), Difficulty: difficulty,
	}

	return ComposePlayerBlock(player, env)
}

// writePlayerCore is the head block (loadsave.cpp:1259-1296): the mode, the walk
// path, the destination words and the five position pairs. The `level` word is
// plrlevel (:1268), the dungeon level — words.PlrLevel, not the character level
// (:1377 writes that one into its own slot).
func writePlayerCore(out *recordWriter, player entities.Player, words PlayerBlockWords) {
	out.i32(int32(player.Mode))
	for i := range savePlayerWalkPath {
		out.u8(uint8(player.Walkpath[i]))
	}

	if player.Active {
		out.u8(1)
	} else {
		out.u8(0)
	}

	out.zeroes(2) // Alignment
	out.i32(int32(player.DestAction))
	out.i32(int32(player.DestParam1))
	out.i32(int32(player.DestParam2))
	out.i32(int32(player.DestParam3))
	out.i32(int32(player.DestParam4))
	out.u32(words.PlrLevel)
	out.i32(int32(player.Position.Tile.X))
	out.i32(int32(player.Position.Tile.Y))
	out.i32(int32(player.Position.Future.X))
	out.i32(int32(player.Position.Future.Y))
	// The target pair is GetTargetPosition()'s; a hero with no path targets its
	// own future tile (player.cpp).
	out.i32(int32(player.Position.Future.X))
	out.i32(int32(player.Position.Future.Y))
	out.i32(int32(player.Position.Last.X))
	out.i32(int32(player.Position.Last.Y))
	out.i32(int32(player.Position.Old.X))
	out.i32(int32(player.Position.Old.Y))
	// The four walking offsets are zero for a standing hero (:1280-1296).
	out.i32(0)
	out.i32(0)
	out.i32(0)
	out.i32(0)
}

// writePlayerAnim is the animation half (loadsave.cpp:1297-1330): the direction,
// the graphic, the four animation words and the two derived widths.
func writePlayerAnim(out *recordWriter, player entities.Player, env PlayerBlockEnv, words PlayerBlockWords) {
	out.i32(int32(player.Direction))
	out.zeroes(4) // Unused
	out.u32(uint32(player.AnimationFrameCounts[0]))
	out.zeroes(4) // Skip pointer _pAnimData
	out.i32(int32(max(int(player.AnimInfo.TicksPerFrame)-1, 0)))
	out.i32(int32(player.AnimInfo.TickCounterOfCurrentFrame))
	out.i32(int32(player.AnimInfo.NumberOfFrames))
	out.i32(int32(player.AnimInfo.CurrentFrame) + 1)

	width := env.AnimWidth
	if width == 0 {
		width = int(words.AnimWidth)
	}

	if width == 0 {
		width = savePlayerAnimWidth
	}

	out.i32(int32(width))

	width2 := int(words.AnimWidth2)
	if width2 == 0 {
		width2 = (width - 64) / 2
	}

	out.i32(int32(width2))
	out.zeroes(4) // Skip _peflag
	out.i32(int32(player.LightID))
	out.i32(savePlayerVid)
}

// writePlayerSpells is the spell block (loadsave.cpp:1332-1352): the queued, the
// inventory and the two book spells, the 37 vanilla spell levels, the three
// bitmasks, the flags and the four hotkey pairs.
func writePlayerSpells(out *recordWriter, player entities.Player) {
	out.i32(player.ExecutedSpell.SpellID)
	out.u8(player.ExecutedSpell.SpellType)
	out.u8(uint8(player.ExecutedSpell.SpellFrom))
	out.zeroes(2) // Alignment
	out.i32(player.InventorySpell)
	out.zeroes(1) // Skip _pTSplType
	out.zeroes(3) // Alignment
	out.i32(player.RSpell)
	out.u8(player.RSplType)
	out.zeroes(3) // Alignment
	out.i32(player.SBkSpell)
	out.zeroes(1) // Skip _pSBkSplType

	for i := range savePlayerSpellLevels {
		out.u8(player.SplLvl[i])
	}

	out.zeroes(7) // Alignment
	out.le64(player.MemSpells)
	out.le64(player.AblSpells)
	out.le64(player.ScrlSpells)
	out.u8(player.SpellFlags)
	out.zeroes(3) // Alignment

	for i := range savePlayerHotkeys {
		out.i32(player.SplHotKey[i])
	}

	for i := range savePlayerHotkeys {
		out.u8(player.SplTHotKey[i])
	}
}

// writePlayerFlags is the six flag words and the name block
// (loadsave.cpp:1353-1362).
func writePlayerFlags(out *recordWriter, player entities.Player) {
	out.i32(0) // _pwtype: UsesRangedWeapon, derived from the weapon row
	out.u8(boolByte(player.BlockFlag))
	out.u8(boolByte(player.Invincible))
	out.u8(uint8(player.LightRad))
	out.u8(boolByte(player.LvlChanging))
	out.bytes(player.Name[:])
	out.u8(uint8(player.Class))
	out.zeroes(3) // Alignment
}

// writePlayerStats is the attribute and vitals block (loadsave.cpp:1363-1391).
func writePlayerStats(out *recordWriter, player entities.Player, env PlayerBlockEnv) {
	for _, value := range []int{
		player.Strength, player.BaseStr, player.Magic, player.BaseMag,
		player.Dexterity, player.BaseDex, player.Vitality, player.BaseVit,
		player.StatPts, player.DamageMod, env.BaseToBlock,
		player.HPBase, player.MaxHPBase, player.HitPoints, player.MaxHP,
	} {
		out.i32(int32(value))
	}

	out.zeroes(4) // Skip _pHPPer
	out.i32(int32(player.ManaBase))
	out.i32(int32(player.MaxManaBase))
	out.i32(int32(player.Mana))
	out.i32(int32(player.MaxMana))
	out.zeroes(4) // Skip _pManaPer
}

// writePlayerProgress is the level, experience and gold block
// (loadsave.cpp:1394-1400).
func writePlayerProgress(out *recordWriter, player entities.Player, env PlayerBlockEnv) {
	out.u8(player.Level)
	out.zeroes(1) // Skip _pMaxLevel — uninitialised upstream, deliberately absent
	out.zeroes(2) // Alignment
	out.u32(player.Experience)
	out.zeroes(4) // Skip _pMaxExp
	out.u32(env.NextExperience)
	out.u8(uint8(player.ArmorClass))
	out.u8(uint8(player.MagResist))
	out.u8(uint8(player.FireResist))
	out.u8(uint8(player.LghtResist))
	out.i32(int32(player.Gold))
	out.u32(boolWord(player.InfraFlag))
}

// writePlayerMisc is the temp position, the spell levels and the two offsets
// (loadsave.cpp:1402-1419).
func writePlayerMisc(out *recordWriter, player entities.Player) {
	out.i32(int32(player.Position.Temp.X))
	out.i32(int32(player.Position.Temp.Y))
	out.i32(int32(player.TempDirection))
	out.i32(int32(player.ExecutedSpell.SpellLevel))
	out.zeroes(4) // skip _pVar5
	out.i32(0)    // offset2.deltaX
	out.i32(0)    // offset2.deltaY
	out.zeroes(4) // Skip _pVar8
}

// writePlayerVisited is the two level-visited arrays (loadsave.cpp:1420-1428).
func writePlayerVisited(out *recordWriter, player entities.Player) {
	for i := range savePlayerLevels {
		out.u8(boolByte(player.LvlVisited[i]))
	}

	for i := range savePlayerLevels {
		out.u8(boolByte(player.SLvlVisited[i]))
	}

	out.zeroes(2) // Alignment
}

// writePlayerAnimationCounts is the per-animation frame table
// (loadsave.cpp:1430-1466): each animation writes its frame count and skips the
// width word and the pointer block.
func writePlayerAnimationCounts(out *recordWriter, player entities.Player, words PlayerBlockWords) {
	out.zeroes(4)                      // Skip _pGFXLoad
	out.zeroes(savePlayerPointerArray) // Skip pointers _pNAnim
	out.i32(int32(player.AnimationFrameCounts[0]))
	out.i32(words.NWidth)
	out.zeroes(savePlayerPointerArray) // Skip pointers _pWAnim
	out.i32(int32(player.AnimationFrameCounts[1]))
	out.i32(words.WWidth)
	out.zeroes(savePlayerPointerArray) // Skip pointers _pAAnim
	out.i32(int32(player.AnimationFrameCounts[2]))
	out.i32(words.AWidth)
	out.i32(words.AFNum)
	out.zeroes(savePlayerPointerArray) // Skip pointers _pLAnim
	out.zeroes(savePlayerPointerArray) // Skip pointers _pFAnim
	out.zeroes(savePlayerPointerArray) // Skip pointers _pTAnim
	out.i32(int32(player.AnimationFrameCounts[3]))
	out.i32(words.SWidth)
	out.i32(words.SFNum)
	out.zeroes(savePlayerPointerArray) // Skip pointers _pHAnim
	out.i32(int32(player.AnimationFrameCounts[4]))
	out.i32(words.HWidth)
	out.zeroes(savePlayerPointerArray) // Skip pointers _pDAnim
	out.i32(int32(player.AnimationFrameCounts[5]))
	out.i32(words.DWidth)
	out.zeroes(savePlayerPointerArray) // Skip pointers _pBAnim
	out.i32(int32(player.AnimationFrameCounts[6]))
	out.i32(words.BWidth)
}

// writePlayerItems is the item block (loadsave.cpp:1468-1498): the seven body
// slots, the forty inventory slots, the count, the grid, the eight belt slots
// and the cursor item.
func writePlayerItems(out *recordWriter, player entities.Player, mode GameMode) {
	for i := range player.InvBody {
		out.bytes(ItemSaveFromEntities(player.InvBody[i]).Encode(mode))
	}

	for i := range player.InvList {
		out.bytes(ItemSaveFromEntities(player.InvList[i]).Encode(mode))
	}

	out.i32(int32(player.NumInv))

	for i := range player.InvGrid {
		out.u8(uint8(player.InvGrid[i]))
	}

	for i := range player.SpdList {
		out.bytes(ItemSaveFromEntities(player.SpdList[i]).Encode(mode))
	}

	out.bytes(ItemSaveFromEntities(player.HoldItem).Encode(mode))
}

// writePlayerItemWords is the ten derived item words (loadsave.cpp:1499-1519).
func writePlayerItemWords(out *recordWriter, player entities.Player) {
	for _, value := range []int{
		player.IMinDam, player.IMaxDam, player.IAC, player.IBonusDam,
		player.IBonusToHit, player.IBonusAC, player.IBonusDamMod,
	} {
		out.i32(int32(value))
	}

	out.zeroes(4) // Alignment
	out.le64(player.ISpells)
	out.i32(int32(player.IFlags))
	out.i32(int32(player.IGetHit))
	out.u8(0)     // _pISplLvlAdd
	out.zeroes(1) // Skip _pISplCost
	out.zeroes(2) // Alignment
	out.zeroes(4) // _pISplDur
	out.i32(int32(player.IEnAc))
	out.i32(int32(player.IFMinDam))
	out.i32(int32(player.IFMaxDam))
	out.i32(int32(player.ILMinDam))
	out.i32(int32(player.ILMaxDam))
	out.i32(int32(player.OilType))
}

// writePlayerTail is the flags and difficulty tail (loadsave.cpp:1520-1504).
func writePlayerTail(out *recordWriter, player entities.Player, env PlayerBlockEnv) {
	out.u8(player.TownWarps)
	out.u8(player.DungMsgs)
	out.u8(player.LvlLoad)
	out.u8(player.DungMsgs2)
	out.u8(boolByte(player.ManaShield))
	out.u8(boolByte(player.OriginalCathedral))
	out.zeroes(2) // Available bytes
	out.le16(player.Reflections)
	out.zeroes(14) // Available bytes
	out.u32(uint32(player.DiabloKillLevel))
	out.u32(env.Difficulty)
	out.u32(uint32(player.DamAcFlags))
	out.zeroes(savePlayerTrailing)
}

// boolByte is the one-byte image of a bool flag: SavePlayer writes `? 1 : 0`.
func boolByte(set bool) uint8 {
	return uint8(boolField{set: set}.image())
}
