package monsterspawn_test

import (
	"strings"
	"testing"

	"github.com/bmcszk/devilutionGo/internal/diablo/gamedata/monstdat"
	"github.com/bmcszk/devilutionGo/internal/diablo/gamedata/monsterspawn"
	"github.com/bmcszk/devilutionGo/internal/diablo/testsupport"
)

// gateColumns are the three columns the spawn gate reads, in the order the
// retired index parse assumed them to sit at (5, 12, 13).
var gateColumns = []string{"availability", "minDunLvl", "maxDunLvl"}

// missingColumnError reports a corpus without a column the gate reads.
type missingColumnError struct{ name string }

// TestParseSpawnRuleReadsByHeaderName retires the column-index parse: the gate
// must resolve its three columns BY NAME, so a table whose gate columns sit at
// different positions yields the same rules. The old index parse (5/12/13) read
// whatever happened to be there, which a column reorder would silently corrupt.
func TestParseSpawnRuleReadsByHeaderName(t *testing.T) {
	// given the committed table and a twin whose gate columns are cycled
	original, cycledCorpus := committedCorpus(t), cycleGateColumns(t, committedCorpus(t))

	// when each table's every row resolves its rule
	committed := rulesByID(t, parseCorpus(t, original))
	cycled := rulesByID(t, parseCorpus(t, cycledCorpus))

	// then every row's gate is unchanged
	if len(committed) == 0 {
		t.Fatal("the committed corpus parsed to no rows")
	}

	if len(cycled) != len(committed) {
		t.Fatalf("the cycled table holds %d rows, want %d", len(cycled), len(committed))
	}

	for id, want := range committed {
		if cycled[id] != want {
			t.Fatalf("%s rule = %+v in the cycled table, want %+v", id, cycled[id], want)
		}
	}
}

// TestParseSpawnRulePinsTheFallenOneGate is the hand-derived half: MT_RFALLSP is
// Always with band 1..2 (monstdat.tsv read by header name).
func TestParseSpawnRulePinsTheFallenOneGate(t *testing.T) {
	// given
	rows := parseCorpus(t, committedCorpus(t))

	// when the Fallen One's rule resolves
	rules := rulesByID(t, rows)

	// then it carries the committed gate
	want := monsterspawn.SpawnRule{Availability: monsterspawn.AvailabilityAlways, MinDunLvl: 1, MaxDunLvl: 2}
	if rules["MT_RFALLSP"] != want {
		t.Fatalf("MT_RFALLSP rule = %+v, want %+v", rules["MT_RFALLSP"], want)
	}
}

// rulesByID resolves every row's spawn rule.
func rulesByID(t *testing.T, rows []monstdat.MonsterData) map[string]monsterspawn.SpawnRule {
	t.Helper()

	out := make(map[string]monsterspawn.SpawnRule, len(rows))

	for _, row := range rows {
		rule, err := monsterspawn.ParseSpawnRule(row)
		if err != nil {
			t.Fatalf("ParseSpawnRule(%s): %v", row.ID, err)
		}

		out[row.ID] = rule
	}

	return out
}

// parseCorpus parses one monstdat TSV image.
func parseCorpus(t *testing.T, data []byte) []monstdat.MonsterData {
	t.Helper()

	rows, err := monstdat.ParseMonstdat(data)
	if err != nil {
		t.Fatalf("ParseMonstdat: %v", err)
	}

	return rows
}

// committedCorpus is the committed monstdat.tsv.
func committedCorpus(t *testing.T) []byte {
	t.Helper()

	return testsupport.Corpus(t, "monstdat", "assets/txtdata/monsters/monstdat.tsv")
}

// cycleGateColumns rewrites the corpus with the three gate columns moved one
// position along: each gate column's NAME and VALUES travel together into the
// next gate column's slot. Every other column stays where it is, so a reader that
// resolves the gate by position reads a neighbour's data and the test catches it.
func cycleGateColumns(t *testing.T, data []byte) []byte {
	t.Helper()

	lines := strings.Split(strings.TrimRight(string(data), "\n"), "\n")

	slots, err := gateSlots(lines[0])
	if err != nil {
		t.Fatalf("committed header: %v", err)
	}

	rewritten := make([]string, 0, len(lines))
	for _, line := range lines {
		rewritten = append(rewritten, cycleFields(t, strings.Split(line, "\t"), slots))
	}

	return []byte(strings.Join(rewritten, "\n") + "\n")
}

// gateSlots resolves the three gate column positions, in gateColumns order.
func gateSlots(header string) ([3]int, error) {
	var slots [3]int

	fields := strings.Split(header, "\t")

	for i, name := range gateColumns {
		position := headerPosition(fields, name)
		if position < 0 {
			return slots, errNoGateColumn(name)
		}

		slots[i] = position
	}

	return slots, nil
}

// headerPosition is the index of one header name, or -1 when absent.
func headerPosition(fields []string, name string) int {
	for position, candidate := range fields {
		if candidate == name {
			return position
		}
	}

	return -1
}

// cycleFields moves the three gate slots' (name, value) pairs one position on.
func cycleFields(t *testing.T, fields []string, slots [3]int) string {
	t.Helper()

	if len(fields) != 41 {
		t.Fatalf("row has %d columns, want 41", len(fields))
	}

	out := append([]string(nil), fields...)

	// destination slot i takes source slot i-1: a clean three-cycle.
	for i := range slots {
		out[slots[i]] = fields[slots[(i+2)%3]]
	}

	return strings.Join(out, "\t")
}

// errNoGateColumn names a missing gate column.
func errNoGateColumn(name string) error {
	return &missingColumnError{name: name}
}

// Error implements error.
func (e *missingColumnError) Error() string {
	return "monsterspawn: header has no " + e.name + " column"
}
