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

// TestStreamRndVanillaIsUpstreamsFold pins R3: a bounded draw on the vanilla
// stream is GenerateRnd (random.cpp:96-103), not the raw word modulo the bound.
// Every literal is hand-derived from the first word of the 2588 sequence,
// 2901319629 = int32 -1393647667, magnitude 1393647667:
//
//	1393647667 >> 16 = 21265     (high bits, the v <= 0x7FFF branch)
//	1393647667 % 0x8000 = 24627  (the magnitude itself, the larger-bound branch)
func TestStreamRndVanillaIsUpstreamsFold(t *testing.T) {
	for _, tc := range []struct {
		name  string
		bound int
		want  int
	}{
		{name: "high bits at 100", bound: 100, want: 65},
		{name: "high bits at 0x7FFF", bound: 0x7FFF, want: 21265},
		{name: "magnitude at 0x8000", bound: 0x8000, want: 24627},
		{name: "magnitude at 100000", bound: 100000, want: 47667},
	} {
		t.Run(tc.name, func(t *testing.T) {
			// given a vanilla stream seeded at the golden's seed
			streams := kernel.NewStreams(2588)

			// when one bounded draw is taken
			got := kernel.StreamRnd(streams, kernel.VanillaStream)(tc.bound)

			// then it is the upstream fold's value
			if got != tc.want {
				t.Fatalf("StreamRnd(vanilla)(%d) = %d, want %d", tc.bound, got, tc.want)
			}
		})
	}
}

// TestStreamRndVanillaZeroDoesNotAdvance pins GenerateRnd's non-positive guard
// (random.cpp:97-98): a bound at or below zero answers 0 and the generator stays
// put, so the next draw is still the seed's FIRST word.
func TestStreamRndVanillaZeroDoesNotAdvance(t *testing.T) {
	// given a vanilla stream seeded at the golden's seed
	streams := kernel.NewStreams(2588)
	rnd := kernel.StreamRnd(streams, kernel.VanillaStream)

	// when a zero bound and a negative bound are asked for, followed by one word
	zero := rnd(0)
	negative := rnd(-4)
	word, _ := streams.Draw(kernel.VanillaStream)

	// then both bounds answered 0 without consuming the first word
	if zero != 0 || negative != 0 {
		t.Fatalf("StreamRnd(vanilla)(0, -4) = (%d,%d), want (0,0)", zero, negative)
	}

	if word != vanillaFirstWords[0] {
		t.Fatalf("the first vanilla word = %d, want the seed's first %d", word, vanillaFirstWords[0])
	}
}

// TestReseedVanillaIsSetRndSeed pins R4: a reseed of the vanilla stream is
// SetRndSeed (random.cpp:64-68) — the state BECOMES the seed, so the next word is
// seed*0x015A4E35+1 — not a SplitMix expansion into an xoshiro. 12345 →
// 12345*0x015A4E35+1 = 1002789326 → *0x015A4E35+1 = 3785644967 (hand-derived).
func TestReseedVanillaIsSetRndSeed(t *testing.T) {
	// given a vanilla stream that has already been consumed five times, beside a
	// side stream that has been consumed the same number of times
	streams := kernel.NewStreams(7, "world")
	for range 5 {
		streams.Draw(kernel.VanillaStream)
		streams.Draw("world")
	}

	// when it is re-anchored to 12345
	if !streams.Reseed(kernel.VanillaStream, 12345) {
		t.Fatal("Reseed(vanilla) = false, want the SetRndSeed verb")
	}

	// then the next two words are the re-anchored sequence, not the old one's
	want := []uint32{1002789326, 3785644967}

	for i, expected := range want {
		got, ok := streams.Draw(kernel.VanillaStream)
		if !ok || got != expected {
			t.Fatalf("word %d after Reseed(vanilla, 12345) = (%d,%t), want %d", i+1, got, ok, expected)
		}
	}
}

// TestReseedVanillaLeavesNamedStreamsAlone pins the other half: the re-anchor is
// ONE generator's state, so a declared side stream keeps its own sequence.
func TestReseedVanillaLeavesNamedStreamsAlone(t *testing.T) {
	// given a book with a declared side stream, consumed once
	streams := kernel.NewStreams(3, "movement")
	first, _ := streams.Draw("movement")

	// when the vanilla stream is re-anchored
	if !streams.Reseed(kernel.VanillaStream, 99) {
		t.Fatal("Reseed(vanilla) = false, want the SetRndSeed verb")
	}

	// then the side stream continues its own sequence, untouched
	probe := kernel.NewStreams(3, "movement")
	probe.Draw("movement")
	want, _ := probe.Draw("movement")

	if got, _ := streams.Draw("movement"); got != want || first == got {
		t.Fatalf("movement after the reseed = %d, want the untouched sequence's %d", got, want)
	}
}

// TestKillReseedCouplesTheNextDraw pins R5, the parity RED for the single-stream
// decision: on ONE stream a kill's re-anchor is visible to every later consumer.
//
// Hand derivation for K = 12345: 12345*0x015A4E35+1 = 1002789326 (the drop's
// draw; fold 100 → magnitude 1002789326 >> 16 = 15301, % 100 = 1), then
// 1002789326*0x015A4E35+1 = 3785644967, magnitude >> 16 = 57764, % 100 = 71 —
// the second AI draw.
func TestKillReseedCouplesTheNextDraw(t *testing.T) {
	// given one book, an AI roll on vanilla, and a kill that re-anchors vanilla
	// before its own vanilla drop roll
	streams := kernel.NewStreams(2588, kernel.VanillaStream)

	// when [AI, kill, AI] runs in one pass in that order
	events := runKillSequence(t, streams, kernel.VanillaStream, kernel.VanillaStream, 12345)

	// then the first AI roll is the seed's own fold, and the second is the kill's
	if events[0] != 65 {
		t.Fatalf("first AI roll = %d, want the seed's own 65", events[0])
	}

	if events[1] != 1 {
		t.Fatalf("drop roll after the reseed = %d, want fold(LCG(12345)) = 1", events[1])
	}

	if events[2] != 71 {
		t.Fatalf("second AI roll = %d, want fold(LCG^2(12345)) = 71: the kill's re-anchor must "+
			"reach the next consumer", events[2])
	}
}

// TestSplitStreamsLoseTheKill is R5's NEGATIVE control: with the AI on a named
// side stream and the kill re-anchoring vanilla, the second AI roll is the same
// for every K — the state the kill wrote is invisible to the AI. If a future
// change splits the consumers back onto separate generators, the coupling test
// above reds while this one stays green; together they pin the model.
func TestSplitStreamsLoseTheKill(t *testing.T) {
	// given the split model: the AI draws from the "monsters" side stream while
	// the kill re-anchors the vanilla stream
	split := func(seed uint32) []int32 {
		return runKillSequence(t, kernel.NewStreams(2588, "monsters"), "monsters", kernel.VanillaStream, seed)
	}

	// when the same [AI, kill, AI] runs with two different kill seeds
	first := split(12345)
	second := split(999999)

	// then the AI's second roll cannot see either kill seed
	if first[2] != second[2] {
		t.Fatalf("split-model second AI roll = %d then %d, want the same value: the kill's "+
			"re-anchor is invisible on a split stream", first[2], second[2])
	}
}

// runKillSequence runs [AI roll, kill(reseed + drop roll), AI roll] through one
// kernel pass: aiStream is the stream the AI's bounded draw reads, killStream the
// one the kill re-anchors and draws its drop from.
func runKillSequence(t *testing.T, streams *kernel.Streams, aiStream, killStream string, killSeed uint32) []int32 {
	t.Helper()

	k := kernel.New(nil, streams)

	k.Register(kernel.KindProcessMonsters, func(_ kernel.Command, s *kernel.Streams) []kernel.Event {
		return []kernel.Event{{
			Kind: kernel.KindProcessMonsters, A: int32(kernel.StreamRnd(s, aiStream)(100)),
		}}
	})
	k.Register(kernel.KindMonsterDied, func(_ kernel.Command, s *kernel.Streams) []kernel.Event {
		s.Reseed(killStream, killSeed)

		return []kernel.Event{{
			Kind: kernel.KindMonsterDied, A: int32(kernel.StreamRnd(s, killStream)(100)),
		}}
	})

	k.Submit(kernel.Command{Kind: kernel.KindProcessMonsters})
	k.Submit(kernel.Command{Kind: kernel.KindMonsterDied})
	k.Submit(kernel.Command{Kind: kernel.KindProcessMonsters})

	trace := k.Pass(1)
	if len(trace) != 3 {
		t.Fatalf("pass emitted %d events, want 3", len(trace))
	}

	rolls := make([]int32, len(trace))
	for i, event := range trace {
		rolls[i] = event.A
	}

	return rolls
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
