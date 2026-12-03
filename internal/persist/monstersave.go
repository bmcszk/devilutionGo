package persist

import (
	"fmt"

	"github.com/bmcszk/devilutionGo/internal/game/entities"
)

// DecodeMonsterSave is the inverse of MonsterRecord.Encode: it reads one
// SaveMonster image (loadsave.cpp:1508-1620) and returns the monster plus the
// four row-derived words the record carries (monster.level/exp/toHit/
// toHitSpecial, loadsave.cpp:1583-1610).
//
// Every field the record writes for a standing monster is recovered; the six
// walking displacements are dropped because a saved record carries none (the
// encoder writes the zero MonsterWalking), and the alignment skips carry no
// state. Recorded deviations, each the format's own:
//
//   - _mVar8, the unused tail word, is not read: upstream never writes it.
//   - a stored light id of 0 reads back as NO_LIGHT (loadsave.cpp:1613-1617),
//     which is the pair the encoder collapses.
func DecodeMonsterSave(buf []byte) (entities.Monster, MonsterDerived, error) {
	if len(buf) != MonsterSaveSize {
		return entities.Monster{}, MonsterDerived{}, fmt.Errorf(
			"persist: monster record is %d bytes, want %d: %w", len(buf), MonsterSaveSize, ErrShortRecord)
	}

	in := recordReader{buf: buf}

	var monster entities.Monster

	var derived MonsterDerived

	decodeMonsterHead(&in, &monster)
	decodeMonsterPosition(&in, &monster)
	decodeMonsterAnim(&in, &monster)
	decodeMonsterTail(&in, &monster, &derived)

	if in.err != nil {
		return entities.Monster{}, MonsterDerived{}, in.err
	}

	return monster, derived, nil
}

// decodeMonsterHead reads levelType through the position block
// (loadsave.cpp:1510-1531).
func decodeMonsterHead(in *recordReader, monster *entities.Monster) {
	monster.LevelType = uint8(readI32(in))
	monster.Mode = uint8(readI32(in))
	monster.Goal = in.u8()
	in.skip(3) // Alignment
	monster.GoalVar1 = int16(readI32(in))
	monster.GoalVar2 = int8(readI32(in))
	monster.GoalVar3 = int8(readI32(in))
	in.skip(4) // Alignment
	monster.PathCount = in.u8()
	in.skip(3) // Alignment
	monster.Position.Tile.X = int(readI32(in))
	monster.Position.Tile.Y = int(readI32(in))
	monster.Position.Future.X = int(readI32(in))
	monster.Position.Future.Y = int(readI32(in))
	monster.Position.Old.X = int(readI32(in))
	monster.Position.Old.Y = int(readI32(in))
}

// decodeMonsterPosition reads the walking displacements, the direction and the
// enemy block (loadsave.cpp:1546-1556). The six displacements are skipped: a
// saved monster stands still (MonsterWalking{}), so the record carries none.
func decodeMonsterPosition(in *recordReader, monster *entities.Monster) {
	in.skip(4) // walking OffsetX
	in.skip(4) // walking OffsetY
	in.skip(4) // walking VelocityX
	in.skip(4) // walking VelocityY
	monster.Direction = uint8(readI32(in))
	monster.Enemy = uint8(readI32(in))
	monster.EnemyPosition.X = int(in.u8())
	monster.EnemyPosition.Y = int(in.u8())
	in.skip(2) // Alignment
}

// decodeMonsterAnim reads the animation block through the temp position
// (loadsave.cpp:1558-1580).
func decodeMonsterAnim(in *recordReader, monster *entities.Monster) {
	in.skip(4) // _mAnimData pointer
	monster.AnimInfo.TicksPerFrame = int8(readI32(in))
	monster.AnimInfo.TickCounterOfCurrentFrame = int8(readI32(in))
	monster.AnimInfo.NumberOfFrames = int8(readI32(in))
	monster.AnimInfo.CurrentFrame = int8(readI32(in) - 1)
	in.skip(4) // _meflag
	monster.IsInvalid = in.le32() != 0
	monster.Var1 = int16(readI32(in))
	monster.Var2 = int16(readI32(in))
	monster.Var3 = int8(readI32(in))
	monster.Position.Temp.X = int(readI32(in))
	monster.Position.Temp.Y = int(readI32(in))
}

// decodeMonsterTail reads the second displacement, then the HP, AI and stat
// tail (loadsave.cpp:1578-1618).
func decodeMonsterTail(in *recordReader, monster *entities.Monster, derived *MonsterDerived) {
	in.skip(4) // walking Offset2X
	in.skip(4) // walking Offset2Y
	in.skip(4) // _mVar8, unused
	monster.MaxHitPoints = int(readI32(in))
	monster.HitPoints = int(readI32(in))
	monster.AI = int8(in.u8())
	monster.Intelligence = in.u8()
	in.skip(2) // Alignment
	monster.Flags = in.le32()
	monster.ActiveForTicks = in.u8()
	in.skip(3) // Alignment
	in.skip(4) // Unused
	monster.Position.Last.X = int(readI32(in))
	monster.Position.Last.Y = int(readI32(in))
	monster.RndItemSeed = in.le32()
	monster.AiSeed = in.le32()
	in.skip(4) // Unused
	monster.UniqueType = in.u8() - 1
	monster.UniqTrans = in.u8()
	monster.CorpseID = int8(in.u8())
	monster.WhoHit = int8(in.u8())
	derived.Level = int8(in.u8())
	in.skip(1) // Alignment
	derived.Experience = in.le16()
	derived.ToHit = in.u8()
	monster.MinDamage = in.u8()
	monster.MaxDamage = in.u8()
	derived.ToHitSpecial = in.u8()
	monster.MinDamageSpecial = in.u8()
	monster.MaxDamageSpecial = in.u8()
	monster.ArmorClass = in.u8()
	in.skip(1) // Alignment
	monster.Resistance = in.le16()
	in.skip(2) // Alignment
	monster.TalkMsg = int16(readI32(in))
	monster.Leader = in.u8()
	monster.LeaderRelation = in.u8()
	monster.PackSize = in.u8()
	monster.LightID = storedLightID(in.u8())
}

// storedLightID maps a stored light byte back to the runtime id: 0 is NO_LIGHT
// upstream's own collapse (loadsave.cpp:1613-1617).
func storedLightID(stored uint8) int8 {
	if stored == 0 {
		return NoLight
	}

	return int8(stored)
}
