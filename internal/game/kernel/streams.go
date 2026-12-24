package kernel

import (
	"slices"

	"github.com/bmcszk/devilutionGo/internal/engine"
)

// VanillaStream is the kernel's ONE vanilla generator: the stream every handler
// whose upstream consumer draws from the global LCG reads from. Vanilla single
// player has ONE generator (`std::linear_congruential_engine`, random.cpp:17)
// that every consumer shares, so the kernel keeps one too — the ADR-015
// amendment's decision. Every book serves this name, declared or not.
const VanillaStream = "vanilla"

// Streams is the kernel's RNG bookkeeping: the vanilla LCG every upstream-global
// consumer draws from, plus one seeded xoshiro generator per named NON-vanilla
// stream (a concern upstream does not roll for). Stream names are sorted, so no
// map iteration decides a draw order.
type Streams struct {
	names   []string
	vanilla *engine.LCG
	byName  map[string]*engine.Xoshiro128pp
}

// NewStreams seeds the vanilla stream with seed ITSELF — no SplitMix expansion,
// no seed+i offset (SetRndSeed's `diabloGenerator.seed(seed)`, random.cpp:64-67)
// — and gives name i of the non-vanilla names seed+i so those never share a
// sequence. The vanilla seed is the caller's seed whatever the name list holds.
func NewStreams(seed uint32, names ...string) *Streams {
	declared := slices.Compact(slices.Sorted(slices.Values(names)))

	vanilla := &engine.LCG{}
	vanilla.Seed(seed)

	byName := make(map[string]*engine.Xoshiro128pp, len(declared))

	side := uint32(0)

	for _, name := range declared {
		if name == VanillaStream {
			continue
		}

		byName[name] = engine.NewXoshiro128pp(seed + side)
		side++
	}

	return &Streams{
		names: withVanilla(declared), vanilla: vanilla, byName: byName,
	}
}

// withVanilla is the book's name list: the declared names plus the vanilla stream
// every book serves, in sorted order.
func withVanilla(declared []string) []string {
	index, found := slices.BinarySearch(declared, VanillaStream)
	if found {
		return declared
	}

	return slices.Insert(declared, index, VanillaStream)
}

// Names returns the stream names in draw order.
func (s *Streams) Names() []string {
	if s == nil {
		return nil
	}

	return slices.Clone(s.names)
}

// Reseed re-anchors the vanilla stream to seed: SetRndSeed's
// `diabloGenerator.seed(seed)` (random.cpp:64-68), so the state BECOMES seed and the
// next word is seed*0x015A4E35+1. That is upstream's only re-anchor, because
// upstream has ONE global state — so a named side stream has no re-anchor verb at
// all: every name but VanillaStream is refused.
//
// The verb exists because a kill re-anchors the stream BEFORE its drop roll
// (monster.cpp:4013-4015 SetRndSeed(monster.rndItemSeed) then SpawnLoot): the drop
// and every later draw on the ONE stream are a function of the dying monster's
// seed. A nil book, or a name nobody declares, reseeds nothing.
func (s *Streams) Reseed(name string, seed uint32) bool {
	if s == nil || name != VanillaStream || s.vanilla == nil {
		return false
	}

	s.vanilla.Seed(seed)

	return true
}

// State returns the named stream's current state word, ok=false when the
// stream is unknown.
func (s *Streams) State(name string) (uint32, bool) {
	if s == nil {
		return 0, false
	}

	if name == VanillaStream {
		if s.vanilla == nil {
			return 0, false
		}

		return s.vanilla.State(), true
	}

	return 0, false
}

// Draw advances the named stream once. An unknown stream draws nothing and
// reports false, so a handler stays honest instead of silently inventing a
// generator.
func (s *Streams) Draw(name string) (uint32, bool) {
	if s == nil {
		return 0, false
	}

	if name == VanillaStream {
		if s.vanilla == nil {
			return 0, false
		}

		return s.vanilla.Next(), true
	}

	gen, ok := s.byName[name]
	if !ok {
		return 0, false
	}

	return gen.Next(), true
}
