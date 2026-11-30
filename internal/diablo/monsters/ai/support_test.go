package ai_test

import (
	"testing"

	"github.com/bmcszk/devilutionGo/internal/diablo/monsters/ai"
	"github.com/bmcszk/devilutionGo/internal/engine/animation"
	"github.com/bmcszk/devilutionGo/internal/game/entities"
	"github.com/bmcszk/devilutionGo/internal/game/kernel"
	gamemonsters "github.com/bmcszk/devilutionGo/internal/game/monsters"
	coreai "github.com/bmcszk/devilutionGo/internal/game/monsters/ai"
	"github.com/bmcszk/devilutionGo/internal/game/world"
)

// unused imports kept visible for the helper set.
var _ = ai.BehaviourFallen

// tape is a scripted roll source: it answers the scripted values in order, records
// every bound asked for, and FAILS the test on an over-run so a RED names the roll
// count instead of silently wrapping.
type tape struct {
	values []int
	bounds []int
	t      *testing.T
}

// flatWorld is a hand-built dungeon plus the mutation surfaces the behaviours read.
type flatWorld struct {
	solid    map[world.Tile]bool
	blocked  map[world.Tile]bool
	hidden   map[world.Tile]bool
	region   map[world.Tile]int8
	targets  []coreai.Target
	corpses  map[world.Tile]bool
	occupant map[world.Tile]int
	hero     coreai.HeroTarget
	heroSet  bool
	damage   int
	hits     int
}

// harness is one behaviour test's world.
type harness struct {
	t       *testing.T
	world   *flatWorld
	reg     *gamemonsters.Registry
	tape    *tape
	state   *coreai.State
	profile coreai.Profile
}

// gamemonstersRow is the type-row alias the behaviour helpers take.
type gamemonstersRow = gamemonsters.Type

// MonsterStep implements ai.World.
func (w *flatWorld) MonsterStep(tile world.Tile) bool {
	return !w.solid[tile] && !w.blocked[tile]
}

// Solid implements ai.World.
func (w *flatWorld) Solid(tile world.Tile) bool { return w.solid[tile] }

// LineNotSolid implements ai.World: nothing blocks a line in these tests.
func (*flatWorld) LineNotSolid(_, _ coreai.Point) bool { return true }

// Region implements ai.World.
func (w *flatWorld) Region(tile coreai.Point) int8 {
	return w.region[world.Tile{X: tile.X, Y: tile.Y}]
}

// Visible implements ai.World: a tile with no entry is visible.
func (w *flatWorld) Visible(tile coreai.Point) bool {
	hidden, ok := w.hidden[world.Tile{X: tile.X, Y: tile.Y}]

	return !ok || hidden
}

// TileLit implements ai.World.
func (w *flatWorld) TileLit(tile coreai.Point) bool { return w.Visible(tile) }

// Targets implements ai.World.
func (w *flatWorld) Targets() []coreai.Target { return w.targets }

// Occupant implements ai.World.
func (w *flatWorld) Occupant(tile world.Tile) (int, bool) {
	id, ok := w.occupant[tile]

	return id, ok
}

// Hero implements ai.World.
func (w *flatWorld) Hero() (coreai.HeroTarget, bool) { return w.hero, w.heroSet }

// DamageHero implements ai.World.
func (w *flatWorld) DamageHero(damage int) {
	w.damage += damage
	w.hits++
}

// CorpseAt implements ai.CorpseView.
func (w *flatWorld) CorpseAt(tile world.Tile) bool { return w.corpses[tile] }

// NearestCorpse implements ai.CorpseView: the nearest corpse inside the 7x7 window
// the behaviour's test scripts.
func (w *flatWorld) NearestCorpse(from coreai.Point) (coreai.Point, bool) {
	for radius := 1; radius <= 7; radius++ {
		if found, ok := w.corpseInRing(from, radius); ok {
			return found, true
		}
	}

	return coreai.Point{}, false
}

// CanPlaceMonster implements monsters.MonsterTiles.
func (w *flatWorld) CanPlaceMonster(tile world.Tile) bool {
	return !w.solid[tile] && !w.blocked[tile]
}

// OccupyMonster implements monsters.MonsterTiles.
func (w *flatWorld) OccupyMonster(id int, tile world.Tile) bool {
	w.occupant[tile] = id
	w.blocked[tile] = true

	return true
}

// ReleaseMonster implements monsters.MonsterTiles.
func (w *flatWorld) ReleaseMonster(id int, tile world.Tile) bool {
	if w.occupant[tile] != id {
		return false
	}

	delete(w.occupant, tile)
	delete(w.blocked, tile)

	return true
}

// MonsterIDAt implements monsters.MonsterTiles.
func (w *flatWorld) MonsterIDAt(tile world.Tile) (int, bool) {
	id, ok := w.occupant[tile]

	return id, ok
}

// OccupyMonsterCell implements monsters.TileOccupancySetter.
func (w *flatWorld) OccupyMonsterCell(id int, tile world.Tile) {
	w.occupant[tile] = id
	w.blocked[tile] = true
}

// OccupyMonsterCellMoving implements monsters.TileOccupancySetter: the in-flight
// cell resolves no standing occupant.
func (w *flatWorld) OccupantCellMoving(id int, tile world.Tile) { w.OccupyMonsterCellMoving(id, tile) }

// OccupyMonsterCellMoving implements monsters.TileOccupancySetter: the in-flight
// cell resolves no standing occupant.
func (w *flatWorld) OccupyMonsterCellMoving(_ int, tile world.Tile) {
	delete(w.occupant, tile)
	w.blocked[tile] = true
}

// rnd exposes the tape as the kernel's Rnd.
func (v *tape) rnd() kernel.Rnd {
	return func(bound int) int {
		if len(v.bounds) >= len(v.values) {
			v.t.Fatalf("draw #%d (bound %d) past the scripted tape %v", len(v.bounds)+1, bound, v.values)
		}

		v.bounds = append(v.bounds, bound)

		return v.values[len(v.bounds)-1]
	}
}

// draws is how many rolls the tape consumed.
func (v *tape) draws() int { return len(v.bounds) }

// newWorld is an empty hand-built dungeon.
func newWorld() *flatWorld {
	return &flatWorld{
		solid: map[world.Tile]bool{}, blocked: map[world.Tile]bool{},
		hidden: map[world.Tile]bool{}, region: map[world.Tile]int8{},
		corpses: map[world.Tile]bool{}, occupant: map[world.Tile]int{},
	}
}

// newHarness builds a harness over the given type rows.
func newHarness(t *testing.T, values []int, types ...gamemonsters.Type) *harness {
	t.Helper()

	h := &harness{t: t, world: newWorld(), tape: &tape{values: values, t: t}}
	h.reg = gamemonsters.NewRegistry(gamemonsters.NewTypeSet(types), h.world, gamemonsters.Options{
		Capacity: 32, HitPointsShift: 6,
		RollHP: func(gamemonsters.Type, kernel.Rnd) int { return 40 << 6 },
		// Place copies the row's intelligence onto the monster, which is what
		// InitMonster does (monster.cpp:216) and what every Diablo behaviour reads.
		Content: gamemonsters.Content{Place: placeRow},
	})
	h.profile = coreai.Profile{LeashRadius: 4}
	h.state = &coreai.State{World: h.world, Registry: h.reg, Rnd: h.tape.rnd(), Profile: h.profile}

	return h
}

// spawn places one monster of type index 0 on tile, awake and standing.
func (h *harness) spawn(tile world.Tile) *entities.Monster {
	h.t.Helper()

	return h.spawnAt(0, tile)
}

// spawnAt places one monster of the given type index on a tile, awake and standing.
func (h *harness) spawnAt(typeIndex int, tile world.Tile) *entities.Monster {
	h.t.Helper()

	id, ok := h.reg.Add(typeIndex, tile, uint8(coreai.DirSouth), func(int) int { return 0 })
	if !ok {
		h.t.Fatalf("Add refused tile %v", tile)
	}

	monster, _ := h.reg.At(id)
	monster.AnimInfo = animation.Info{}
	monster.AnimInfo.ChangeAnimationData(6, 1)
	monster.ActiveForTicks = 255
	monster.Goal = coreai.GoalNormal

	return monster
}

// enemyAt wires one enemy at a tile onto both surfaces a behaviour reads: the
// world's target list (the UpdateEnemy input) and the monster's own EnemyPosition
// (which DistanceToEnemy reads, monster.cpp:441).
func (h *harness) enemyAt(monster *entities.Monster, tile world.Tile) {
	point := coreai.Point{X: tile.X, Y: tile.Y}

	h.world.targets = []coreai.Target{{ID: 0, Tile: point, Future: point}}
	monster.EnemyPosition = point
	monster.Position.Last = point
}

// lastFrame puts an animation on its final frame.
func lastFrame(info *animation.Info) { info.CurrentFrame = info.NumberOfFrames - 1 }

// rowBase is the type-row shape the behaviour tests spawn: the fallback words every
// row needs, which each test overrides.
func rowBase(behaviour string, intelligence int) gamemonsters.Type {
	return gamemonsters.Type{
		ID: "MT_" + behaviour, Name: behaviour, Behaviour: behaviour,
		Level: 1, Experience: 10, MinHP: 4, MaxHP: 4, MinDamage: 1, MaxDamage: 2,
		Intelligence: intelligence, Frames: 6,
		Animation: gamemonsters.Animation{
			Frames: [6]int8{6, 4, 3, 2, 5, 4}, Rate: [6]int8{1, 1, 1, 1, 1, 1}, AttackFrame: 2,
		},
		SelectionRegion: 0b011,
		LevelBand:       gamemonsters.LevelBand{Min: 1, Max: 16},
	}
}

// rowWithLevel is the plain behaviour row at a given monster level, which
// M_FallenFear's run distance is derived from.
func rowWithLevel(behaviour string, level int) gamemonsters.Type {
	row := rowBase(behaviour, 0)
	row.Level = level

	return row
}

// rowWithIntelligence is the plain behaviour row at a given intelligence, which the
// rally radius and the attack-goal length derive from.
func rowWithIntelligence(behaviour string, intelligence int) gamemonsters.Type {
	return rowBase(behaviour, intelligence)
}

// placeRow is the content Place hook the behaviour tests need: the stat words
// InitMonster copies from the row onto the monster (monster.cpp:216-243).
func placeRow(m *entities.Monster, t gamemonsters.Type) {
	m.Intelligence = uint8(t.Intelligence)
	m.Goal = coreai.GoalNormal
	m.MinDamage = uint8(t.MinDamage)
	m.MaxDamage = uint8(t.MaxDamage)
	m.MinDamageSpecial = uint8(t.MinDamageSpecial)
	m.MaxDamageSpecial = uint8(t.MaxDamageSpecial)
	m.ArmorClass = uint8(t.Armour)
}

// corpseInRing is the first corpse on one Chebyshev ring around from.
func (w *flatWorld) corpseInRing(from coreai.Point, radius int) (coreai.Point, bool) {
	for x := from.X - radius; x <= from.X+radius; x++ {
		for y := from.Y - radius; y <= from.Y+radius; y++ {
			if w.corpses[world.Tile{X: x, Y: y}] {
				return coreai.Point{X: x, Y: y}, true
			}
		}
	}

	return coreai.Point{}, false
}
