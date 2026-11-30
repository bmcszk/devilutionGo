package ai

import (
	"github.com/bmcszk/devilutionGo/internal/game/entities"
	"github.com/bmcszk/devilutionGo/internal/game/world"
)

// DirOK is DirOK (monster.cpp:4365-4392): whether the monster may step one tile
// in the given direction. It tests three things in upstream's order — the corner
// rules (IsRelativeMoveOK), the leash a leashed minion carries, and the pack-size
// rule a leader with leashed minions carries — and consumes NO roll, because it is
// a pure predicate.
func DirOK(s *State, monster *entities.Monster, direction int8) bool {
	origin := monster.Position.Tile
	future := StepTile(origin, direction)

	if !IsRelativeMoveOK(s, monster, origin, direction) {
		return false
	}

	switch monster.LeaderRelation {
	case LeaderLeashed:
		return withinLeash(s, monster, future)
	case LeaderSeparated, LeaderNone:
	default:
		// An unknown relation byte is not a leash: the pack rules below cannot
		// apply, so the step passes on the corner rules alone.
		return true
	}

	return packSizeAllows(s, monster, future)
}

// IsRelativeMoveOK is IsRelativeMoveOK (monster.cpp:3125-3155): the destination is
// in the dungeon and free, and a cardinal step's two flanking corners are not
// solid. The diagonal directions have no corner rule upstream, so they pass on the
// destination test alone.
func IsRelativeMoveOK(s *State, monster *entities.Monster, origin Point, direction int8) bool {
	future := StepTile(origin, direction)

	if !InDungeon(future) || !IsTileAvailable(s, monster, future) {
		return false
	}

	return cornersClear(s, origin, direction)
}

// IsTileAvailable is the monster-aware half of IsTileAvailable
// (monster.cpp:4692-4698): the base tile is free and the tile is not covered by a
// damaging wall the monster fears. The missile-wall half has no source in this
// port's grid, so the base test is the whole rule here.
func IsTileAvailable(s *State, _ *entities.Monster, tile Point) bool {
	return s.World.MonsterStep(Tile(tile))
}

// InDungeon is InDungeonBounds (point.hpp).
func InDungeon(p Point) bool { return world.InDungeonBounds(p.X, p.Y) }

// SetLeader binds a minion to its leader, which the placement rules do when a pack
// is scattered (PlaceGroup's leash bookkeeping).
func SetLeader(_ *State, minion *entities.Monster, leader int, relation uint8) {
	minion.Leader = uint8(leader)
	minion.LeaderRelation = relation
}

// FollowTheLeader is FollowTheLeader (monster.cpp:1678-1694): a leashed minion
// inherits its leader's tile as its own "last seen" and one tick less of activity,
// so a pack stays alert together.
func FollowTheLeader(s *State, monster *entities.Monster) {
	if monster.LeaderRelation != LeaderLeashed {
		return
	}

	leader, ok := s.MonsterAt(int(monster.Leader))
	if !ok {
		return
	}

	if leader.ActiveForTicks > monster.ActiveForTicks {
		monster.Position.Last = leader.Position.Tile
		monster.ActiveForTicks = leader.ActiveForTicks - 1
	}
}

// GroupUnity is GroupUnity (monster.cpp:1700-1730): the pack-cohesion law.
//
// A minion that loses line-of-sight to its leader separates (and its leader's pack
// shrinks); a separated minion that regains the line AND comes within three tiles
// is leashed again (and the pack grows). A leashed minion then hands its own
// alertness back to its leader.
//
// NOTE: the draft's "GroupMass" does not exist upstream — this, FollowTheLeader and
// the leash in DirOK are the three functions the group law is made of.
func GroupUnity(s *State, monster *entities.Monster) {
	if monster.LeaderRelation == LeaderNone {
		return
	}

	leader, ok := s.MonsterAt(int(monster.Leader))
	if !ok {
		return
	}

	updateRelation(s, monster, leader)

	if monster.LeaderRelation != LeaderLeashed {
		return
	}

	if monster.ActiveForTicks > leader.ActiveForTicks {
		leader.Position.Last = monster.Position.Tile
		leader.ActiveForTicks = monster.ActiveForTicks - 1
	}
}

// withinLeash is DirOK's leashed-minion arm (monster.cpp:4372-4376): the step must
// stay strictly inside the leash radius of the leader's future position.
func withinLeash(s *State, monster *entities.Monster, future Point) bool {
	leader, ok := s.MonsterAt(int(monster.Leader))
	if !ok {
		return true
	}

	return Distance(future, leader.Position.Future) < s.Profile.LeashRadius
}

// packSizeAllows is DirOK's leader arm (monster.cpp:4377-4392): a leader may not
// walk out from under its own pack, so the step must keep exactly packSize leashed
// minions inside the 7x7 window around the future position.
func packSizeAllows(s *State, monster *entities.Monster, future Point) bool {
	if !hasLeashedMinions(s, monster) {
		return true
	}

	return countLeashedAround(s, monster, future) == int(monster.PackSize)
}

// updateRelation is the separation/reunion half of GroupUnity
// (monster.cpp:1710-1720).
func updateRelation(s *State, monster, leader *entities.Monster) {
	if !s.World.LineNotSolid(monster.Position.Tile, leader.Position.Future) {
		separate(monster, leader)

		return
	}

	if monster.LeaderRelation == LeaderSeparated &&
		Distance(monster.Position.Tile, leader.Position.Future) < s.Profile.LeashRadius {
		reunite(monster, leader)
	}
}

// separate is the lost-line arm: the minion leaves the pack and the pack shrinks.
func separate(minion, leader *entities.Monster) {
	if minion.LeaderRelation != LeaderLeashed {
		return
	}

	if leader.PackSize > 0 {
		leader.PackSize--
	}

	minion.LeaderRelation = LeaderSeparated
}

// reunite is the regained-line arm: the minion rejoins and the pack grows.
func reunite(minion, leader *entities.Monster) {
	leader.PackSize++
	minion.LeaderRelation = LeaderLeashed
}

// countLeashedAround counts the leashed minions of monster inside the 7x7 window
// around tile (monster.cpp:4378-4391).
func countLeashedAround(s *State, monster *entities.Monster, tile Point) int {
	id := monsterID(s, monster)
	count := 0

	for x := tile.X - 3; x <= tile.X+3; x++ {
		for y := tile.Y - 3; y <= tile.Y+3; y++ {
			if isLeashedMinionOf(s, world.Tile{X: x, Y: y}, id) {
				count++
			}
		}
	}

	return count
}

// isLeashedMinionOf reports whether the tile hosts a leashed minion of leader id.
func isLeashedMinionOf(s *State, tile world.Tile, leader int) bool {
	minion, ok := s.Occupant(tile)
	if !ok {
		return false
	}

	other, known := s.MonsterAt(minion)

	return known && other.LeaderRelation == LeaderLeashed && int(other.Leader) == leader
}

// hasLeashedMinions reports whether the monster leads any leashed minion.
func hasLeashedMinions(s *State, monster *entities.Monster) bool {
	if monster.PackSize == 0 {
		return false
	}

	id := monsterID(s, monster)

	for _, other := range s.Active() {
		minion, ok := s.MonsterAt(other)
		if !ok {
			continue
		}

		if minion.LeaderRelation == LeaderLeashed && int(minion.Leader) == id {
			return true
		}
	}

	return false
}

// monsterID resolves a monster pointer to its slot id.
func monsterID(s *State, monster *entities.Monster) int {
	for _, id := range s.Active() {
		if candidate, ok := s.MonsterAt(id); ok && candidate == monster {
			return id
		}
	}

	return -1
}

// cornersClear is the direction switch of IsRelativeMoveOK (monster.cpp:3131-3149).
func cornersClear(s *State, origin Point, direction int8) bool {
	switch direction {
	case DirEast:
		return !s.World.Solid(Tile(StepTile(origin, DirSouthEast)))
	case DirWest:
		return !s.World.Solid(Tile(StepTile(origin, DirSouthWest)))
	case DirNorth:
		return !s.World.Solid(Tile(StepTile(origin, DirNorthEast))) &&
			!s.World.Solid(Tile(StepTile(origin, DirNorthWest)))
	case DirSouth:
		return !s.World.Solid(Tile(StepTile(origin, DirSouthWest))) &&
			!s.World.Solid(Tile(StepTile(origin, DirSouthEast)))
	default:
		return true
	}
}
