package save_test

import (
	"os"
	"path/filepath"

	"github.com/bmcszk/devilutionGo/internal/diablo/gamedata/itemdat"
)

// loadedItems is the committed corpus, loaded once.
var loadedItems = loadCorpus()

// corpus is the committed itemdat table.
func corpus() []itemdat.ItemData {
	return loadedItems
}

// loadCorpus reads the committed itemdat.tsv through its own loader.
func loadCorpus() []itemdat.ItemData {
	data, err := os.ReadFile(filepath.Join("..", "..", "..", "internal", "testdata", "gamedata", "items", "itemdat.tsv"))
	if err != nil {
		panic(err)
	}

	rows, err := itemdat.LoadItemDat(data)
	if err != nil {
		panic(err)
	}

	return rows
}
