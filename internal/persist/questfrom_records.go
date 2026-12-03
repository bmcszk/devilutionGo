package persist

import "github.com/bmcszk/devilutionGo/internal/diablo/save"

// QuestSaveFromRecord maps Diablo's quest projection onto the save record. It
// lives here because the encoder's type is this package's: internal/diablo/save
// must not import persist (persist imports it for the codec), so the projection
// hands over its own value and this is the join.
func QuestSaveFromRecord(record save.QuestRecord) QuestSave {
	return QuestSave{
		Level: record.Level, Idx: record.Idx, Active: record.Active,
		LvlType: record.LvlType, Slvl: record.Slvl, Msg: record.Msg,
		Var1: record.Var1, Var2: record.Var2, Log: record.Log,
	}
}

// QuestSavesFromRecords maps a whole quest set.
func QuestSavesFromRecords(records []save.QuestRecord) []QuestSave {
	out := make([]QuestSave, 0, len(records))

	for _, record := range records {
		out = append(out, QuestSaveFromRecord(record))
	}

	return out
}
