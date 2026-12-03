package ai_test

import (
	"encoding/binary"
	"testing"

	"github.com/bmcszk/devilutionGo/internal/engine"
	"github.com/bmcszk/devilutionGo/internal/engine/animation"
	"github.com/bmcszk/devilutionGo/internal/game/entities"
	"github.com/bmcszk/devilutionGo/internal/game/kernel"
	"github.com/bmcszk/devilutionGo/internal/game/monsters"
	"github.com/bmcszk/devilutionGo/internal/game/monsters/ai"
	"github.com/bmcszk/devilutionGo/internal/game/world"
)

// testType is the behaviour-row shape every kernel test spawns: a six-frame Stand
// at rate 1, four walk frames, and an attack sequence whose blow lands on frame 2
// (ten minus one), which is what makes frame-driven transitions cheap to script.
var testType = monsters.Type{
	ID: "MT_TEST", Name: "test", Behaviour: "Test", Level: 1, Experience: 10,
	MinHP: 4, MaxHP: 4, MinDamage: 1, MaxDamage: 2, Armour: 0, Intelligence: 0,
	Frames: 6,
	Animation: monsters.Animation{
		Frames: [6]int8{6, 4, 3, 2, 5, 4}, Rate: [6]int8{1, 1, 1, 1, 1, 1}, AttackFrame: 2,
	},
	SelectionRegion: 0b011,
	LevelBand:       monsters.LevelBand{Min: 1, Max: 16},
}

// unusedEngine keeps the engine and binary imports visible to the helper set above.
var (
	_ = engine.Point{}
	_ = binary.LittleEndian
)

// tape is a scripted roll source: it answers the scripted values in order,
// records the bound of every draw, and fails the test on an over-run so a RED
// names the roll count rather than silently wrapping.
type tape struct {
	values []int
	bounds []int
	t      *testing.T
}

// flatWorld is a hand-built dungeon: a solid set, plus the visibility, region and
// target answers the test scripts.
type flatWorld struct {
	solid   map[world.Tile]bool
	blocked map[world.Tile]bool
	visible map[world.Tile]bool
	region  map[world.Tile]int8
	targets []ai.Target
	// wallLine makes LineNotSolid report false across the given tile pairs.
	wallLine map[[4]int]bool
	// occupant is the monster id standing on a tile, for Occupant's answer.
	occupant map[world.Tile]int
	// placeable lets CanPlaceMonster answer true; a nil set accepts the world.
	placeable map[world.Tile]bool
	// hero is the scripted hero target; heroWired reports whether one exists.
	hero      ai.HeroTarget
	heroWired bool
	// heroDamage accumulates what DamageHero was handed, heroHits counts the blows.
	heroDamage int
	heroHits   int
	// cells is the raw monster cell a tile holds, so the in-flight marker is
	// observable (a negative value).
	cells map[world.Tile]int32
}

// harness is one kernel test's world: the registry, the scripted world and the
// roll tape.
type harness struct {
	t       *testing.T
	world   *flatWorld
	reg     *monsters.Registry
	tape    *tape
	profile ai.Profile
	kernel  *ai.State
}

// walkSim is a determinism harness: real monsters over a hand-built dungeon with a
// walking strategy, so the trace carries movements, mode changes and the animation
// ticks. Its rolls come from a seeded kernel stream, which is what makes two runs
// with the same seed comparable.
type walkSim struct {
	h          *harness
	streams    *kernel.Streams
	strategies map[string]ai.Strategy
	tick       uint32
	acc        []kernel.Event
}

// CanPlaceMonster implements monsters.MonsterTiles.
func (w *flatWorld) CanPlaceMonster(tile world.Tile) bool {
	if w.placeable == nil {
		return !w.solid[tile] && !w.blocked[tile]
	}

	return w.placeable[tile]
}

// MonsterIDAt implements monsters.MonsterTiles.
func (w *flatWorld) MonsterIDAt(tile world.Tile) (int, bool) {
	id, ok := w.occupant[tile]

	return id, ok
}

// OccupyMonsterCell implements monsters.TileOccupancySetter for a standing monster.
func (w *flatWorld) OccupyMonsterCell(id int, tile world.Tile) {
	w.occupant[tile] = id
	w.cells[tile] = int32(id + 1)
	w.blocked[tile] = true
}

// OccupyMonsterCellMoving implements monsters.TileOccupancySetter for an in-flight
// monster: the negative cell, which resolves no standing occupant.
func (w *flatWorld) OccupyMonsterCellMoving(id int, tile world.Tile) {
	delete(w.occupant, tile)
	w.cells[tile] = -int32(id + 1)
	w.blocked[tile] = true
}

// OccupyMonster implements monsters.MonsterTiles.
func (w *flatWorld) OccupyMonster(id int, tile world.Tile) bool {
	if w.blocked[tile] {
		return false
	}

	w.blocked[tile] = true
	w.occupant[tile] = id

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

// MonsterStep implements ai.World: no player, no monster, walkable.
func (w *flatWorld) MonsterStep(tile world.Tile) bool {
	return !w.solid[tile] && !w.blocked[tile]
}

// Solid implements ai.World.
func (w *flatWorld) Solid(tile world.Tile) bool { return w.solid[tile] }

// LineNotSolid implements ai.World.
func (w *flatWorld) LineNotSolid(from, to ai.Point) bool {
	key := [4]int{from.X, from.Y, to.X, to.Y}

	return !w.wallLine[key]
}

// Region implements ai.World.
func (w *flatWorld) Region(tile ai.Point) int8 { return w.region[world.Tile{X: tile.X, Y: tile.Y}] }

// Visible implements ai.World: a tile with no entry is visible.
func (w *flatWorld) Visible(tile ai.Point) bool {
	hidden, ok := w.visible[world.Tile{X: tile.X, Y: tile.Y}]

	return !ok || hidden
}

// TileLit implements ai.World.
func (w *flatWorld) TileLit(tile ai.Point) bool { return w.Visible(tile) }

// Targets implements ai.World.
func (w *flatWorld) Targets() []ai.Target { return w.targets }

// Occupant implements ai.World over the scripted occupant set.
func (w *flatWorld) Occupant(tile world.Tile) (int, bool) {
	id, ok := w.occupant[tile]

	return id, ok
}

// Hero implements ai.World: the scripted hero, or no hero.
func (w *flatWorld) Hero() (ai.HeroTarget, bool) { return w.hero, w.heroWired }

// DamageHero implements ai.World by recording the damage word.
func (w *flatWorld) DamageHero(damage int) {
	w.heroHits++
	w.heroDamage += damage
}

// rnd exposes the tape as the kernel's Rnd.
func (v *tape) rnd() kernel.Rnd {
	return func(bound int) int {
		if len(v.bounds) >= len(v.values) {
			v.t.Fatalf("draw #%d (bound %d) past the scripted tape %v",
				len(v.bounds)+1, bound, v.values)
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
		solid:    map[world.Tile]bool{},
		blocked:  map[world.Tile]bool{},
		visible:  map[world.Tile]bool{},
		region:   map[world.Tile]int8{},
		wallLine: map[[4]int]bool{},
		occupant: map[world.Tile]int{},
		cells:    map[world.Tile]int32{},
	}
}

// newHarness builds an empty harness with the test type registered.
func newHarness(t *testing.T, values ...int) *harness {
	t.Helper()

	h := &harness{t: t, world: newWorld(), tape: &tape{values: values, t: t}}
	h.reg = monsters.NewRegistry(monsters.NewTypeSet([]monsters.Type{testType}), h.world,
		monsters.Options{
			Capacity:       512,
			HitPointsShift: 6,
			RollHP:         func(monsters.Type, kernel.Rnd) int { return 12 << 6 },
		})

	return h
}

// withLeash sets the profile's leash radius.
func (h *harness) withLeash(radius int) *harness {
	h.profile.LeashRadius = radius

	return h
}

// spawn places one monster with a ready animation: the Stand sequence already on
// its last frame, which is what the Fallen behaviour's rally gate reads.
//
// The placement's own InitMonster draws (spawn.go: the frame counter and the
// current frame) would consume the scripted tape, so spawnWith re-records them
// as no-draw zeroes: the tape then holds exactly the rolls the BEHAVIOUR spends,
// which is what each of these tests pins.
func (h *harness) spawn(tileToPlace world.Tile) *entities.Monster {
	h.t.Helper()

	return h.spawnWith(tileToPlace, h.tape.rnd())
}

// spawnWith places one monster with an explicit roll source, so a determinism
// harness can seed its placements from a stream instead of a scripted tape.
func (h *harness) spawnWith(tileToPlace world.Tile, _ kernel.Rnd) *entities.Monster {
	h.t.Helper()

	id, ok := h.reg.Add(0, tileToPlace, uint8(ai.DirSouth), placementRnd(), nil)
	if !ok {
		h.t.Fatalf("Add refused tile %v", tileToPlace)
	}

	monster, _ := h.reg.At(id)
	monster.AnimInfo = animation.Info{}
	monster.AnimInfo.ChangeAnimationData(6, 1)
	monster.ActiveForTicks = 255
	monster.Goal = ai.GoalNormal

	return monster
}

// placementRnd zeroes the placement's own InitMonster frame draws so a scripted
// tape holds exactly the rolls under test: the harness sets a ready animation
// immediately after the placement, so the two frame draws are dead values.
func placementRnd() kernel.Rnd {
	return func(int) int { return 0 }
}

// kernelState is the kernel state over the harness.
func (h *harness) kernelState() *ai.State {
	if h.kernel == nil {
		h.kernel = &ai.State{
			World: h.world, Registry: h.reg, Rnd: h.tape.rnd(), Profile: h.profile,
		}
	}

	return h.kernel
}

// leaderID resolves a placed monster pointer to its registry id.
func (h *harness) leaderID(monster *entities.Monster) int {
	h.t.Helper()

	for _, id := range h.reg.ActiveIDs() {
		if candidate, ok := h.reg.At(id); ok && candidate == monster {
			return id
		}
	}

	h.t.Fatal("the monster is not in the registry")

	return -1
}

// occupancyOf reports the raw grid cell a tile holds: negative for a monster in
// flight, positive for a standing one, zero for an empty tile.
func (w *flatWorld) occupancyOf(tile ai.Point) int32 {
	cell := w.cells[world.Tile{X: tile.X, Y: tile.Y}]

	return cell
}

// lastFrame puts an animation on its final frame, which is what every upstream
// mode transition gates on (isLastFrame, animationinfo.h:69-72).
func lastFrame(info *animation.Info) {
	info.CurrentFrame = info.NumberOfFrames - 1
}

// traceHash folds a kernel event trace, so a determinism assertion can compare two
// runs without re-deriving the checksum.
func traceHash(events []kernel.Event) uint64 { return kernel.TraceHash(events) }

// movesOf is the trace's movement events, which most kernel tests read.
func movesOf(events []kernel.Event) []kernel.Event {
	var out []kernel.Event

	for _, ev := range events {
		if ev.Kind == kernel.KindMonsterMoved {
			out = append(out, ev)
		}
	}

	return out
}

// eventsOfKind filters a trace by kind.
func eventsOfKind(events []kernel.Event, kind kernel.Kind) []kernel.Event {
	var out []kernel.Event

	for _, ev := range events {
		if ev.Kind == kind {
			out = append(out, ev)
		}
	}

	return out
}

// newWalkSim builds a sim with a 10x10 pack of monsters that random-walk on every
// tick.
func newWalkSim(t *testing.T) *walkSim {
	t.Helper()

	h := newHarness(t, 1)
	h.tape = &tape{t: t}

	for x := 30; x < 40; x++ {
		for y := 30; y < 40; y++ {
			h.spawnWith(world.Tile{X: x, Y: y}, func(int) int { return 0 })
		}
	}

	streams := kernel.NewStreams(11, kernel.VanillaStream)

	return &walkSim{h: h, streams: streams, strategies: map[string]ai.Strategy{
		"Test": func(s *ai.State, m *entities.Monster) {
			if m.Mode != ai.ModeStand {
				return
			}

			ai.RandomWalk(s, m, int8(m.Direction))
		},
	}}
}

// state is the AI state over the sim's seeded stream.
func (s *walkSim) state() *ai.State {
	return &ai.State{
		World: s.h.world, Registry: s.h.reg, Profile: s.h.profile,
		Rnd: kernel.StreamRnd(s.streams, kernel.VanillaStream),
	}
}

// run advances n ticks and returns the whole trace.
func (s *walkSim) run(ticks int) []kernel.Event {
	for range ticks {
		s.tick++
		s.acc = append(s.acc, ai.ProcessMonsters(s.state(), s.strategies, s.tick)...)
	}

	return s.acc
}

// unpackTile unpacks the tile a MonsterMoved event carries.
func unpackTile(word int32) ai.Point {
	return ai.Point{X: int(word % world.SizeX), Y: int(word / world.SizeX)}
}
