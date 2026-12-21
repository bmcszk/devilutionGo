package integration_test

import (
	"testing"

	"github.com/bmcszk/devilutionGo/internal/engine"
	"github.com/bmcszk/devilutionGo/internal/game/kernel"
	"github.com/bmcszk/devilutionGo/internal/game/world"
	"github.com/bmcszk/devilutionGo/internal/persist"
)

// TestLiveBootFirstClickResolvesOnRecordedSurface pins the first press to the 768x480 tile.
func TestLiveBootFirstClickResolvesOnRecordedSurface(t *testing.T) {
	// given the live replay over the boot save
	run := replayTheLiveTape(t)

	// when its first armed path is read
	for _, ev := range run.kernel.Trace() {
		if ev.Kind != kernel.KindPlayerPathed {
			continue
		}
		got := world.Tile{X: int(ev.B) % world.SizeX, Y: int(ev.B) / world.SizeX}
		// then the target is the 768x480 first click tile
		if got != (world.Tile{X: 76, Y: 46}) {
			t.Fatalf("first pathed target = %v, want the measured {76 46}", got)
		}
		return
	}
	t.Fatal("the live replay armed no path: the first press reached no handler")
}

// TestLiveBootLoadRngStartsAtTheDungeonSeed pins monster seeds on the DungeonSeeds[1] sequence.
func TestLiveBootLoadRngStartsAtTheDungeonSeed(t *testing.T) {
	// given the boot save and its DungeonSeeds[1] anchor
	span := liveBootSource(t).Span()
	seed := span.DungeonSeeds[liveBootCathedralLevel]
	if seed != liveBootCathedralSeed {
		t.Fatalf("boot DungeonSeeds[1] = %d, want %d", seed, liveBootCathedralSeed)
	}

	// when the LCG sequence from that seed is indexed
	words := seedWordIndexes(seed)

	// then the recorded monster seeds sit at the measured load-consumer words
	for _, tc := range []struct {
		record int
		word   int
	}{
		{record: 0, word: 2}, {record: 4, word: 29}, {record: 7, word: 487}, {record: 101, word: 1969},
	} {
		assertMonsterSeedWord(t, span.MonsterRecords[tc.record], tc.record, tc.word, words)
	}
}

func seedWordIndexes(seed uint32) map[uint32]int {
	var lcg engine.LCG
	lcg.Seed(seed)
	word := make(map[uint32]int, 3000)
	for i := 1; i <= 3000; i++ {
		w := lcg.Next()
		if int32(w) < 0 {
			w = uint32(-int32(w))
		}
		if _, seen := word[w]; !seen {
			word[w] = i
		}
	}
	return word
}

func assertMonsterSeedWord(
	t *testing.T, rec []byte, record, wantWord int, words map[uint32]int,
) {
	t.Helper()
	m, _, err := persist.DecodeMonsterSave(rec)
	if err != nil {
		t.Fatalf("decode boot monster %d: %v", record, err)
	}
	if got := words[m.RndItemSeed]; got != wantWord {
		t.Fatalf("boot monster %d rndItemSeed %08x is at word %d, want %d",
			record, m.RndItemSeed, got, wantWord)
	}
}
