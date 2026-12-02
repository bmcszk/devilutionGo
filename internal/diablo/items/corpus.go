// Corpus loading: the committed item/monster tables one session's drops roll
// against, read through an injected fixture reader so this package owns no path
// and no file system (the composition root supplies the repo's corpus reader).

package items

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/bmcszk/devilutionGo/internal/diablo/gamedata/itemdat"
	"github.com/bmcszk/devilutionGo/internal/diablo/gamedata/itemgen"
	"github.com/bmcszk/devilutionGo/internal/diablo/gamedata/monstdat"
	"github.com/bmcszk/devilutionGo/internal/diablo/txtdata"
	enginetxtdata "github.com/bmcszk/devilutionGo/internal/engine/txtdata"
)

// The committed table families under internal/testdata/gamedata.
const (
	dirItems    = "items"
	dirSpells   = "spells"
	dirMonstdat = "monstdat"
)

// CorpusFiles names the committed tables LoadCorpus reads, by gamedata family
// and file. The names are the corpus's own (internal/testdata/gamedata), not a
// caller's choice.
var CorpusFiles = struct { //nolint:gochecknoglobals // the corpus layout is data
	Items, Uniques, Prefixes, Suffixes, Spells, Monsters string
}{
	Items: "itemdat.tsv", Uniques: "unique_itemdat.tsv",
	Prefixes: "item_prefixes.tsv", Suffixes: "item_suffixes.tsv",
	Spells: "spelldat.tsv", Monsters: "monstdat.tsv",
}

// Corpus is the committed data a drop decision rolls against: the item pool and
// the per-monster-type slice SpawnItem reads (treasure word and level).
type Corpus struct {
	// Pool is the item corpus: rows, uniques, affixes and the spells a staff
	// pick walks (items.cpp:3256-3312).
	Pool Pool
	// Monsters is the monstdat slice per type id ("MT_RFALLSP"), which is how a
	// placed monster resolves to its treasure class (items.cpp:3425-3464).
	Monsters map[string]Monster
}

// FixtureReader reads one committed gamedata fixture: the composition root's
// corpus reader, injected so this package never builds a path.
type FixtureReader func(dir, name string) ([]byte, error)

// LoadCorpus parses every committed table a drop decision needs. A missing or
// malformed table is an error, never a silently empty pool: a session that
// cannot roll a drop must say so at boot.
func LoadCorpus(read FixtureReader) (Corpus, error) {
	pool, err := loadPool(read)
	if err != nil {
		return Corpus{}, err
	}

	monsters, err := loadMonsters(read)
	if err != nil {
		return Corpus{}, err
	}

	return Corpus{Pool: pool, Monsters: monsters}, nil
}

// loadPool reads the item tables and converts the affix rows into the generator's
// eligible-affix form (PrefixesToAffixes/SuffixesToAffixes).
func loadPool(read FixtureReader) (Pool, error) {
	rows, err := readItems(read)
	if err != nil {
		return Pool{}, err
	}

	uniques, err := readUniques(read)
	if err != nil {
		return Pool{}, err
	}

	prefixes, suffixes, err := readAffixes(read)
	if err != nil {
		return Pool{}, err
	}

	spells, err := readSpells(read)
	if err != nil {
		return Pool{}, err
	}

	return Pool{Items: rows, Uniques: uniques, Prefixes: prefixes, Suffixes: suffixes, Spells: spells}, nil
}

// readItems parses itemdat.tsv (itemdat.cpp).
func readItems(read FixtureReader) ([]itemdat.ItemData, error) {
	data, err := read(dirItems, CorpusFiles.Items)
	if err != nil {
		return nil, err
	}

	rows, err := itemdat.LoadItemDat(data)
	if err != nil {
		return nil, fmt.Errorf("items: load %s: %w", CorpusFiles.Items, err)
	}

	return rows, nil
}

// readUniques parses unique_itemdat.tsv.
func readUniques(read FixtureReader) ([]itemdat.UniqueItemData, error) {
	data, err := read(dirItems, CorpusFiles.Uniques)
	if err != nil {
		return nil, err
	}

	rows, err := itemdat.LoadUniqueItemDat(data)
	if err != nil {
		return nil, fmt.Errorf("items: load %s: %w", CorpusFiles.Uniques, err)
	}

	return rows, nil
}

// readAffixes parses the prefix and suffix tables and converts them into the
// generator's affix form.
func readAffixes(read FixtureReader) (prefixes, suffixes []itemgen.Affix, err error) {
	prefixData, err := read(dirItems, CorpusFiles.Prefixes)
	if err != nil {
		return nil, nil, err
	}

	suffixData, err := read(dirItems, CorpusFiles.Suffixes)
	if err != nil {
		return nil, nil, err
	}

	prefixRows, err := itemdat.LoadItemPrefixes(prefixData)
	if err != nil {
		return nil, nil, fmt.Errorf("items: load %s: %w", CorpusFiles.Prefixes, err)
	}

	suffixRows, err := itemdat.LoadItemSuffixes(suffixData)
	if err != nil {
		return nil, nil, fmt.Errorf("items: load %s: %w", CorpusFiles.Suffixes, err)
	}

	prefixes, err = itemgen.PrefixesToAffixes(prefixRows)
	if err != nil {
		return nil, nil, fmt.Errorf("items: convert %s: %w", CorpusFiles.Prefixes, err)
	}

	suffixes, err = itemgen.SuffixesToAffixes(suffixRows)
	if err != nil {
		return nil, nil, fmt.Errorf("items: convert %s: %w", CorpusFiles.Suffixes, err)
	}

	return prefixes, suffixes, nil
}

// readSpells parses spelldat.tsv with the null spell first, the indexing a staff
// pick reads (spelldat.cpp).
func readSpells(read FixtureReader) ([]txtdata.SpellData, error) {
	data, err := read(dirSpells, CorpusFiles.Spells)
	if err != nil {
		return nil, err
	}

	table, err := enginetxtdata.Parse(data)
	if err != nil {
		return nil, fmt.Errorf("items: parse %s: %w", CorpusFiles.Spells, err)
	}

	spells, err := txtdata.LoadSpellDataWithNull(table)
	if err != nil {
		return nil, fmt.Errorf("items: load %s: %w", CorpusFiles.Spells, err)
	}

	return spells, nil
}

// loadMonsters reads monstdat.tsv into the per-type slice a drop decision needs:
// the treasure word (monstdat.h:86-88) and the row's level, which is both the
// difficulty-adjusted pick level (items.cpp:3435, :3462) and the raw data level
// SetupAllItems receives (:3467).
func loadMonsters(read FixtureReader) (map[string]Monster, error) {
	data, err := read(dirMonstdat, CorpusFiles.Monsters)
	if err != nil {
		return nil, err
	}

	rows, err := monstdat.ParseMonstdat(data)
	if err != nil {
		return nil, fmt.Errorf("items: load %s: %w", CorpusFiles.Monsters, err)
	}

	monsters := make(map[string]Monster, len(rows))

	for _, row := range rows {
		level, err := monsterLevel(row)
		if err != nil {
			return nil, err
		}

		monsters[row.ID] = Monster{Treasure: int(row.Treasure), Level: level, DataLevel: level}
	}

	return monsters, nil
}

// monsterLevel reads the row's `level` column by name (the corpus rule: the
// column order is the data's, never a caller's contract).
func monsterLevel(row monstdat.MonsterData) (int, error) {
	cell, ok := row.Field("level")
	if !ok {
		return 0, fmt.Errorf("items: monstdat row %s has no level column", row.ID)
	}

	level, err := strconv.Atoi(strings.TrimSpace(cell))
	if err != nil {
		return 0, fmt.Errorf("items: monstdat row %s level %q: %w", row.ID, cell, err)
	}

	return level, nil
}
