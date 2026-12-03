package monsters_test

import (
	"testing"

	"github.com/bmcszk/devilutionGo/internal/game/entities"
	"github.com/bmcszk/devilutionGo/internal/game/kernel"
	"github.com/bmcszk/devilutionGo/internal/game/monsters"
	"github.com/bmcszk/devilutionGo/internal/game/world"
)

// drawTape records every draw a placement makes, in order, and answers the
// scripted bound and word values.
type drawTape struct {
	// ints is the sequence of bounds the bounded draws received.
	ints []int
	// words counts the raw-word draws.
	words int
}

// rnd is the bounded source: it records the bound and answers 0.
func (t *drawTape) rnd(bound int) int {
	t.ints = append(t.ints, bound)

	return 0
}

// next is the raw-word source: it records the draw and answers 1.
func (t *drawTape) next() uint32 {
	t.words++

	return 1
}

// TestSpawnConsumesTheFourInitMonsterDraws pins InitMonster's draw count and
// order for one placement (monster.cpp:203-204, :207, :227-228): the tick
// counter, the current frame, the hit-point roll, then the two seed words —
// four bounded draws and two raw words, in that order, and nothing else.
func TestSpawnConsumesTheFourInitMonsterDraws(t *testing.T) {
	// given a type whose stand animation is 4 frames at 3 ticks per frame
	// (so the two animation bounds are 2 and 3) with 5 hit points
	spec := monsters.Type{
		ID: "MT_ONE", Name: "One", MinHP: 5, MaxHP: 5,
		Animation: monsters.Animation{Frames: [6]int8{4, 1, 1, 1, 1, 1}, Rate: [6]int8{3, 1, 1, 1, 1, 1}},
	}
	tape := &drawTape{}
	var monster entities.Monster

	// when one monster is spawned
	monsters.Spawn(&monster, spec, 0, world.Tile{X: 20, Y: 20}, tape.rnd, tape.next, spawnOptions())

	// then the bounded draws were frame counter (2), current frame (3) and the
	// hit-point span (1), in that order
	wantBounds := []int{2, 3, 1}
	if len(tape.ints) != len(wantBounds) {
		t.Fatalf("bounded draws = %v, want %v", tape.ints, wantBounds)
	}

	for i, want := range wantBounds {
		if tape.ints[i] != want {
			t.Fatalf("bounded draw %d = %d, want %d (all: %v)", i, tape.ints[i], want, tape.ints)
		}
	}

	// and exactly two raw words were drawn for the item and AI seeds
	if tape.words != 2 {
		t.Fatalf("raw-word draws = %d, want 2 (rndItemSeed and aiSeed)", tape.words)
	}

	// and the seeds are the absolute value of the drawn word
	if monster.RndItemSeed != 1 || monster.AiSeed != 1 {
		t.Fatalf("seeds = (%d,%d), want (1,1) from AdvanceRndSeed(1)",
			monster.RndItemSeed, monster.AiSeed)
	}
}

// TestSpawnSeedsAreAbsoluteWords pins AdvanceRndSeed's abs rule on a spawn: a
// negative word seeds the monster with its magnitude, and the minimum int32
// stays itself because it has no positive counterpart (random.cpp:89-94).
func TestSpawnSeedsAreAbsoluteWords(t *testing.T) {
	words := []uint32{0xFFFFFFFE, 0x80000000} // -2, then math.MinInt32
	spec := monsters.Type{
		ID: "MT_ONE", Name: "One", MinHP: 1, MaxHP: 1,
		Animation: monsters.Animation{Frames: [6]int8{1, 1, 1, 1, 1, 1}, Rate: [6]int8{1, 1, 1, 1, 1, 1}},
	}
	draw := 0
	next := func() uint32 {
		word := words[draw]
		draw++

		return word
	}

	// when the spawn takes its two seeds from that tape
	var monster entities.Monster
	monsters.Spawn(&monster, spec, 0, world.Tile{X: 20, Y: 20}, zeroRnd, next, spawnOptions())

	// then -2 makes 2 and INT_MIN stays INT_MIN, both as the uint32 the field holds
	if monster.RndItemSeed != 2 {
		t.Fatalf("rndItemSeed = %d, want 2 (abs of -2)", monster.RndItemSeed)
	}

	if monster.AiSeed != 0x80000000 {
		t.Fatalf("aiSeed = %#x, want 0x80000000 (INT_MIN verbatim)", monster.AiSeed)
	}
}

// TestSpawnWritesNoSeedWithoutARawSource pins the refusal: with no raw-word
// source the spawn draws no seed and leaves zero, so a barebones wiring that has
// no stream never invents a word.
func TestSpawnWritesNoSeedWithoutARawSource(t *testing.T) {
	// given a type and no raw-word source
	spec := monsters.Type{
		ID: "MT_ONE", Name: "One", MinHP: 1, MaxHP: 1,
		Animation: monsters.Animation{Frames: [6]int8{1, 1, 1, 1, 1, 1}, Rate: [6]int8{1, 1, 1, 1, 1, 1}},
	}
	var monster entities.Monster

	// when the monster spawns
	monsters.Spawn(&monster, spec, 0, world.Tile{X: 20, Y: 20}, zeroRnd, nil, spawnOptions())

	// then both seeds stay zero
	if monster.RndItemSeed != 0 || monster.AiSeed != 0 {
		t.Fatalf("seeds = (%d,%d), want (0,0)", monster.RndItemSeed, monster.AiSeed)
	}
}

// TestSpawnOnVanillaMintsTheHandDerivedSeeds pins R7 end-to-end on the shipped
// generator: a placement on the vanilla stream spends the five InitMonster draws in
// monster.cpp's order (:203 frame counter, :204 current frame, :207 hit points,
// :227 rndItemSeed, :228 aiSeed), so the two seed words are the fourth and fifth
// words of the LCG sequence the book was seeded to.
//
// Hand derivation from state*0x015A4E35+1 starting at S = 2588:
//
//	LCG^1 = 2901319629  LCG^2 = 2099874674  LCG^3 = 170564251
//	LCG^4 = 191577112   LCG^5 = 1106428153
//
// Every word is positive as int32, so AdvanceRndSeed's magnitude leaves them
// unchanged: RndItemSeed = 191577112 and AiSeed = 1106428153.
func TestSpawnOnVanillaMintsTheHandDerivedSeeds(t *testing.T) {
	for _, tc := range []struct {
		name string
		// animFrames is the stand sequence's frame count; a one-frame sequence
		// passes GenerateRnd(0), which answers 0 WITHOUT advancing, so the row
		// proves the guard as well as the order.
		animFrames int8
		wantItem   uint32
		wantAI     uint32
	}{
		{name: "five draws", animFrames: 4, wantItem: 191577112, wantAI: 1106428153},
		{name: "one frame skips its two draws", animFrames: 1, wantItem: 170564251, wantAI: 191577112},
	} {
		t.Run(tc.name, func(t *testing.T) {
			// given a vanilla stream seeded at the golden's seed and a type whose
			// stand animation is tc.animFrames long
			streams := kernel.NewStreams(2588)
			spec := monsters.Type{
				ID: "MT_ONE", Name: "One", MinHP: 5, MaxHP: 5,
				Animation: monsters.Animation{
					Frames: [6]int8{tc.animFrames, 1, 1, 1, 1, 1}, Rate: [6]int8{3, 1, 1, 1, 1, 1},
				},
			}

			// when one monster spawns off that stream
			monster := spawnOnVanilla(t, streams, spec)

			// then the two seeds are the hand-derived LCG words
			assertSpawnSeeds(t, monster, tc.wantItem, tc.wantAI)
		})
	}
}

// spawnOptions is the mechanism's options for the spawn assertions: a hit-point
// rule that draws its span and answers the minimum, so the draw order is visible.
func spawnOptions() monsters.Options {
	return monsters.Options{
		Capacity: 4, HitPointsShift: 6,
		RollHP: func(t monsters.Type, rnd kernel.Rnd) int { return (t.MinHP + rnd(t.MaxHP-t.MinHP+1)) << 6 },
	}
}

// spawnOnVanilla spawns one monster of spec off the book's vanilla stream.
func spawnOnVanilla(t *testing.T, streams *kernel.Streams, spec monsters.Type) entities.Monster {
	t.Helper()

	var monster entities.Monster

	monsters.Spawn(&monster, spec, 0, world.Tile{X: 20, Y: 20},
		kernel.StreamRnd(streams, kernel.VanillaStream),
		kernel.StreamNext(streams, kernel.VanillaStream), spawnOptions())

	return monster
}

// assertSpawnSeeds pins a spawned monster's two seed words.
func assertSpawnSeeds(t *testing.T, monster entities.Monster, wantItem, wantAI uint32) {
	t.Helper()

	if monster.RndItemSeed != wantItem {
		t.Fatalf("rndItemSeed = %d, want %d", monster.RndItemSeed, wantItem)
	}

	if monster.AiSeed != wantAI {
		t.Fatalf("aiSeed = %d, want %d", monster.AiSeed, wantAI)
	}
}
