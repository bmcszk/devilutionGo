package persist_test

import (
	"bytes"
	"testing"

	"github.com/bmcszk/devilutionGo/internal/diablo/entities"
	"github.com/bmcszk/devilutionGo/internal/engine"
	"github.com/bmcszk/devilutionGo/internal/game/world"
	"github.com/bmcszk/devilutionGo/internal/persist"
)

// TestSaveRequestFromSessionIsDeterministic pins the builder: the same live state
// composes the same bytes twice, and the fixed-count sections carry the composer's
// required shape.
func TestSaveRequestFromSessionIsDeterministic(t *testing.T) {
	// given one live session
	session := builderSession(t)

	// when it is built and composed twice
	first := composeSession(t, session)
	second := composeSession(t, session)

	// then the two streams are byte-equal
	if !bytes.Equal(first, second) {
		t.Fatalf("two builds of the same session differ: %d vs %d bytes", len(first), len(second))
	}
}

// TestSaveRequestFromSessionMapsTheLiveState pins what the builder reads off the
// session: the fixed-count sections, the active monster ids, the level seed and
// the dPlayer cell the hero stands on.
func TestSaveRequestFromSessionMapsTheLiveState(t *testing.T) {
	// given
	session := builderSession(t)

	// when
	request, err := persist.SaveRequestFromSession(session)
	if err != nil {
		t.Fatalf("SaveRequestFromSession: %v", err)
	}

	// then every fixed count matches the composer's expectation for the mode
	assertFixedCounts(t, request)

	// and the live state landed in the request
	if request.LevelSeeds[0] != session.LevelSeed || request.LevelSeeds[1] != 0 {
		t.Fatalf("level seeds = %v, want the session's %d then zeroes", request.LevelSeeds[:2], session.LevelSeed)
	}

	if len(request.ActiveMonsters) != 1 || request.ActiveMonsters[0] != 0 {
		t.Fatalf("active monsters = %v, want [0]", request.ActiveMonsters)
	}

	if request.Header.ActiveMonsters != 1 {
		t.Fatalf("header ActiveMonsters = %d, want the written 1", request.Header.ActiveMonsters)
	}
}

// TestSaveRequestFromSessionCopiesTheGrids pins the grid half: the world's dMonster,
// dItem and dFlags cells and the dPlayer cell the hero stands on.
func TestSaveRequestFromSessionCopiesTheGrids(t *testing.T) {
	// given
	request, err := persist.SaveRequestFromSession(builderSession(t))
	if err != nil {
		t.Fatalf("SaveRequestFromSession: %v", err)
	}

	// when the cells are read back
	checks := []struct {
		name string
		got  int
		want int
	}{
		{"dMonster at the monster tile", int(request.Dungeon.MonsterGrid[68*world.SizeX+76]), 1},
		{"dPlayer at the hero tile", int(request.DPlayer[68*world.SizeX+75]), 1},
		{"dItem at the item tile", int(request.DItem[70*world.SizeX+75]), 1},
		{
			"dFlags at the explored tile", int(request.DFlags[68*world.SizeX+75]),
			int(world.FlagExplored | world.FlagLit),
		},
	}

	// then each carries the world's own value
	for _, check := range checks {
		if check.got != check.want {
			t.Fatalf("%s = %d, want %d", check.name, check.got, check.want)
		}
	}
}

// TestSaveRequestFromSessionRejectsShortHero pins the guard: a hero image that is
// not a whole PlayerPack cannot be frozen.
func TestSaveRequestFromSessionRejectsShortHero(t *testing.T) {
	// given a session whose hero image is truncated
	session := builderSession(t)
	session.Hero = session.Hero[:len(session.Hero)-1]

	// when
	_, err := persist.SaveRequestFromSession(session)

	// then
	if err == nil {
		t.Fatal("SaveRequestFromSession accepted a short hero image, want an error")
	}
}

// assertFixedCounts pins the sections the composer validates by count
// (savegamedata.go:165-187).
func assertFixedCounts(t *testing.T, request persist.SaveGameDataRequest) {
	t.Helper()

	counts := persist.LevelCountsFor(request.Mode)

	checks := []struct {
		name string
		got  int
		want int
	}{
		{"level seeds", len(request.LevelSeeds), counts.Levels},
		{"level types", len(request.LevelTypes), counts.Levels},
		{"quests", len(request.Quests), counts.Quests},
		{"portals", len(request.Portals), persist.MaxPortals},
		{"premium items", len(request.PremiumItems), counts.SmithPremium},
	}

	for _, check := range checks {
		if check.got != check.want {
			t.Fatalf("%s = %d, want %d", check.name, check.got, check.want)
		}
	}
}

// composeSession builds and composes one session's game stream.
func composeSession(t *testing.T, session persist.SessionState) []byte {
	t.Helper()

	request, err := persist.SaveRequestFromSession(session)
	if err != nil {
		t.Fatalf("SaveRequestFromSession: %v", err)
	}

	stream, err := persist.ComposeSaveGameData(request)
	if err != nil {
		t.Fatalf("ComposeSaveGameData: %v", err)
	}

	return stream
}

// builderSession is the live session the builder tests freeze: a level-1 warrior
// on a loaded cathedral level with one live monster.
func builderSession(t *testing.T) persist.SessionState {
	t.Helper()

	grid := world.NewGrid()
	grid.Flags[68][75] = world.FlagExplored | world.FlagLit
	grid.Occupancy.Item[70][75] = 1
	grid.OccupyMonster(0, world.Tile{X: 76, Y: 68})

	monster := entities.Monster{
		MaxHitPoints: 64, HitPoints: 64, Mode: 0, Direction: 3,
		Position: entities.ActorPosition{Tile: engine.Point{X: 76, Y: 68}},
	}
	monster.Position.Future = monster.Position.Tile
	monster.Position.Old = monster.Position.Tile

	return persist.SessionState{
		Mode:      persist.GameMode{},
		Header:    persist.GameHeader{CurrLevel: 1, LevelType: 1, ViewX: 75, ViewY: 68},
		Hero:      persist.PackPlayer(entities.Player{Class: 0, PlrLevel: 1}, 1, persist.PackEnv{}).Encode(),
		LevelSeed: 2588, LevelType: 1, HeroTile: world.Tile{X: 75, Y: 68},
		KillCounts: []int32{3},
		Monsters:   []persist.SessionMonster{{ID: 0, Monster: monster}},
		Grid:       grid,
	}
}
