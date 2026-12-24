package world

// MonsterView answers whether the monster the grid stores on a tile is still
// alive. It is a consumer-defined seam: the diablo layer fills it with its
// monster registry, so this layer learns liveness without importing the entity
// (ADR-008).
type MonsterView interface {
	// MonsterAt reports the monster's liveness, ok=false for an id the view
	// does not know.
	MonsterAt(id int) (alive, ok bool)
}

// OccupyMonsterCell writes one tile's monster cell the way Monster::occupyTile
// does for a STANDING monster (monster.cpp:5045-5050, isMoving = false): the
// monster's id + 1, positive.
func (g *Grid) OccupyMonsterCell(id int, tile Tile) {
	g.writeMonsterCell(id, tile, 1)
}

// OccupyMonsterCellMoving writes one tile's monster cell the way Monster::occupyTile
// does for a monster IN FLIGHT (monster.cpp:5045-5050, isMoving = true): the
// monster's id + 1, NEGATED — upstream's "crossing this tile right now" marker.
func (g *Grid) OccupyMonsterCellMoving(id int, tile Tile) {
	g.writeMonsterCell(id, tile, -1)
}

// writeMonsterCell is the shared cell write; sign is +1 standing, -1 in flight.
func (g *Grid) writeMonsterCell(id int, tile Tile, sign int32) {
	if !InDungeonBounds(tile.X, tile.Y) {
		return
	}

	g.Occupancy.Monster[tile.Y][tile.X] = sign * int32(id+1)
}

// OccupyMonsterCell writes one tile's monster cell through the session grid.
func (s *State) OccupyMonsterCell(id int, tile Tile) {
	s.grid.OccupyMonsterCell(id, tile)
	s.markWalkability()
}

// OccupyMonsterCellMoving writes one tile's in-flight monster cell through the
// session grid.
func (s *State) OccupyMonsterCellMoving(id int, tile Tile) {
	s.grid.OccupyMonsterCellMoving(id, tile)
	s.markWalkability()
}

// OccupyMonster writes one monster's occupancy onto the tile it stands on —
// Monster::occupyTile (monster.cpp:5045-5050). Upstream stores the id + 1 in
// dMonster so 0 means "no monster"; a negative value marks a monster in flight
// (isMoving), written by OccupyMonsterCellMoving. It reports false when the
// tile is outside the dungeon or already holds a monster, so a placement can
// never overwrite another monster the way `dMonster[tile] = id` would.
func (g *Grid) OccupyMonster(id int, tile Tile) bool {
	if !InDungeonBounds(tile.X, tile.Y) || g.Occupancy.Monster[tile.Y][tile.X] != 0 {
		return false
	}

	g.Occupancy.Monster[tile.Y][tile.X] = int32(id + 1)

	return true
}

// ReleaseMonster clears the occupancy M_ClearSquares clears (monster.cpp:3948-3955):
// the cell holds this monster's id + 1, so a release of an id that stands
// elsewhere changes nothing. It reports whether a cell was cleared.
func (g *Grid) ReleaseMonster(id int, tile Tile) bool {
	if !InDungeonBounds(tile.X, tile.Y) {
		return false
	}
	cell := g.Occupancy.Monster[tile.Y][tile.X]
	if cell != int32(id+1) && cell != -int32(id+1) {
		return false
	}

	g.Occupancy.Monster[tile.Y][tile.X] = 0

	return true
}

// OccupyMonster writes one monster's occupancy through the session grid, so the
// diablo layer's registry needs no grid handle of its own.
func (s *State) OccupyMonster(id int, tile Tile) bool {
	ok := s.grid.OccupyMonster(id, tile)
	if ok {
		s.markWalkability()
	}
	return ok
}

// ReleaseMonster clears one monster's occupancy through the session grid
// (M_ClearSquares, monster.cpp:3948-3955).
func (s *State) ReleaseMonster(id int, tile Tile) bool {
	ok := s.grid.ReleaseMonster(id, tile)
	if ok {
		s.markWalkability()
	}
	return ok
}

// MonsterIDAt implements the registry's tile query through the session grid.
func (s *State) MonsterIDAt(tile Tile) (id int, ok bool) { return s.grid.MonsterIDAt(tile) }

// MonsterIDAt resolves dMonster at a tile to the 0-based monster id, ok=false
// when the tile holds no monster (dMonster == 0) or lies outside the dungeon.
func (g *Grid) MonsterIDAt(tile Tile) (id int, ok bool) {
	if !InDungeonBounds(tile.X, tile.Y) {
		return 0, false
	}

	cell := g.Occupancy.Monster[tile.Y][tile.X]
	if cell <= 0 {
		// 0 is empty; a negative cell is a monster IN FLIGHT into this tile (the
		// marker WalkInDirection writes, monster.cpp:5045-5050), which has no
		// standing occupant here — the walk's arrival promotes it to positive.
		return 0, false
	}

	return int(cell) - 1, true
}

// MonsterOccupantAt resolves dMonster by absolute value, so an in-flight negative
// cell still names its monster (cursor.cpp:85-87 TrySelectMonster).
func (g *Grid) MonsterOccupantAt(tile Tile) (int, bool) {
	if !InDungeonBounds(tile.X, tile.Y) {
		return 0, false
	}
	cell := g.Occupancy.Monster[tile.Y][tile.X]
	if cell == 0 {
		return 0, false
	}
	if cell < 0 {
		cell = -cell
	}
	return int(cell) - 1, true
}

// MonsterOccupantAt resolves dMonster through the session grid, sign ignored.
func (s *State) MonsterOccupantAt(tile Tile) (int, bool) { return s.grid.MonsterOccupantAt(tile) }

// RegionAt is dTransVal[x][y], the tile's transparency region id
// (monster.cpp:700, :343: two tiles share a room when their ids agree).
func (g *Grid) RegionAt(tile Tile) int8 {
	if !InDungeonBounds(tile.X, tile.Y) {
		return 0
	}

	return g.Trans[tile.Y][tile.X]
}

// SetRegion writes one tile's transparency region, the way the level
// generator's InitTrans passes fill dTransVal.
func (g *Grid) SetRegion(tile Tile, region int8) {
	if !InDungeonBounds(tile.X, tile.Y) {
		return
	}

	g.Trans[tile.Y][tile.X] = region
}

// RegionAt is dTransVal[x][y] through the session grid, so the Diablo layer's
// composition root needs no grid handle of its own.
func (s *State) RegionAt(tile Tile) int8 { return s.grid.RegionAt(tile) }

// CanPlaceMonster ports CanPlaceMonster (monster.cpp:282-290): the tile is
// inside the dungeon, holds no monster, holds no player, is not visible, is not
// a set piece and is not otherwise occupied (solid or object-bearing).
//
// The dTransVal region check upstream applies on top of this belongs to
// PlaceGroup's scatter (monster.cpp:343), which reads the grid's region through
// RegionAt — the place verb itself has no region clause, exactly as upstream.
func (s *State) CanPlaceMonster(tile Tile) bool {
	if !InDungeonBounds(tile.X, tile.Y) {
		return false
	}

	if s.grid.Occupancy.Monster[tile.Y][tile.X] != 0 {
		return false
	}

	// dPlayer holds the hero's tile (setHero mirrors it): monster.cpp:285
	// refuses a tile a player stands on.
	if s.grid.Occupancy.Player[tile.Y][tile.X] != 0 {
		return false
	}

	flags := s.grid.Flags[tile.Y][tile.X]
	if flags&FlagVisible != 0 || flags&FlagPopulated != 0 {
		return false
	}

	return !s.grid.tileOccupied(tile)
}

// tileOccupied ports IsTileOccupied's tile half (tile_properties.cpp:44-60): a
// solid tile or one an object stands on is occupied.
func (g *Grid) tileOccupied(tile Tile) bool {
	return g.IsTileSolid(tile.X, tile.Y) || g.FindObjectAtPosition(tile.X, tile.Y) != nil
}

// monsterAlive reports whether the monster standing on tile still has life. A
// session with no MonsterView wired cannot prove a monster dead, so it answers
// false: the tile stays blocked (player.cpp:3106).
func (s *State) monsterAlive(tile Tile) bool {
	id, ok := s.grid.MonsterIDAt(tile)
	if !ok {
		return false
	}

	if s.monsters == nil {
		return false
	}

	alive, known := s.monsters.MonsterAt(id)

	return known && alive
}
