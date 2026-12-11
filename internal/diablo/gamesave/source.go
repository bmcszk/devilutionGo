package gamesave

import (
	"fmt"

	"github.com/bmcszk/devilutionGo/internal/diablo/levels"
	"github.com/bmcszk/devilutionGo/internal/game/entities"
	"github.com/bmcszk/devilutionGo/internal/game/items"
	"github.com/bmcszk/devilutionGo/internal/game/monsters"
	"github.com/bmcszk/devilutionGo/internal/game/session"
	"github.com/bmcszk/devilutionGo/internal/game/world"
	"github.com/bmcszk/devilutionGo/internal/persist"
)

// Source is the session.LoadSource over one game stream: the import the tape
// boot and the parity pin both hydrate from, so the session a tape plays is the
// reference save's and not an empty one.
type Source struct {
	span GameSpan
	// image is the level's world-tile image when the source was built with one
	// (NewImageSource); nil keeps the flat image spanLayout returns.
	image *world.LevelLayout
}

// NewSource decodes the stream and returns the source that serves it. A stream
// that cannot be decoded is an error here, never an empty session later.
func NewSource(entry []byte, mode persist.GameMode) (Source, error) {
	span, err := ReadGameSpan(entry, mode)
	if err != nil {
		return Source{}, err
	}

	return Source{span: span}, nil
}

// NewImageSource decodes the stream and returns the source that serves it WITH
// the level the save was played in: the image LevelImage rebuilds from the
// save's own seeds plus the retail level records. It is the boot a session needs
// to walk the real dungeon; NewSource is the same decode with the flat image the
// level-image deviation records.
func NewImageSource(
	entry []byte, mode persist.GameMode, seeds persist.LevelSeeds, quests levels.Quests, assets LevelAssets,
) (Source, error) {
	source, err := NewSource(entry, mode)
	if err != nil {
		return Source{}, err
	}

	image, err := source.span.LevelImage(seeds, quests, assets)
	if err != nil {
		return Source{}, err
	}

	source.image = image

	return source, nil
}

// Span is the decoded stream, for a caller that compares blocks the hydrate verb
// does not own (the smith's counters, the automap words).
func (s Source) Span() GameSpan { return s.span }

// Loaded implements session.LoadSource: the decoded save projected onto the
// three layers the hydrate verb writes. It is pure — the same bytes give the same
// value — and ok=false when a record cannot be decoded.
func (s Source) Loaded() (session.Loaded, bool) {
	live, err := s.decodeMonsters()
	if err != nil {
		return session.Loaded{}, false
	}

	floor, err := s.decodeFloor()
	if err != nil {
		return session.Loaded{}, false
	}

	return session.Loaded{
		World:    s.span.world(s.image),
		Monsters: monsters.LoadedMonsters{Monsters: live, KillCounts: s.span.KillCounts},
		Floor:    items.LoadedFloor{Items: floor, Tiles: floorTiles(s.span.ItemCells)},
		Hero:     s.hero(),
	}, true
}

// hero is the entity the block carries, as the session keeps it for the export
// and the formulas that read it.
func (s Source) hero() *entities.Player {
	player := s.span.Player

	return &player
}

// decodeMonsters decodes every SaveMonster image in block order.
func (s Source) decodeMonsters() ([]entities.Monster, error) {
	live := make([]entities.Monster, 0, len(s.span.MonsterRecords))

	for i, record := range s.span.MonsterRecords {
		monster, _, err := persist.DecodeMonsterSave(record)
		if err != nil {
			return nil, fmt.Errorf("gamesave: monster record %d: %w", i, err)
		}

		live = append(live, monster)
	}

	return live, nil
}

// decodeFloor decodes every dropped-item record in SaveDroppedItems order.
func (s Source) decodeFloor() ([]entities.Item, error) {
	live := make([]entities.Item, 0, s.span.DroppedItems.ActiveCount)

	for i, record := range s.span.DroppedItems.Records {
		save, err := persist.DecodeItemSave(record, s.span.Mode)
		if err != nil {
			return nil, fmt.Errorf("gamesave: dropped item %d: %w", i, err)
		}

		live = append(live, persist.ItemFromSave(save))
	}

	return live, nil
}

// world projects the span's world half onto the session's loaded state.
//
// Recorded deviations, each with its home:
//   - a Source built without an image keeps a flat, all-walkable floor: the save
//     format carries no dPiece grid (memory_map/game.txt has no piece row), so
//     the geometry has to be REBUILT from the save's seed words (LevelImage,
//     the upstream CreateLevel path) and a caller that passes none walks the
//     flat image — a layout that decides nothing about the exported bytes, which
//     is why the export pins stay put;
//   - CorpseGrid is left unset: the world grid carries no corpse array yet, so a
//     loaded session has nowhere to put the save's dCorpse (home: the corpse
//     slice);
//   - the light grids ARE restored: dPreLight and the automap view ride the span
//     (loadsave.cpp:2640-2649) and dLight is the hydrate's recompute from them
//     (:2650-2652), never the stream's dLight bytes;
//   - LevelSeed carries the stream's FIRST DungeonSeeds word, not
//     DungeonSeeds[currlevel]: the exporter writes that one word back at index 0
//     (persist's levelSeeds), so the round-trip pin needs the loaded value there.
//     The level's own seed word is what LevelImage regenerates from (the
//     per-level table), and closing this last gap is the exporter's per-level
//     seed table — the zero-tick export pin's `game.levelSeeds.DungeonSeeds` rows.
func (s GameSpan) world(image *world.LevelLayout) world.LoadedState {
	if image == nil {
		image = spanLayout()
	}

	return world.LoadedState{
		Level:           int(s.Header.CurrLevel),
		LevelType:       int(s.Header.LevelType),
		LevelSeed:       s.Seed,
		HeroTile:        world.Tile{X: s.Player.Position.Tile.X, Y: s.Player.Position.Tile.Y},
		Lay:             image,
		Flags:           s.Flags,
		Monsters:        s.MonsterCells,
		Items:           s.ItemCells,
		Objects:         narrowCells(s.ObjectCells),
		PreLights:       s.PreLights,
		AutomapView:     s.AutomapView,
		HeroLightRadius: uint8(s.Player.LightRad),
		KillCounts:      s.KillCounts,
	}
}

// spanLayout is the flat, all-walkable level image a source without one serves:
// one piece id, no SOL flags.
func spanLayout() *world.LevelLayout {
	piece := make([]int, world.SizeX*world.SizeY)

	return &world.LevelLayout{Piece: piece, SOL: []byte{0}}
}

// floorTiles is where each dropped item lies, from the save's own dItem grid: a
// cell holding index+1 is item index (items.cpp:100).
func floorTiles(itemCells []uint8) []world.Tile {
	tiles := make([]world.Tile, persist.MaxItems)
	seen := make([]bool, persist.MaxItems)

	for cell, value := range itemCells {
		recordFloorTile(tiles, seen, cell, value)
	}

	out := make([]world.Tile, 0, len(tiles))

	for i, tile := range tiles {
		if seen[i] {
			out = append(out, tile)
		}
	}

	return out
}

// recordFloorTile records one dItem cell's item index and tile, once per index.
func recordFloorTile(tiles []world.Tile, seen []bool, cell int, value uint8) {
	if value == 0 {
		return
	}

	index := int(value) - 1
	if index < 0 || index >= len(tiles) || seen[index] {
		return
	}

	tiles[index] = world.Tile{X: cell % world.SizeX, Y: cell / world.SizeX}
	seen[index] = true
}

// narrowCells narrows a byte grid to int8 cells, the width dObject is written in
// (loadsave.cpp:2896-2898).
func narrowCells(cells []uint8) []int8 {
	out := make([]int8, len(cells))

	for i, cell := range cells {
		out[i] = int8(cell)
	}

	return out
}
