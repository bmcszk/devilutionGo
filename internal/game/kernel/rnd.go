package kernel

import "math"

// Rnd is the bound random source a gameplay handler draws from: upstream's
// GenerateRnd (engine/random.cpp:96-103) answers a value in [0,bound). A handler
// takes it as a parameter instead of reaching for a generator, so the draw order
// a content pack declares is testable and a refusal consumes nothing.
type Rnd func(bound int) int

// Next is the RAW generator word source: upstream's GenerateRandomNumber
// (engine/random.cpp:83-87), which yields the state the generator advanced to
// rather than a value folded into a bound. Item seeds, monster seeds and level
// seeds are words, not bounded draws, so they are taken from here and never from
// Rnd: folding a word through a bound would destroy the value the seed carries.
//
// It is a sibling of Rnd rather than a second method on it because the two
// consumers upstream keeps apart stay apart here — the ported item generator
// models the raw stream as its own seam (itemgen.SpawnDeps.NextSeed/Discard),
// and no combat or AI roll needs a word at all.
type Next func() uint32

// RndSource builds a handler's Rnd from the kernel streams. Production passes
// nil, which draws from the named stream; a test passes a scripted source so the
// roll order is pinnable.
type RndSource func(streams *Streams) Rnd

// NextSource builds a handler's Next from the kernel streams, the way RndSource
// builds its Rnd. Production passes nil, which draws from the named stream; a
// test passes a scripted source so the seed sequence is pinnable.
type NextSource func(streams *Streams) Next

// AdvanceRndSeed is AdvanceRndSeed (engine/random.cpp:89-94): the absolute value
// of the next word, with INT_MIN returned unchanged because it is its own
// negation and has no positive counterpart.
func (n Next) AdvanceRndSeed() int32 {
	if n == nil {
		return 0
	}

	seed := int32(n())
	if seed == math.MinInt32 {
		return math.MinInt32
	}

	if seed < 0 {
		return -seed
	}

	return seed
}

// StreamRnd adapts a named kernel stream to Rnd.
//
// On the vanilla stream it is GenerateRnd itself (random.cpp:96-103): the folded
// word, high bits for a bound up to 0x7FFF and the magnitude otherwise, with a
// non-positive bound answering 0 WITHOUT consuming a draw. The folds upstream builds
// on it are GenerateRnd's too — FlipCoin(v) is GenerateRnd(v) == 0 (random.hpp:39-41),
// and RandomIntLessThan/PickRandomlyAmong clamp the rare negative result with max(_, 0)
// (:391-394, :377-383) — so a caller keeps upstream's clamp, not a new fold here.
//
// On a named side stream it stays the drawn word modulo the bound: that generator is
// not upstream's LCG, so only its reproducibility is promised. An unknown stream draws
// nothing and answers 0, so a handler keeps its place in the tape instead of inventing
// a generator (Streams.Draw).
func StreamRnd(streams *Streams, name string) Rnd {
	if name == VanillaStream {
		return vanillaRnd(streams)
	}

	return func(bound int) int {
		if bound <= 0 {
			return 0
		}

		drawn, ok := streams.Draw(name)
		if !ok {
			return 0
		}

		return int(drawn) % bound
	}
}

// StreamNext adapts a named kernel stream to Next: one raw word per call. An
// unknown stream yields 0 and reports it, so a misplaced stream name fails the
// hash instead of silently seeding from a generator nobody asked for.
func StreamNext(streams *Streams, name string) Next {
	return func() uint32 {
		drawn, _ := streams.Draw(name)

		return drawn
	}
}

// vanillaRnd is GenerateRnd over the book's own LCG: one folded word per draw, the
// bound passed through engine.LCG's int32 guard.
func vanillaRnd(streams *Streams) Rnd {
	return func(bound int) int {
		if streams == nil || streams.vanilla == nil {
			return 0
		}

		return int(streams.vanilla.GenerateRnd(int32(bound)))
	}
}
