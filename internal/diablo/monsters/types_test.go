package monsters_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/bmcszk/devilutionGo/internal/diablo/combat"
	"github.com/bmcszk/devilutionGo/internal/diablo/monsters"
	enginetxtdata "github.com/bmcszk/devilutionGo/internal/engine/txtdata"
	gamemonsters "github.com/bmcszk/devilutionGo/internal/game/monsters"
)

// committedMonstdatPath is the committed monstdat.tsv corpus copy. A missing
// file FAILS the test: a silent skip would hide a lost fixture.
var committedMonstdatPath = filepath.Join(
	"..", "..", "..", "internal", "testdata", "gamedata", "monstdat", "monstdat.tsv",
)

// TestLoadTypeTableReadsMonstdatByHeaderName pins the Fallen One resolution the
// level-up oracle depends on: MT_RFALLSP is level 1, exp 46, hp 1..4, damage
// 1..3, AC 0, class Animal (monstdat.tsv row read through its header names, so a
// column reorder cannot silently move a field).
func TestLoadTypeTableReadsMonstdatByHeaderName(t *testing.T) {
	// given the committed monstdat
	types, _ := loadCommittedTypeTable(t)

	// when the Fallen One's row resolves
	index, ok := types.IndexOf("MT_RFALLSP")
	if !ok {
		t.Fatal("MT_RFALLSP not in the type table")
	}

	stats, ok := types.At(index)
	if !ok {
		t.Fatalf("type %d not addressable", index)
	}

	payload, ok := stats.Payload.(monsters.Payload)
	if !ok {
		t.Fatalf("MT_RFALLSP payload = %T, want the diablo pack's Payload", stats.Payload)
	}

	// then every stat the kill path reads carries the committed value
	checks := []struct {
		name string
		got  int
		want int
	}{
		{"level", stats.Level, 1},
		{"exp", int(stats.Experience), 46},
		{"hit points minimum", stats.MinHP, 1},
		{"hit points maximum", stats.MaxHP, 4},
		{"min damage", stats.MinDamage, 1},
		{"max damage", stats.MaxDamage, 3},
		{"armor class", stats.Armour, 0},
		{"ai", int(payload.AI), int(monsters.AIFallen)},
		{"monster class", int(payload.Class), int(combat.Animal)},
		{"intelligence", stats.Intelligence, 0},
		{"stand frames", stats.Frames, 11},
	}

	for _, check := range checks {
		if check.got != check.want {
			t.Fatalf("MT_RFALLSP %s = %d, want %d", check.name, check.got, check.want)
		}
	}

	// and the content-defined behaviour tag carries the corpus spelling
	if stats.Behaviour != "Fallen" {
		t.Fatalf("MT_RFALLSP behaviour = %q, want %q", stats.Behaviour, "Fallen")
	}
}

// TestLoadTypeTableIndexesEveryGlobalRow pins Type.Index to the monstdat row order:
// the MonsterKillCounts row a kill increments.
func TestLoadTypeTableIndexesEveryGlobalRow(t *testing.T) {
	// given the committed monstdat table
	types, tbl := loadCommittedTypeTable(t)

	// when every row is read back by its row index
	for row := range len(tbl.Rows) {
		stats, ok := types.At(row)
		if !ok {
			t.Fatalf("type %d not addressable", row)
		}

		// then its global row is its own corpus index
		if stats.Index != row {
			t.Fatalf("type %d Index = %d, want its global monstdat row %d", row, stats.Index, row)
		}
	}
}

// TestLoadTypeTableCoversEveryCommittedRow pins the corpus size: the table holds
// one entry per data row of the committed file, so a parser that silently drops
// rows cannot pass.
func TestLoadTypeTableCoversEveryCommittedRow(t *testing.T) {
	// given
	types, tbl := loadCommittedTypeTable(t)

	// when the committed row count is read back
	rows := len(tbl.Rows)

	// then the table holds one entry per row
	if types.Len() != rows {
		t.Fatalf("type table holds %d entries, want one per committed row (%d)", types.Len(), rows)
	}
}

// loadCommittedTypeTable parses the committed monstdat and builds the type table.
func loadCommittedTypeTable(t *testing.T) (*gamemonsters.TypeTable, *enginetxtdata.Table) {
	t.Helper()

	data, err := os.ReadFile(committedMonstdatPath)
	if err != nil {
		t.Fatalf("read committed monstdat.tsv: %v", err)
	}

	tbl, err := enginetxtdata.Parse(data)
	if err != nil {
		t.Fatalf("parse committed monstdat.tsv: %v", err)
	}

	types, err := monsters.LoadTypeTable(tbl)
	if err != nil {
		t.Fatalf("monsters.LoadTypeTable: %v", err)
	}

	return types, tbl
}
