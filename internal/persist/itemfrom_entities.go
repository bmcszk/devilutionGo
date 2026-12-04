package persist

import "github.com/bmcszk/devilutionGo/internal/game/entities"

// ItemSaveFromEntities projects a live floor item onto the SaveItem record
// (loadsave.cpp:1164-1260). It is the inverse of PackItem's direction: PackItem
// minifies into the 14-byte hero-file record, this widens into the 368-byte
// floor record, so the dropped-items block can be written from live state.
//
// Every field is the entity's own value. The two widths that differ (int8 ->
// uint8 for the bool words, int -> int32 for the counted words) are the
// format's, and the words SaveItem derives rather than reads — _iAnimWidth and
// _iAnimWidth2 — stay the encoder's constants (items.cpp:1195-1199).
func ItemSaveFromEntities(item entities.Item) ItemSave {
	var save ItemSave

	fillItemSaveHead(&save, item)
	fillItemSaveStats(&save, item)
	fillItemSaveTail(&save, item)

	copy(save.Name[:], item.Name[:])
	copy(save.IName[:], item.IName[:])

	return save
}

// fillItemSaveHead writes the head block of SaveItem (loadsave.cpp:1176-1201).
func fillItemSaveHead(save *ItemSave, item entities.Item) {
	save.Seed = item.Seed
	save.CreateInfo = int16(item.CreateInfo)
	save.Type = int32(item.Itype)
	save.PosX = int32(item.Position.X)
	save.PosY = int32(item.Position.Y)
	save.AnimFlag = boolWord(item.AnimFlag)
	save.NumFrames = int32(item.AnimInfo.NumberOfFrames)
	save.CurFrame = int32(item.AnimInfo.CurrentFrame)
	save.Selection = item.SelectionRegion
	save.PostDraw = boolWord(item.PostDraw)
	save.Identified = boolWord(item.Identified)
	save.Magical = int8(item.Magical)
	save.Loc = item.Loc
	save.Class = item.Class
}

// fillItemSaveStats writes the stat block of SaveItem (loadsave.cpp:1202-1236).
func fillItemSaveStats(save *ItemSave, item entities.Item) {
	save.Curs = int32(item.Curs)
	save.Value = int32(item.Value)
	save.IValue = int32(item.Ivalue)
	save.MinDam = int32(item.MinDam)
	save.MaxDam = int32(item.MaxDam)
	save.AC = int32(item.AC)
	save.Flags = item.Flags
	save.MiscID = int32(item.MiscId)
	save.Spell = item.Spell
	save.Charges = int32(item.Charges)
	save.MaxCharges = int32(item.MaxCharges)
	save.Durability = int32(item.Durability)
	save.MaxDur = int32(item.MaxDur)
	save.PLDam = int32(item.PLDam)
	save.PLToHit = int32(item.PLToHit)
	save.PLAC = int32(item.PLAC)
	save.PLStr = int32(item.PLStr)
	save.PLMag = int32(item.PLMag)
	save.PLDex = int32(item.PLDex)
	save.PLVit = int32(item.PLVit)
	save.PLFR = int32(item.PLFR)
	save.PLLR = int32(item.PLLR)
	save.PLMR = int32(item.PLMR)
	save.PLMana = int32(item.PLMana)
	save.PLHP = int32(item.PLHP)
	save.PLDamMod = int32(item.PLDamMod)
	save.PLGetHit = int32(item.PLGetHit)
	save.PLLight = int32(item.PLLight)
}

// fillItemSaveTail writes the trailing block of SaveItem (loadsave.cpp:1237-1260).
func fillItemSaveTail(save *ItemSave, item entities.Item) {
	save.SplLvlAdd = item.SplLvlAdd
	save.Request = boolImage(item.Request)
	save.UniqueItem = int32(item.Uid)
	save.FMinDam = int32(item.FMinDam)
	save.FMaxDam = int32(item.FMaxDam)
	save.LMinDam = int32(item.LMinDam)
	save.LMaxDam = int32(item.LMaxDam)
	save.PLEnAc = int32(item.PLEnAc)
	save.PrePower = item.PrePower
	save.SufPower = item.SufPower
	save.VAdd1 = int32(item.VAdd1)
	save.VMult1 = int32(item.VMult1)
	save.VAdd2 = int32(item.VAdd2)
	save.VMult2 = int32(item.VMult2)
	save.MinStr = item.MinStr
	save.MinMag = item.MinMag
	save.MinDex = item.MinDex
	save.StatFlag = boolWord(item.StatFlag)
	save.IDIdx = int32(item.IDidx)
	save.DwBuff = item.Buff
	save.DamAcFlags = uint32(item.DamAcFlags)
}

// boolWord is the uint32 image of a bool the format writes as
// WriteLE<uint32_t> (loadsave.cpp:1187-1190, :1233).
func boolWord(set bool) uint32 {
	return boolField{set: set}.image()
}

// boolImage is the int8 image of a bool the format writes as WriteLE<int8_t>
// (loadsave.cpp:1232).
func boolImage(set bool) int8 {
	return int8(boolField{set: set}.image())
}
