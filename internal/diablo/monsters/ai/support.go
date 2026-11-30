package ai

import (
	"github.com/bmcszk/devilutionGo/internal/game/entities"
	"github.com/bmcszk/devilutionGo/internal/game/monsters/ai"
	"github.com/bmcszk/devilutionGo/internal/game/world"
)

// fixedShift is the Fixed26_6 hit-point scale: one whole point is 1 << 6 raw units
// (engine/fixed_point.hpp).
const fixedShift = 6

// rallyCoin is FallenAi's `FlipCoin(4)` (monster.cpp:2341): ONE draw of 4, true on
// zero.
func rallyCoin(s *ai.State) bool { return s.Rnd(4) == 0 }

// fallenAt resolves the monster standing on a tile whose behaviour is Fallen.
func fallenAt(s *ai.State, x, y int) (*entities.Monster, bool) {
	id, ok := s.Occupant(world.Tile{X: x, Y: y})
	if !ok {
		return nil, false
	}

	return fallenMonster(s, id)
}

// liveFallenAt resolves the LIVE monster standing on a tile whose behaviour is
// Fallen, which is what M_FallenFear affects (monster.cpp:4465-4467).
func liveFallenAt(w ai.World, registry *ai.Monsters, x, y int) (*entities.Monster, bool) {
	id, ok := w.Occupant(world.Tile{X: x, Y: y})
	if !ok {
		return nil, false
	}

	monster, ok := registry.At(id)
	if !ok || !registry.Alive(id) {
		return nil, false
	}

	if !isFallen(registry, id) {
		return nil, false
	}

	return monster, true
}

// fallenMonster reports whether the monster id has the Fallen behaviour.
func fallenMonster(s *ai.State, id int) (*entities.Monster, bool) {
	monster, ok := s.MonsterAt(id)
	if !ok || !isFallen(s.Registry, id) {
		return nil, false
	}

	return monster, true
}

// isFallen reports whether a monster's type row carries the Fallen behaviour tag.
func isFallen(registry *ai.Monsters, id int) bool {
	spec, ok := registry.Type(id)

	return ok && spec.Behaviour == BehaviourFallen
}

// levelOf is a Fallen's own level, the `monster.data().level` M_FallenFear's run
// distance subtracts from (monster.cpp:4469).
func levelOf(registry *ai.Monsters, monster *entities.Monster) int {
	id := monsterSlot(registry, monster)
	if id < 0 {
		return 0
	}

	spec, ok := registry.Type(id)
	if !ok {
		return 0
	}

	return spec.Level
}

// monsterSlot resolves a monster pointer to its registry id.
func monsterSlot(registry *ai.Monsters, monster *entities.Monster) int {
	for _, id := range registry.ActiveIDs() {
		if candidate, ok := registry.At(id); ok && candidate == monster {
			return id
		}
	}

	return -1
}
