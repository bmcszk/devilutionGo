package kernel

// Rnd is the bound random source a gameplay handler draws from: upstream's
// GenerateRnd (random.cpp:96-103) answers a value in [0,bound). A handler takes
// it as a parameter instead of reaching for a generator, so the draw order a
// content pack declares is testable and a refusal consumes nothing.
type Rnd func(bound int) int

// RndSource builds a handler's Rnd from the kernel streams. Production passes
// nil, which draws from the named stream; a test passes a scripted source so the
// roll order is pinnable.
type RndSource func(streams *Streams) Rnd

// StreamRnd adapts a named kernel stream to Rnd: the drawn word modulo the bound.
// An unknown stream draws nothing and answers 0, so a handler keeps its place in
// the tape instead of inventing a generator (Streams.Draw).
func StreamRnd(streams *Streams, name string) Rnd {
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
