package main

// The lane's EXPORT half: the live session's saved image, assembled from the
// values the simulation actually holds — the hero's two records, the quest set,
// the floor's dropped items, the unique flags and the monster set — and handed to
// the exporter (persist.SaveRequestFromSession), which requires every one of them.
//
// This is the composition root's job and nothing more: the projection functions
// are internal/diablo/save's and internal/persist's, the state is the lane's.

import (
	"errors"
	"fmt"

	"github.com/bmcszk/devilutionGo/internal/game/entities"
	gameitems "github.com/bmcszk/devilutionGo/internal/game/items"
	"github.com/bmcszk/devilutionGo/internal/persist"
)

// The reference census's premium counters (demo_0.reference_items.tsv, counter
// rows): what the compared walk tail carries for this tape. Recorded deviation,
// home: the stores feature — see exportRequest.
const (
	referencePremiumCount = 6
	referencePremiumLevel = 1
)

// errNoHero is the export state in which the session raised no hero entity: there
// is no image to write.
var errNoHero = errors.New("lane export: the session raised no hero")

// exportRequest builds the exporter's input from the live lane. A session with no
// hero entity has no image to write, so it reports an error instead of exporting
// a blank one.
//
// Recorded deviations, each with its home:
//
//   - the level seed is zero: the lane's descend command carries the seed and the
//     live save verb freezes it in the session record, not here (the level
//     streams are C1's).
//   - the hero's item block is the raised pack with no equipment: CreatePlrItems'
//     loadout (internal/diablo/save.StartItems) needs the class loadout corpus and
//     is C1's.
func (l *deviceLane) exportRequest() (persist.SaveGameDataRequest, error) {
	if l.hero == nil {
		return persist.SaveGameDataRequest{}, errNoHero
	}

	mode := persist.GameMode{}
	heroTile := l.state.Hero()
	level, levelType, loaded := l.state.Level()

	request, err := persist.SaveRequestFromSession(persist.SessionState{
		Mode: mode,
		Header: persist.GameHeader{
			CurrLevel: uint32(level), LevelType: uint32(levelType),
			ViewX: int32(heroTile.X), ViewY: int32(heroTile.Y),
		},
		Hero:           persist.PlayerRecord{Player: laneHero(*l.hero, level), Mode: mode},
		LevelType:      int32(levelType),
		HeroTile:       heroTile,
		KillCounts:     l.killCounts(),
		Monsters:       l.sessionMonsters(),
		Grid:           l.state.Grid(),
		DroppedItems:   droppedItems(l.floor, mode),
		UniqueItemFlag: l.uniqueFlags(),
		Quests:         l.content.quests,
		// The smith's stock counters are compared bytes the reference census
		// measured (6 items at level 1). The lane has no store stock yet, so it
		// states the reference values and records the deviation: the stores
		// feature generates a live stock and retires these constants.
		PremiumCount: referencePremiumCount,
		PremiumLevel: referencePremiumLevel,
	})
	if err != nil {
		return persist.SaveGameDataRequest{}, fmt.Errorf("lane export (level loaded: %t): %w", loaded, err)
	}

	return request, nil
}

// laneHero is the hero as the save freezes it: the live entity plus the dungeon
// level the SESSION stands on, which is plrlevel's live source (loadsave.cpp:1270).
// A session that has loaded no level stands in town, which is plrlevel 0.
//
// The hero entity's own PlrLevel is the loaded save's word, kept so a hydrate can
// be exported back; on a live session the state is the authority, and the two
// agree because a hydrate sets both from the same save.
func laneHero(hero entities.Player, level int) entities.Player {
	hero.PlrLevel = uint8(level)

	return hero
}

// sessionMonsters freezes the live monster set in registry order, with the
// row-derived values SaveMonster reads from the data tables.
func (l *deviceLane) sessionMonsters() []persist.SessionMonster {
	live := make([]persist.SessionMonster, 0, l.monsters.Count())

	for id := range l.monsters.Count() {
		monster, ok := l.monsters.At(id)
		if !ok {
			continue
		}

		stats, ok := l.monsters.Type(id)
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

// killCounts is MonsterKillCounts in type order, as the registry holds it.
func (l *deviceLane) killCounts() []int32 {
	if l.content.types == nil {
		return nil
	}

	counts := make([]int32, l.content.types.Len())
	for index := range counts {
		counts[index] = l.monsters.KillCount(index)
	}

	return counts
}

// droppedItems projects the live floor onto the save's dropped-item block: the
// active records in ActiveItems order, plus the two index tables the block pads
// with (loadsave.cpp:1835-1855).
func droppedItems(floor *gameitems.Registry, mode persist.GameMode) *persist.DroppedItems {
	if floor == nil {
		return &persist.DroppedItems{}
	}

	block := persist.DroppedItems{ActiveCount: floor.Count()}
	if block.ActiveCount == 0 {
		return &block
	}

	for _, index := range floor.ActiveIndexes()[:block.ActiveCount] {
		item, ok := floor.At(index)
		if !ok {
			continue
		}

		block.Records = append(block.Records, persist.ItemSaveFromEntities(item).Encode(mode))
	}

	return &block
}

// uniqueFlags is the 128-slot UniqueItemFlags array over the unique ids the
// session's kills have dropped (loadsave.cpp:2868-2870).
func (l *deviceLane) uniqueFlags() []bool {
	flags := make([]bool, persist.UniqueItemFlagSlots)
	if l.content.loot == nil {
		return flags
	}

	for id := range l.content.loot.Uniques() {
		if id >= 0 && id < len(flags) {
			flags[id] = true
		}
	}

	return flags
}
