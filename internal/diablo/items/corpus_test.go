package items_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/bmcszk/devilutionGo/internal/diablo/items"
)

// TestLoadCorpusReadsTheCommittedTables pins the drops' data half: every table a
// decision rolls against parses, and the seven census kill types resolve with the
// monstdat slice a drop decision reads.
func TestLoadCorpusReadsTheCommittedTables(t *testing.T) {
	// when the committed corpus is loaded
	corpus, err := items.LoadCorpus(corpusReader(t))
	if err != nil {
		t.Fatalf("LoadCorpus: %v", err)
	}

	// then the item and affix pools are populated from the item tables
	assertPoolPopulated(t, corpus)

	// and the seven census kill types carry their monstdat slice
	assertCensusTypes(t, corpus)
}

// assertPoolPopulated pins the item half of the corpus.
func assertPoolPopulated(t *testing.T, corpus items.Corpus) {
	t.Helper()

	if len(corpus.Pool.Items) == 0 || len(corpus.Pool.Uniques) == 0 {
		t.Fatalf("item pool = %d rows, %d uniques, want both non-empty",
			len(corpus.Pool.Items), len(corpus.Pool.Uniques))
	}

	if len(corpus.Pool.Prefixes) == 0 || len(corpus.Pool.Suffixes) == 0 {
		t.Fatalf("affix pool = %d prefixes, %d suffixes, want both non-empty",
			len(corpus.Pool.Prefixes), len(corpus.Pool.Suffixes))
	}

	if len(corpus.Pool.Spells) == 0 || corpus.Pool.Spells[0].Name != "Null" {
		t.Fatalf("spells = %d rows, first %q, want the Null spell first",
			len(corpus.Pool.Spells), corpus.Pool.Spells[0].Name)
	}
}

// assertCensusTypes pins the seven types the reference tape kills: their monstdat
// level and the treasure word their row carries. The corpus's empty treasure cell
// parses as 0 — the item-class word with neither T_NODROP nor T_UNIQ set, which is
// the state that lets a census type drop at all (monstdat.h:86-88).
func assertCensusTypes(t *testing.T, corpus items.Corpus) {
	t.Helper()

	census := map[string]int{
		"MT_NZOMBIE": 1, "MT_GZOMBIE": 4, "MT_RFALLSP": 1, "MT_WSKELAX": 1,
		"MT_RFALLSD": 1, "MT_NSCAV": 2, "MT_WSKELSD": 2,
	}

	for id, level := range census {
		t.Run(id, func(t *testing.T) {
			monster, ok := corpus.Monsters[id]
			if !ok {
				t.Fatalf("monstdat has no %s row", id)
			}

			assertMonsterSlice(t, id, monster, level)
		})
	}
}

// assertMonsterSlice pins one type's treasure word and level.
func assertMonsterSlice(t *testing.T, id string, monster items.Monster, level int) {
	t.Helper()

	if monster.Treasure != 0 {
		t.Fatalf("%s treasure = %d, want the corpus's 0 (no T_NODROP, no T_UNIQ)",
			id, monster.Treasure)
	}

	if monster.Level != level || monster.DataLevel != level {
		t.Fatalf("%s level = (%d, %d), want the monstdat level %d",
			id, monster.Level, monster.DataLevel, level)
	}
}

// corpusReader reads the committed gamedata corpus the way the composition root
// does, from the repository's internal/testdata tree.
func corpusReader(t *testing.T) items.FixtureReader {
	t.Helper()

	root := filepath.Join("..", "..", "..", "internal", "testdata", "gamedata")

	return func(dir, name string) ([]byte, error) {
		return os.ReadFile(filepath.Join(root, dir, name))
	}
}
