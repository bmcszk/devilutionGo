package integration_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/bmcszk/devilutionGo/internal/game/items"
	gamemonsters "github.com/bmcszk/devilutionGo/internal/game/monsters"
	"github.com/bmcszk/devilutionGo/internal/game/testsupport"
	"github.com/bmcszk/devilutionGo/internal/persist"
)

func exportTapeSession(t *testing.T, run tapeRun) []byte {
	t.Helper()

	return writeAndReadTapeArchive(t, tapeSaveRequest(t, run))
}

// exportTapeArchive writes the replayed session's archive and returns its path: the
// oracle compares two whole archives, so it needs the file, not the decoded entry.
func exportTapeArchive(t *testing.T, run tapeRun) string {
	t.Helper()

	request := tapeSaveRequest(t, run)

	path, err := persist.SaveNamespace{Spawn: true}.SavePath(t.TempDir(), 0, persist.DemoActualPrefix(0))
	if err != nil {
		t.Fatalf("actual archive path: %v", err)
	}

	if err := persist.WriteHeroDemoArchive(path, request.Mode, request); err != nil {
		t.Fatalf("WriteHeroDemoArchive: %v", err)
	}

	return path
}

// tapeSaveRequest builds the composer's input from a replayed session.
func tapeSaveRequest(t *testing.T, run tapeRun) persist.SaveGameDataRequest {
	t.Helper()

	level, levelType, _ := run.lane.state.Level()
	heroTile := run.lane.state.Hero()

	hero := *run.lane.hero
	hero.PlrLevel = uint8(level)

	request, err := persist.SaveRequestFromSession(persist.SessionState{
		Mode: referenceMode,
		Header: persist.GameHeader{
			Spawn: true, CurrLevel: uint32(level), LevelType: uint32(levelType),
			ViewX: int32(heroTile.X), ViewY: int32(heroTile.Y),
		},
		Hero: persist.PlayerRecord{
			Player: hero, Mode: referenceMode,
			// The derived words are the save's own: re-deriving them would write words
			// the save never held.
			Words: referenceBlockWords(t),
		},
		LevelSeed:      run.lane.state.LoadedLevelSeed(),
		LevelType:      int32(levelType),
		HeroTile:       heroTile,
		KillCounts:     run.lane.state.KillCounts(),
		Monsters:       tapeMonsters(run.lane.registry),
		Grid:           run.lane.state.Grid(),
		DroppedItems:   tapeDroppedItems(run.lane.floor),
		UniqueItemFlag: make([]bool, persist.UniqueItemFlagSlots),
		Quests:         chainQuests(t),
		AutomapActive:  true,
		AutoMapScaleX:  referenceAutoMapScale,
		// The store counters are the reference census's: the lane has no live stock
		// (home: the stores feature).
		PremiumCount: referencePremiumCount,
		PremiumLevel: referencePremiumLevel,
	})
	if err != nil {
		t.Fatalf("SaveRequestFromSession: %v", err)
	}

	return request
}

func writeAndReadTapeArchive(t *testing.T, request persist.SaveGameDataRequest) []byte {
	t.Helper()

	path, err := persist.SaveNamespace{Spawn: true}.SavePath(t.TempDir(), 0, persist.DemoActualPrefix(0))
	if err != nil {
		t.Fatalf("actual archive path: %v", err)
	}

	if err := persist.WriteHeroDemoArchive(path, request.Mode, request); err != nil {
		t.Fatalf("WriteHeroDemoArchive: %v", err)
	}

	entry, err := persist.ReadArchiveEntry(
		persist.LegacySVStore{Path: path, Mode: request.Mode}, persist.GameEntryName)
	if err != nil {
		t.Fatalf("read exported game entry: %v", err)
	}

	return entry
}

// tapeMonsters freezes the registry's live monsters in id order, with the
// row-derived values SaveMonster reads from the data tables.
func tapeMonsters(registry *gamemonsters.Registry) []persist.SessionMonster {
	live := make([]persist.SessionMonster, 0, registry.Count())

	for id := range registry.Count() {
		monster, ok := registry.At(id)
		if !ok {
			continue
		}

		stats, ok := registry.Type(id)
		if !ok {
			continue
		}

		live = append(live, persist.SessionMonster{
			ID: uint32(id), Monster: *monster,
			Derived: persist.MonsterDerived{Level: int8(stats.Level), Experience: uint16(stats.Experience)},
		})
	}

	return live
}

func tapeDroppedItems(floor *items.Registry) *persist.DroppedItems {
	block := persist.DroppedItems{ActiveCount: floor.Count()}

	for _, index := range floor.ActiveIndexes()[:block.ActiveCount] {
		item, ok := floor.At(index)
		if !ok {
			continue
		}

		block.Records = append(block.Records, persist.ItemSaveFromEntities(item).Encode(referenceMode))
	}

	return &block
}

func readTapeFixture(t *testing.T) []byte {
	t.Helper()

	body, err := os.ReadFile(filepath.Clean(tapePinFixturePath))
	if err != nil {
		t.Fatalf("read committed tape: %v", err)
	}

	raw, err := testsupport.DecodeXXD(body)
	if err != nil {
		t.Fatalf("decode committed tape: %v", err)
	}

	return raw
}

// referenceBlockWords reads the reference block's derived words off the committed
// save through the production import.
func referenceBlockWords(t *testing.T) persist.PlayerBlockWords {
	t.Helper()

	words := referenceSource(t).Span().Words

	if words.AFNum == 0 {
		t.Fatal("the reference block carries no _pAFNum: the import decoded nothing")
	}

	return words
}
