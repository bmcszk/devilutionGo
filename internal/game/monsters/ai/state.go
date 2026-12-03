package ai

import (
	"github.com/bmcszk/devilutionGo/internal/game/entities"
	"github.com/bmcszk/devilutionGo/internal/game/kernel"
	"github.com/bmcszk/devilutionGo/internal/game/monsters"
	"github.com/bmcszk/devilutionGo/internal/game/world"
)

var (
	// dirHalfSouthEast is the mx >= 0 branch's answers.
	dirHalfSouthEast = dirHalf{axisMajor: DirSouth, sideways: DirEast, diagonal: DirSouthEast}
	// dirHalfNorthWest is the mx < 0 branch's answers.
	dirHalfNorthWest = dirHalf{axisMajor: DirWest, sideways: DirNorth, diagonal: DirNorthWest}
)

// State is one monster's AI view of the world plus its own slot: the driver
// builds one per tick, so a behaviour never reaches for a global.
//
// The fields are the game-independent half of what upstream's monster.cpp globals
// hold: the registry (the monster array), the world surface, the roll source and
// the content profile. Everything a behaviour writes goes through the kernel's
// helpers, so the mode machine stays the only writer of a stance.
type State struct {
	// World is the dungeon surface.
	World World
	// Registry is the live monster set: the entity array plus the id order.
	Registry *monsters.Registry
	// Rnd is the injected roll source.
	Rnd Rnd
	// Profile is the content pack's tuning.
	Profile Profile
	// Streams is the kernel's RNG bookkeeping. The driver needs it for the ONE
	// re-anchor upstream's ProcessMonsters makes — SetRndSeed(monster.aiSeed), a
	// gbIsMultiplayer-only lockstep aid (monster.cpp:4273-4278) — so a state
	// handed over with no book cannot re-anchor and draws the book's own sequence,
	// which is the single-player answer anyway.
	Streams *kernel.Streams
	// Flags is the game mode the per-tick re-anchor is gated on: SimFlags.Multiplayer
	// is gbIsMultiplayer. The zero flags are the single-player tape.
	Flags SimFlags
}

// SimFlags is the mode word the AI gate reads: the one flag the driver needs is
// gbIsMultiplayer, which the diablo layer's enums.SimFlags also carries. It is
// restated here because the game layer may not import the diablo layer (ADR-008).
type SimFlags struct {
	// Multiplayer is gbIsMultiplayer.
	Multiplayer bool
}

// Monsters is the monster-set the strategies read and the walk primitives write.
type Monsters = monsters.Registry

// dirHalf is one branch of GetDirection: the three answers a half-plane picks
// once the two sharp wedges have not returned.
type dirHalf struct {
	axisMajor int8 // South / West
	sideways  int8 // East / North
	diagonal  int8 // SouthEast / NorthWest
}

// MonsterAt resolves a monster by id.
func (s *State) MonsterAt(id int) (*entities.Monster, bool) { return s.Registry.At(id) }

// Active returns the live monster ids in placement (id) order — upstream's
// ActiveMonsters list, which the driver iterates.
func (s *State) Active() []int { return s.Registry.ActiveIDs() }

// Occupant resolves the monster id standing on a tile, ok=false for an empty tile
// and for a tile whose cell is negative (a monster in flight).
func (s *State) Occupant(tile world.Tile) (int, bool) {
	if s.World != nil {
		return s.World.Occupant(tile)
	}

	return s.Registry.OccupantAt(tile)
}

// CorpseAt reports whether a corpse lies on the tile, through the world's corpse
// view. A world with no corpse surface reports none.
func (s *State) CorpseAt(tile world.Tile) bool {
	view, ok := s.World.(CorpseView)
	if !ok {
		return false
	}

	return view.CorpseAt(tile)
}

// Region is dTransVal at a tile.
func (s *State) Region(tile Point) int8 {
	if s.World == nil {
		return 0
	}

	return s.World.Region(tile)
}

// Visible is IsTileVisible at a tile.
func (s *State) Visible(tile Point) bool {
	if s.World == nil {
		return true
	}

	return s.World.Visible(tile)
}

// Left is Left(direction) (engine/direction.hpp:24-28): one step anticlockwise.
func Left(facing int8) int8 { return (facing + 7) % directionCount }

// Right is Right(direction) (engine/direction.hpp:31-35): one step clockwise.
func Right(facing int8) int8 { return (facing + 1) % directionCount }

// Opposite is Opposite(direction) (engine/direction.hpp:38-42): half a turn.
func Opposite(facing int8) int8 { return (facing + 4) % directionCount }

// Distance is upstream's WalkingDistance (engine/point.hpp:154-159): the larger
// axis gap, i.e. the number of diagonal steps between two tiles.
func Distance(a, b Point) int {
	dx, dy := a.X-b.X, a.Y-b.Y
	if dx < 0 {
		dx = -dx
	}

	if dy < 0 {
		dy = -dy
	}

	if dx > dy {
		return dx
	}

	return dy
}

// DistanceToEnemy is Monster::distanceToEnemy: the walking distance from the
// monster to the position its enemy will occupy.
func DistanceToEnemy(m *entities.Monster) int { return Distance(m.Position.Tile, m.EnemyPosition) }

// Tile converts an engine point to a world tile.
func Tile(p Point) world.Tile { return world.Tile{X: p.X, Y: p.Y} }

// PointOf converts a world tile to an engine point.
func PointOf(t world.Tile) Point { return Point{X: t.X, Y: t.Y} }

// DirectionDelta is DisplacementOf::fromDirection (engine/displacement.hpp:247-275):
// the per-axis step of one compass direction.
func DirectionDelta(direction int8) (deltaX, deltaY int) {
	switch direction {
	case DirSouth:
		return 1, 1
	case DirSouthWest:
		return 0, 1
	case DirWest:
		return -1, 1
	case DirNorthWest:
		return -1, 0
	case DirNorth:
		return -1, -1
	case DirNorthEast:
		return 0, -1
	case DirEast:
		return 1, -1
	case DirSouthEast:
		return 1, 0
	default:
		return 0, 0
	}
}

// StepTile returns the tile one step from origin in the given direction.
func StepTile(origin Point, direction int8) Point {
	deltaX, deltaY := DirectionDelta(direction)

	return Point{X: origin.X + deltaX, Y: origin.Y + deltaY}
}

// GetDirection is GetDirection (engine/point.hpp:246-280): the best-fit compass
// direction from start to destination. The `5*mx <= my*2` tests approximate
// tan(22.5 degrees), which is why it is not a plain arctangent; the two branches
// differ only in the three non-wedge answers they pick.
func GetDirection(start, destination Point) int8 {
	mx := destination.X - start.X
	my := destination.Y - start.Y

	if mx >= 0 {
		return directionInHalf(mx, my, dirHalfSouthEast)
	}

	return directionInHalf(-mx, my, dirHalfNorthWest)
}

// directionInHalf runs one GetDirection half-plane (engine/point.hpp:250-278).
// Both halves answer SouthWest and NorthEast for the same wedges; only the
// axis-major, sideways and diagonal answers differ.
func directionInHalf(mx, my int, half dirHalf) int8 {
	if my >= 0 {
		if 5*mx <= my*2 {
			return DirSouthWest
		}

		if 5*my <= mx*2 {
			return half.diagonal
		}

		return half.axisMajor
	}

	if 5*mx <= -my*2 {
		return DirNorthEast
	}

	if 5*-my <= mx*2 {
		return half.diagonal
	}

	return half.sideways
}
