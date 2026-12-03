package save_test

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/bmcszk/devilutionGo/internal/diablo/enums"
	"github.com/bmcszk/devilutionGo/internal/diablo/gamedata/quests"
	"github.com/bmcszk/devilutionGo/internal/diablo/gamedata/textdat"
	"github.com/bmcszk/devilutionGo/internal/diablo/save"
)

// diabloQuestCount is giNumberQuests without Hellfire (loadsave.cpp:2783).
const diabloQuestCount = 16

// censusQuest is one row of the S0 census's quest group.
type censusQuest struct {
	level, active, lvlType, slvl, var1, var2, log, msg int
}

// TestQuestRecordsMatchTheSharewareCensus pins the S0 census's 16 quest rows BY
// VALUE, read from the committed fixture rather than from a literal
// (demo_0.reference_items.tsv): under gbIsSpawn every quest is QUEST_NOTAVAIL,
// the two NOTAVAIL marks sit on Q_ROCK and Q_SKELKING, and Q_LTBANNER carries
// var1 = 1 (quests.cpp:105-118).
func TestQuestRecordsMatchTheSharewareCensus(t *testing.T) {
	// given the shareware flags and the committed quest corpus
	records, err := save.QuestRecords(enums.SimFlags{Spawn: true}, questRows(t), textRows(t), diabloQuestCount)
	if err != nil {
		t.Fatalf("QuestRecords: %v", err)
	}

	// when the census's own rows are read back
	census := censusQuests(t)

	// then the record count is the census's
	if len(records) != len(census) {
		t.Fatalf("%d quest records, want the census's %d", len(records), len(census))
	}

	// and every field matches the census row
	for i, want := range census {
		assertQuestRow(t, i, records[i], want)
	}
}

// TestQuestRecordsRetailLeavesTheQuestsAvailable pins the mode branch: without
// the shareware flag InitQuests leaves every quest QUEST_INIT and the var marks
// are NOT stamped (quests.cpp:105-118 only marks a NOTAVAIL quest).
func TestQuestRecordsRetailLeavesTheQuestsAvailable(t *testing.T) {
	// when the quest set is projected under retail flags
	records, err := save.QuestRecords(enums.SimFlags{}, questRows(t), textRows(t), diabloQuestCount)
	if err != nil {
		t.Fatalf("QuestRecords: %v", err)
	}

	// then every quest is available
	for i, record := range records {
		if record.Active != uint8(quests.QuestInit) {
			t.Fatalf("quest %d active = %d, want QUEST_INIT %d", i, record.Active, quests.QuestInit)
		}
	}

	// and Q_ROCK carries no NOTAVAIL mark
	if records[0].Var2 != 0 {
		t.Fatalf("Q_ROCK var2 = %d, want 0 (the mark only lands on a NOTAVAIL quest)", records[0].Var2)
	}

	// and Q_LTBANNER still carries its fixed var1
	if records[7].Var1 != 1 {
		t.Fatalf("Q_LTBANNER var1 = %d, want 1 (the fixed starting variable)", records[7].Var1)
	}
}

// assertQuestRow pins one record against one census row.
func assertQuestRow(t *testing.T, index int, record save.QuestRecord, want censusQuest) {
	t.Helper()

	checks := []struct {
		name string
		got  int
		want int
	}{
		{"_qlevel", int(record.Level), want.level},
		{"_qactive", int(record.Active), want.active},
		{"_qlvltype", int(record.LvlType), want.lvlType},
		{"_qslvl", int(record.Slvl), want.slvl},
		{"_qvar1", int(record.Var1), want.var1},
		{"_qvar2", int(record.Var2), want.var2},
		{"_qlog", int(record.Log), want.log},
		{"_qmsg", int(record.Msg), want.msg},
	}

	for _, check := range checks {
		if check.got != check.want {
			t.Fatalf("quest %d %s = %d, want the census's %d", index, check.name, check.got, check.want)
		}
	}
}

// censusQuests reads the S0 census's quest group.
//
//nolint:revive // the row parser's guards are the fixture format's, not control coupling.
func censusQuests(t *testing.T) []censusQuest {
	t.Helper()

	data, err := os.ReadFile(filepath.Join("..", "..", "..", "internal", "testdata", "demo",
		"demo_0.reference_items.tsv"))
	if err != nil {
		t.Fatalf("read the S0 census fixture: %v", err)
	}

	var out []censusQuest

	for _, line := range strings.Split(string(data), "\n") {
		fields := strings.Split(strings.TrimSpace(line), "\t")
		if len(fields) < 10 || fields[0] != "quest" {
			continue
		}

		values := make([]int, 8)
		for i := range values {
			parsed, parseErr := strconv.Atoi(fields[i+2])
			if parseErr != nil {
				t.Fatalf("census quest line %q: %v", line, parseErr)
			}

			values[i] = parsed
		}

		out = append(out, censusQuest{
			level: values[0], active: values[1], lvlType: values[2], slvl: values[3],
			var1: values[4], var2: values[5], log: values[6], msg: values[7],
		})
	}

	return out
}

// questRows is the committed questdat table.
func questRows(t *testing.T) []quests.QuestRow {
	t.Helper()

	data, err := os.ReadFile(filepath.Join("..", "..", "..", "internal", "testdata", "gamedata",
		"quests", "questdat.tsv"))
	if err != nil {
		t.Fatalf("read the committed questdat: %v", err)
	}

	rows, err := quests.ParseQuestdat(data)
	if err != nil {
		t.Fatalf("ParseQuestdat: %v", err)
	}

	return rows
}

// textRows is the committed textdat catalog.
func textRows(t *testing.T) []textdat.TextRow {
	t.Helper()

	data, err := os.ReadFile(filepath.Join("..", "..", "..", "internal", "testdata", "gamedata",
		"textdat", "textdat.tsv"))
	if err != nil {
		t.Fatalf("read the committed textdat: %v", err)
	}

	rows, err := textdat.ParseTextdat(data)
	if err != nil {
		t.Fatalf("ParseTextdat: %v", err)
	}

	return rows
}
