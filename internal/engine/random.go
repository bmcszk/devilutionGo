package engine

import "math"

var (
	// diabloLCG is the vanilla game's ONE generator, the package-level face of
	// the same engine a kernel stream holds as its own LCG value.
	diabloLCG   LCG
	sglGameSeed uint32
)

// LCG is vanilla Diablo's generator: the Borland linear congruential engine
// `std::linear_congruential_engine<uint32_t, 0x015A4E35, 1, 0>`
// (Source/engine/random.cpp:17). One 32-bit word of state, advanced by
// state = state*0x015A4E35 + 1 (mod 2^32) on every draw.
//
// It is a VALUE type so a caller can hold its own generator — the kernel's
// vanilla stream does — instead of the package-level state SetRndSeed mutates.
// The package-level funcs below stay as the ported global engine they always
// were (random.cpp:17-118).
type LCG struct{ state uint32 }

// Xoshiro128pp is a xoshiro128++ generator for seeds that must be less
// predictable than the vanilla LCG.
type Xoshiro128pp struct{ s [4]uint32 }

// Seed sets the state to seed: SetRndSeed's `diabloGenerator.seed(seed)`
// (random.cpp:64-67), so the NEXT draw is seed*0x015A4E35 + 1 and State reports
// seed until that draw happens.
func (g *LCG) Seed(seed uint32) { g.state = seed }

// State returns the current state word, the value getLCGEngineState reports
// (random.cpp:69-72) — the level-seed word callers capture.
func (g *LCG) State() uint32 { return g.state }

// Next advances the generator and returns the state it advanced to: the engine's
// step (random.cpp:83-87, GenerateRandomNumber).
func (g *LCG) Next() uint32 {
	g.state = g.state*0x015A4E35 + 1

	return g.state
}

// Discard burns count values (random.cpp:110-118, DiscardRandomValues): the
// state moves, the values are dropped.
func (g *LCG) Discard(count uint) {
	for ; count != 0; count-- {
		g.Next()
	}
}

// GenerateRnd returns a value in [0, v), or rarely a negative value in
// (-v, -1]; a non-positive v answers 0 WITHOUT advancing the generator
// (random.cpp:96-103).
func (g *LCG) GenerateRnd(v int32) int32 {
	if v <= 0 {
		return 0
	}

	return boundedWord(g.Next(), v)
}

// SetRndSeed resets the LCG state and the game seed to the same value.
func SetRndSeed(seed uint32) {
	diabloLCG.Seed(seed)
	sglGameSeed = seed
}

// GetLCGEngineState returns the LCG state that callers capture as a level seed.
func GetLCGEngineState() uint32 { return sglGameSeed }

// DiscardRandomValues advances the LCG by count values.
func DiscardRandomValues(count uint) {
	diabloLCG.Discard(count)
	sglGameSeed = diabloLCG.State()
}

// GenerateRandomNumber advances the LCG and returns the new state.
func GenerateRandomNumber() uint32 {
	sglGameSeed = diabloLCG.Next()

	return sglGameSeed
}

// AdvanceRndSeed returns the absolute value of the next engine state, except
// that the minimum int32 is returned unchanged: it has no positive counterpart.
func AdvanceRndSeed() int32 { return absoluteWord(GenerateRandomNumber()) }

// GenerateRnd returns a random value in [0, v), or rarely a negative value in
// (-v, -1]; a non-positive v returns 0 without advancing the LCG.
func GenerateRnd(v int32) int32 {
	if v <= 0 {
		return 0
	}

	return boundedWord(GenerateRandomNumber(), v)
}

// RandomIntLessThan returns a random value in [0, v): the clamped GenerateRnd
// (random.hpp:391-394), so the rare negative result becomes 0.
func RandomIntLessThan(v int32) int32 {
	return max(GenerateRnd(v), 0)
}

// RandomIntBetween returns a random value in [min, max], or in [min, max) when
// halfOpen is set (random.hpp:403-407).
//
//nolint:revive // the half-open flag is upstream's signature, not control coupling.
func RandomIntBetween(lo, hi int32, halfOpen bool) int32 {
	size := hi - lo + 1
	if halfOpen {
		size = hi - lo
	}

	return RandomIntLessThan(size) + lo
}

// FlipCoin returns true 1 time in v.
func FlipCoin(v uint) bool { return GenerateRnd(int32(v)) == 0 }

// NewXoshiro128pp returns a generator seeded from seed through SplitMix32.
func NewXoshiro128pp(seed uint32) *Xoshiro128pp {
	sm := seed

	var g Xoshiro128pp
	for i := range g.s {
		sm += 0x9e3779b9
		z := sm
		z = (z ^ (z >> 16)) * 0x85ebca6b
		z = (z ^ (z >> 13)) * 0xc2b2ae35
		g.s[i] = z ^ (z >> 16)
	}

	return &g
}

func rotl(x uint32, k uint) uint32 { return x<<k | x>>(32-k) }

// Next returns the next 32-bit value and advances the state.
func (g *Xoshiro128pp) Next() uint32 {
	res := rotl(g.s[0]+g.s[3], 7) + g.s[0]
	t := g.s[1] << 9
	g.s[2] ^= g.s[0]
	g.s[3] ^= g.s[1]
	g.s[1] ^= g.s[2]
	g.s[0] ^= g.s[3]
	g.s[2] ^= t
	g.s[3] = rotl(g.s[3], 11)

	return res
}

// Jump advances the generator by 2^64 steps, so the jumped generator yields a
// non-overlapping subsequence.
func (g *Xoshiro128pp) Jump() {
	j := [4]uint32{0x8764000b, 0xf542d2d3, 0x6fa035c3, 0x77f2db5b}

	var s0, s1, s2, s3 uint32

	for _, v := range j {
		for b := range uint(32) {
			if v&(1<<b) != 0 {
				s0 ^= g.s[0]
				s1 ^= g.s[1]
				s2 ^= g.s[2]
				s3 ^= g.s[3]
			}

			g.Next()
		}
	}

	g.s[0], g.s[1], g.s[2], g.s[3] = s0, s1, s2, s3
}

// absoluteWord is AdvanceRndSeed's magnitude fold over one word
// (random.cpp:89-94): |int32(word)|, with the minimum int32 returned unchanged
// because it has no positive counterpart.
func absoluteWord(word uint32) int32 {
	seed := int32(word)
	if seed == math.MinInt32 {
		return math.MinInt32
	}

	if seed < 0 {
		return -seed
	}

	return seed
}

// boundedWord is GenerateRnd's fold over one word (random.cpp:96-103): a bound
// up to 0x7FFF uses the HIGH bits, because they carry less LCG bias than the low
// ones; a larger bound takes the magnitude itself.
func boundedWord(word uint32, v int32) int32 {
	if v <= 0x7FFF {
		return (absoluteWord(word) >> 16) % v
	}

	return absoluteWord(word) % v
}
