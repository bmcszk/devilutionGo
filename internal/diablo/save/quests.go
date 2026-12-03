package save

import (
	"errors"
	"fmt"

	"github.com/bmcszk/devilutionGo/internal/diablo/enums"
	"github.com/bmcszk/devilutionGo/internal/diablo/gamedata/quests"
	"github.com/bmcszk/devilutionGo/internal/diablo/gamedata/textdat"
)

// ErrQuestCount is the count that does not fit the quest array.
var ErrQuestCount = errors.New("save: quest count exceeds the quest array")

// setLevelOrdinals is _setlevels (levels/gendung_defs.hpp:47-61).
var setLevelOrdinals = map[string]uint8{
	"SL_NONE": 0, "SL_SKELKING": 1, "SL_BONECHAMB": 2, "SL_MAZE": 3,
	"SL_POISONWATER": 4, "SL_VILEBETRAYER": 5, "SL_ARENA_CHURCH": 6,
	"SL_ARENA_HELL": 7, "SL_ARENA_CIRCLE_OF_LIFE": 8,
}

// dungeonTypeOrdinals is dungeon_type (levels/gendung_defs.hpp:15-26), with the
// questdat corpus's EMPTY cell meaning DTYPE_NONE (-1, written 255).
var dungeonTypeOrdinals = map[string]uint8{
	"":                0xFF,
	"DTYPE_TOWN":      0,
	"DTYPE_CATHEDRAL": 1, "DTYPE_CATACOMBS": 2, "DTYPE_CAVES": 3,
	"DTYPE_HELL": 4, "DTYPE_NEST": 5, "DTYPE_CRYPT": 6,
}

// questLog is _qlog: upstream's bool, written as one byte.
type questLog bool

// QuestRecord is one SaveQuest's field block (loadsave.cpp:1769-1799) as
// Diablo's projection writes it. It is this package's own value, not the
// encoder's: the byte order and the mode widths are internal/persist's
// (persist.QuestSave), and this layer must not import it — persist imports
// THIS package for the codec.
type QuestRecord struct {
	// Level is _qlevel.
	Level uint8
	// Idx is _qidx, written twice (before _qslvl and after it).
	Idx uint8
	// Active is _qactive.
	Active uint8
	// LvlType is _qlvltype, the dungeon_type ordinal (255 = DTYPE_NONE).
	LvlType uint8
	// Slvl is _qslvl, the _setlevels ordinal.
	Slvl uint8
	// Msg is _qmsg, the speech-id ordinal.
	Msg int32
	// Var1 and Var2 are _qvar1/_qvar2.
	Var1, Var2 uint8
	// Log is _qlog as the record's byte.
	Log uint32
}

// QuestRecordsError reports a quest row whose corpus cells name no upstream
// ordinal.
type QuestRecordsError struct {
	// Field is the questdat column name the cell came from.
	Field string
	// Cell is the raw corpus cell.
	Cell string
}

// Error implements error.
func (e *QuestRecordsError) Error() string {
	return fmt.Sprintf("questdat %s cell %q names no upstream ordinal", e.Field, e.Cell)
}

// QuestRecords is SaveQuest for every quest (loadsave.cpp:1768-1799): the
// InitQuests outcome projected onto the record the game stream carries.
//
// Under shareware (flags.Spawn) every quest is QUEST_NOTAVAIL, so the records
// are the fixed constant the reference census measured: _qlevel/_qlvltype/
// _qslvl/_qmsg from questdat, _qactive 0, and exactly two _qvar2 = 2 marks
// (Q_ROCK and Q_SKELKING) plus one _qvar1 = 1 (Q_LTBANNER) — quests.cpp:105-118.
// The return-level block stays zero: upstream only assigns it on WM_DIABSETLVL,
// which cannot fire in a dungeon-only tape (interfac.cpp:369-372).
//
// msg is the speech-id catalog, whose row order IS the enum value
// (tables/textdat.h:18, textdat.go's own note).
//
// count is giNumberQuests: 16 without Hellfire, 24 with it (loadsave.cpp:2778-2787).
// The quest ARRAY is always Quests[MAXQUESTS] — InitQuests fills every slot — so a
// Diablo-mode export writes the first sixteen records and drops the Hellfire tail,
// which is exactly what SaveGameData's `for (int i = 0; i < giNumberQuests; i++)`
// does (:2805-2807).
func QuestRecords(
	flags enums.SimFlags, rows []quests.QuestRow, msg []textdat.TextRow, count int,
) ([]QuestRecord, error) {
	state, err := quests.InitQuests(rows, flags)
	if err != nil {
		return nil, fmt.Errorf("init quests: %w", err)
	}

	if count > len(state) {
		return nil, fmt.Errorf("save: %d quests asked for, %d slots: %w", count, len(state), ErrQuestCount)
	}

	ordinals := speechOrdinals(msg)

	out := make([]QuestRecord, 0, count)

	for i, quest := range state[:count] {
		record, err := questRecord(i, quest, ordinals)
		if err != nil {
			return nil, err
		}

		out = append(out, record)
	}

	return out, nil
}

// questRecord projects one live quest onto its save record.
func questRecord(index int, quest quests.Quest, ordinals map[string]int) (QuestRecord, error) {
	lvlType, err := questLevelType(quest.LvlType)
	if err != nil {
		return QuestRecord{}, err
	}

	slvl, err := questSetLevel(quest.QSLvl)
	if err != nil {
		return QuestRecord{}, err
	}

	msg, ok := ordinals[quest.Msg]
	if !ok {
		return QuestRecord{}, &QuestRecordsError{Field: "qdmsg", Cell: quest.Msg}
	}

	return QuestRecord{
		// _qidx is written TWICE, before and after _qslvl (loadsave.cpp:1770-1772);
		// the struct carries one Idx and the encoder writes it both times.
		Idx:     uint8(index),
		Level:   uint8(quest.Level),
		Active:  uint8(quest.Active),
		LvlType: lvlType, Slvl: slvl, Msg: int32(msg),
		Var1: quest.Var1, Var2: quest.Var2,
		Log: questLog(quest.Log).Word(),
	}, nil
}

// speechOrdinals is the speech-id catalog as name -> enum value: the row order
// is the value (textdat.go's TextRow note, tables/textdat.h:18).
func speechOrdinals(rows []textdat.TextRow) map[string]int {
	out := make(map[string]int, len(rows))
	for i, row := range rows {
		out[row.TxtStrID] = i
	}

	return out
}

// questLevelType is _qlvltype: the dungeon_type ordinal the questdat `qlvlt`
// cell names, DTYPE_NONE (-1, written 255) for the empty cell.
func questLevelType(cell string) (uint8, error) {
	value, ok := dungeonTypeOrdinals[cell]
	if !ok {
		return 0, &QuestRecordsError{Field: "qlvlt", Cell: cell}
	}

	return value, nil
}

// questSetLevel is _qslvl: the _setlevels ordinal the questdat `qslvl` cell
// names (gendung_defs.hpp:47-61).
func questSetLevel(cell string) (uint8, error) {
	value, ok := setLevelOrdinals[cell]
	if !ok {
		return 0, &QuestRecordsError{Field: "qslvl", Cell: cell}
	}

	return value, nil
}

// Word is _qlog as the record's byte: 1 for a logged quest, 0 otherwise
// (loadsave.cpp:1789).
func (l questLog) Word() uint32 {
	if bool(l) {
		return 1
	}

	return 0
}
