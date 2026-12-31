package cursor

import (
	"github.com/bmcszk/devilutionGo/internal/game/items"
	"github.com/bmcszk/devilutionGo/internal/game/monsters"
	"github.com/bmcszk/devilutionGo/internal/game/objects"
	"github.com/bmcszk/devilutionGo/internal/game/world"
)

// StateProbe is the PRODUCTION cursor probe over a live session: the monster
// registry answers the selection words and the session grid's own dFlags answer
// the light gate (IsTileLit, levels/dun_tile_data.hpp:214-217).
//
// It is what the live click path builds. The registry is the game layer's own
// monster set (internal/game/monsters), so the probe reads the same slots the AI
// and the attack path read — one monster array, one answer.
type StateProbe struct {
	state    *world.State
	registry *monsters.Registry
	floor    *items.Registry
	objects  *objects.Registry
}

// NewStateProbe builds the production probe over a session grid and the monster
// registry living on it.
func NewStateProbe(state *world.State, registry *monsters.Registry) *StateProbe {
	return &StateProbe{state: state, registry: registry}
}

// WithItems binds the floor item registry the item probe reads.
func (p *StateProbe) WithItems(floor *items.Registry) *StateProbe {
	p.floor = floor
	return p
}

// WithObjects binds the object registry the object probe reads.
func (p *StateProbe) WithObjects(reg *objects.Registry) *StateProbe {
	p.objects = reg
	return p
}

// ObjectAt resolves the object covering tile and its selection region.
func (p *StateProbe) ObjectAt(tile world.Tile) (ObjectSelection, bool) {
	if p.objects == nil {
		return ObjectSelection{}, false
	}
	id, ok := p.objects.IDAt(tile)
	if !ok {
		return ObjectSelection{}, false
	}
	obj, ok := p.objects.At(id)
	if !ok {
		return ObjectSelection{}, false
	}
	return ObjectSelection{ID: id, Region: obj.SelectionRegion}, true
}

// ItemAt resolves the floor item on a tile and its selection region.
func (p *StateProbe) ItemAt(tile world.Tile) (ItemSelection, bool) {
	if p.floor == nil || !world.InDungeonBounds(tile.X, tile.Y) {
		return ItemSelection{}, false
	}
	idx := p.state.Grid().Occupancy.Item[tile.Y][tile.X]
	if idx <= 0 {
		return ItemSelection{}, false
	}
	item, ok := p.floor.At(idx - 1)
	if !ok {
		return ItemSelection{}, false
	}
	return ItemSelection{ID: idx - 1, Region: item.SelectionRegion}, true
}

// MonsterAt is the selection half of the probe: the monster standing on the
// tile, its type row's selection region and whether it is selectable at all
// (IsValidMonsterForSelection, cursor.cpp:70-78).
//
// A tile with no monster answers ok=false; a monster with no life or a player's
// minion answers ok=true with Selectable=false, so a caller's probe order stays
// readable.
func (p *StateProbe) MonsterAt(tile world.Tile) (Selection, bool) {
	id, ok := p.state.MonsterOccupantAt(tile)
	if !ok {
		return Selection{}, false
	}

	selection := Selection{ID: id, Selectable: p.selectable(id)}

	if spec, ok := p.registry.Type(id); ok {
		selection.Region = spec.SelectionRegion
	}

	return selection, true
}

// MonsterTargetable reports whether the selected monster still exists, is selectable, and stands on a lit tile.
func (p *StateProbe) MonsterTargetable(id int) bool {
	monster, ok := p.registry.At(id)
	if !ok || !p.selectable(id) {
		return false
	}

	return p.TileLit(world.Tile{X: monster.Position.Tile.X, Y: monster.Position.Tile.Y})
}

// TileLit is IsTileLit (levels/dun_tile_data.hpp:214-217): the tile is in the
// dungeon and a reveal has raised DungeonFlag::Lit on it.
func (p *StateProbe) TileLit(tile world.Tile) bool {
	return p.state.Grid().IsTileLit(tile.X, tile.Y)
}

// selectable is IsValidMonsterForSelection (cursor.cpp:70-78): a monster with no
// life and a player's minion are not selectable.
//
// The hidden clause (MFLAG_HIDDEN, :73-74) has no producer in the session — no
// behaviour sets it and the entity carries no such word yet — so it is recorded
// as a gap rather than restated against a field that does not exist.
func (p *StateProbe) selectable(id int) bool {
	monster, ok := p.registry.At(id)
	if !ok {
		return false
	}

	if !p.registry.Alive(id) || monster.Summoned {
		return false
	}

	return true
}
