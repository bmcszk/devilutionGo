package kernel_test

import (
	"strings"
	"testing"

	"github.com/bmcszk/devilutionGo/internal/game/kernel"
)

// vanillaFirstWords is the Borland LCG's first three words from seed 2588, hand
// derived from random.cpp:83-85 (state = state*0x015A4E35 + 1 mod 2^32):
// 2588 → 2901319629 → 2099874674 → 170564251. The same literals
// TestSetRndSeedGoldenSequence pins for the package-level funcs.
var vanillaFirstWords = []uint32{2901319629, 2099874674, 170564251}

// TestReseedReAnchorsANamedStream pins the SetRndSeed verb (random.cpp:64-68) on
// a named kernel stream: after a re-anchor the stream yields the same sequence
// as a freshly seeded one, so a kill's drop roll reads a stream anchored at the
// dying monster's seed.
func TestReseedReAnchorsANamedStream(t *testing.T) {
	// given one stream consumed a few times and a second one freshly seeded
	consumed := kernel.NewStreams(7, "world")
	for range 5 {
		consumed.Draw("world")
	}

	fresh := kernel.NewStreams(4242, "world")

	// when the consumed stream is re-anchored to the fresh seed
	if !consumed.Reseed("world", 4242) {
		t.Fatal("Reseed = false for a declared stream")
	}

	// then the two streams yield the same words
	assertSameWords(t, consumed, fresh, 4)
}

// TestReseedLeavesOtherStreamsAlone pins the "named" half: re-anchoring one
// stream does not disturb its neighbours.
func TestReseedLeavesOtherStreamsAlone(t *testing.T) {
	// given two streams, one of them consumed once
	streams := kernel.NewStreams(3, "world", "combat")
	first, _ := streams.Draw("combat")

	// when the other stream is re-anchored
	if !streams.Reseed("world", 99) {
		t.Fatal("Reseed = false for a declared stream")
	}

	// then the untouched stream continues its own sequence
	probe := kernel.NewStreams(3, "world", "combat")
	probe.Draw("combat")
	want, _ := probe.Draw("combat")

	if got, _ := streams.Draw("combat"); got != want || got == first && want != first {
		t.Fatalf("combat after the reseed = %d, want the untouched sequence's %d", got, want)
	}
}

// TestReseedRefusesAnUnknownStream pins the refusal: a stream nobody declared
// changes nothing instead of inventing a generator.
func TestReseedRefusesAnUnknownStream(t *testing.T) {
	// given a named stream and a nil book
	streams := kernel.NewStreams(3, "world")
	var nilStreams *kernel.Streams

	// when a reseed names a stream nobody declared
	unknown := streams.Reseed("loot", 1)
	missing := nilStreams.Reseed("world", 1)

	// then both are refused instead of inventing a generator
	if unknown || missing {
		t.Fatalf("Reseed = (%t,%t), want (false,false)", unknown, missing)
	}
}

// TestStreamNextDrawsRawWords pins the raw-word adapter: one draw per call, on
// the named stream, so AdvanceRndSeed folds the same words a pooled stream keeps.
func TestStreamNextDrawsRawWords(t *testing.T) {
	// given a stream and its raw-word adapter
	streams := kernel.NewStreams(11, "world")
	next := kernel.StreamNext(streams, "world")

	// when two words are drawn through the adapter
	got := []uint32{next(), next()}

	// then they are the stream's own first two draws
	probe := kernel.NewStreams(11, "world")

	for i := range got {
		if want, _ := probe.Draw("world"); got[i] != want {
			t.Fatalf("word %d = %d, want the stream's %d", i, got[i], want)
		}
	}
}

// TestAdvanceRndSeedIsTheAbsoluteWord pins random.cpp:89-94: the absolute value
// of the word, with INT_MIN returned unchanged.
func TestAdvanceRndSeedIsTheAbsoluteWord(t *testing.T) {
	// given a scripted word source
	words := []uint32{7, 0xFFFFFFFE, 0x80000000, 0}
	draw := 0
	next := kernel.Next(func() uint32 {
		word := words[draw]
		draw++

		return word
	})

	// when each word is folded through AdvanceRndSeed
	got := make([]int32, len(words))
	for i := range words {
		got[i] = next.AdvanceRndSeed()
	}

	// then the magnitude is taken and INT_MIN stays itself (random.cpp:89-94)
	want := []int32{7, 2, -1 << 31, 0}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("AdvanceRndSeed #%d = %d, want %d", i, got[i], want[i])
		}
	}
}

// TestNilNextAdvancesNothing pins the nil-receiver answer: no source, no draw.
func TestNilNextAdvancesNothing(t *testing.T) {
	// given no raw-word source at all
	var next kernel.Next

	// when it is asked for a seed
	got := next.AdvanceRndSeed()

	// then nothing is drawn and zero is the answer
	if got != 0 {
		t.Fatalf("nil AdvanceRndSeed = %d, want 0", got)
	}
}

// TestNewStreamsVanillaIsTheSeedItself pins R2: the vanilla stream is the LCG
// seeded from seed DIRECTLY — no SplitMix expansion, no seed+i offset — so the
// name list a caller declares cannot move it, in any order or count.
func TestNewStreamsVanillaIsTheSeedItself(t *testing.T) {
	for _, names := range [][]string{
		{"vanilla"},
		{"vanilla", "ai"},
		{"ai", "vanilla"},
		{"ai", "vanilla", "world"},
		{"ai", "items"},
		{"vanilla", "vanilla", "movement", "vanilla", "vanilla"},
	} {
		t.Run(strings.Join(names, "+"), func(t *testing.T) {
			// given a book seeded at the golden's seed and declaring these names
			streams := kernel.NewStreams(2588, names...)

			// when its vanilla stream is drawn three times
			got := vanillaWords(t, streams, len(vanillaFirstWords))

			// then the words are the seed's own LCG sequence
			assertVanillaSequence(t, got)
		})
	}
}

// vanillaWords draws count words off the book's vanilla stream, failing when the
// book does not serve the name.
func vanillaWords(t *testing.T, streams *kernel.Streams, count int) []uint32 {
	t.Helper()

	got := make([]uint32, count)

	for i := range got {
		word, ok := streams.Draw(kernel.VanillaStream)
		if !ok {
			t.Fatalf("Draw(%q) = false: the vanilla stream is not served", kernel.VanillaStream)
		}

		got[i] = word
	}

	return got
}

// assertSameWords pins two streams' next count words against each other.
func assertSameWords(t *testing.T, got, want *kernel.Streams, count int) {
	t.Helper()

	for i := range count {
		expected, _ := want.Draw("world")

		drawn, ok := got.Draw("world")
		if !ok || drawn != expected {
			t.Fatalf("word %d after the reseed = (%d,%t), want the fresh stream's %d",
				i, drawn, ok, expected)
		}
	}
}

// assertVanillaSequence pins a vanilla run against the hand-derived first words.
func assertVanillaSequence(t *testing.T, got []uint32) {
	t.Helper()

	for i, want := range vanillaFirstWords {
		if got[i] != want {
			t.Fatalf("vanilla word %d = %d, want the seed's own %d (words: %v)", i+1, got[i], want, got)
		}
	}
}
