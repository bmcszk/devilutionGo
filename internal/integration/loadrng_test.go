package integration_test

import (
	"testing"

	"github.com/bmcszk/devilutionGo/internal/diablo/gamedata/monstdat"
	"github.com/bmcszk/devilutionGo/internal/diablo/gamedata/objdat"
	"github.com/bmcszk/devilutionGo/internal/diablo/gamesave"
	"github.com/bmcszk/devilutionGo/internal/diablo/levels"
	"github.com/bmcszk/devilutionGo/internal/game/kernel"
	"github.com/bmcszk/devilutionGo/internal/game/session"
	"github.com/bmcszk/devilutionGo/internal/game/world"
)

const liveBootLoadEndState uint32 = 0x6fa244cc

// TestLiveBootLoadReplayAnchorsTheVanillaStream pins the hydrated live lane's post-load
// vanilla stream at the state upstream's load consumers leave.
func TestLiveBootLoadReplayAnchorsTheVanillaStream(t *testing.T) {
	// given the live lane booted from the PRE-demo save
	src := newTapeLaneFrom(t, liveBootSource(t), tapeWiringLiveAI)

	// when the tick-zero hydrate command settles
	src.kernel.Submit(kernel.Command{Tick: 0, Kind: kernel.KindHydrateSession})
	events := src.kernel.Pass(0)

	// then the vanilla stream sits at the measured post-load state
	if len(events) != 1 || events[0].Kind != kernel.KindSessionHydrated {
		t.Fatalf("hydrate events = %v, want one KindSessionHydrated", events)
	}
	got, ok := src.lane.streams.State(kernel.VanillaStream)
	if !ok {
		t.Fatal("vanilla stream state unavailable")
	}
	if got != liveBootLoadEndState {
		t.Fatalf("post-load vanilla state = %#x, want the measured %#x", got, liveBootLoadEndState)
	}
}

func attachLoadReplay(
	t *testing.T, loaded session.Loaded, source gamesave.Source,
) session.Loaded {
	t.Helper()
	if len(loaded.World.Lay.Trans) != world.SizeX*world.SizeY {
		return loaded
	}
	level := loaded.World.Level
	req := levels.LoadReplayRequest{
		Level: level, LevelType: loaded.World.LevelType,
		Seed:   source.Span().DungeonSeeds[level],
		Layout: loaded.World.Lay, Tables: loadReplayTables(t), Spawn: true,
	}
	loaded.Replay = func(streams *kernel.Streams) {
		if _, err := levels.ReplayLoad(req, streams); err != nil {
			t.Fatalf("ReplayLoad: %v", err)
		}
	}
	return loaded
}

func loadReplayTables(t *testing.T) levels.LoadReplayTables {
	t.Helper()
	rows, err := monstdat.ParseMonstdat(readParityFixture(t, "monstdat", "monstdat.tsv"))
	if err != nil {
		t.Fatalf("ParseMonstdat: %v", err)
	}
	objects, err := objdat.ParseObjdat(readParityFixture(t, "objdat", "objdat.tsv"))
	if err != nil {
		t.Fatalf("ParseObjdat: %v", err)
	}
	corpus := loadParityCorpus(t)
	return levels.LoadReplayTables{
		Monsters: rows, Objects: objects,
		Items: corpus.Pool.Items, Uniques: corpus.Pool.Uniques,
		Prefixes: corpus.Pool.Prefixes, Suffixes: corpus.Pool.Suffixes, Spells: corpus.Pool.Spells,
	}
}
