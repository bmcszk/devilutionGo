package monsters_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/bmcszk/devilutionGo/internal/diablo/combat"
	"github.com/bmcszk/devilutionGo/internal/diablo/monsters"
	enginetxtdata "github.com/bmcszk/devilutionGo/internal/engine/txtdata"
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

	// then every stat the kill path reads carries the committed value
	checks := []struct {
		name string
		got  int
		want int
	}{
		{"level", stats.Level, 1},
		{"exp", int(stats.Exp), 46},
		{"hit points minimum", stats.HPMin, 1},
		{"hit points maximum", stats.HPMax, 4},
		{"min damage", stats.MinDamage, 1},
		{"max damage", stats.MaxDamage, 3},
		{"armor class", stats.ArmorClass, 0},
		{"monster class", int(stats.MonsterClass), int(combat.Animal)},
		{"ai", int(stats.AI), int(monsters.AIFallen)},
		{"intelligence", stats.Intelligence, 0},
		{"stand frames", stats.Frames, 11},
	}

	for _, check := range checks {
		if check.got != check.want {
			t.Fatalf("MT_RFALLSP %s = %d, want %d", check.name, check.got, check.want)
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
func loadCommittedTypeTable(t *testing.T) (*monsters.TypeTable, *enginetxtdata.Table) {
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
