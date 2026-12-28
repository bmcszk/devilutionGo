package monsters_test

import (
	"testing"

	"github.com/bmcszk/devilutionGo/internal/engine"
	"github.com/bmcszk/devilutionGo/internal/game/entities"
	"github.com/bmcszk/devilutionGo/internal/game/kernel"
	"github.com/bmcszk/devilutionGo/internal/game/monsters"
	"github.com/bmcszk/devilutionGo/internal/game/world"
)

// tuning is the content a test injects; the mechanism must work with these alone,
// which is the layer law ADR-022 states (game/monsters knows no game's data).
type tuning struct {
	capacity int
	hp       int
	damage   int64
}

// killCountRowCase is one row of the kill-count global-row table.
type killCountRowCase struct {
	name     string
	types    []monsters.Type
	placed   int
	wantRow  int
	wantSlot int
}

// TestRegistryPlacesAndReportsLiveness pins the generic placement surface without
// any game's content: stable ids in placement order, tile occupancy and liveness
// off the injected hit-point scale.
func TestRegistryPlacesAndReportsLiveness(t *testing.T) {
	// given a registry over an open world with two type rows
	state := openState(t)
	reg := monsters.NewRegistry(monsters.NewTypeSet(twoTypes()), state, tuning{capacity: 4}.options())

	// when two monsters are placed
	first, firstOK := reg.Add(0, world.Tile{X: 20, Y: 20}, 0, zeroRnd, nil)
	second, secondOK := reg.Add(1, world.Tile{X: 21, Y: 20}, 1, zeroRnd, nil)

	// then the ids are sequential and each tile answers its own monster
	if !firstOK || !secondOK || first != 0 || second != 1 {
		t.Fatalf("Add ids = (%d,%t),(%d,%t), want (0,true),(1,true)", first, firstOK, second, secondOK)
	}

	if id, ok := state.Grid().MonsterIDAt(world.Tile{X: 20, Y: 20}); !ok || id != 0 {
		t.Fatalf("tile (20,20) holds (%d,%t), want monster 0", id, ok)
	}

	if !reg.Alive(first) || reg.Count() != 2 {
		t.Fatalf("alive/count = (%t,%d), want (true,2)", reg.Alive(first), reg.Count())
	}
}

// TestRegistryBudgetComesFromContent pins that the capacity is the injected one:
// the mechanism has no monster budget of its own.
func TestRegistryBudgetComesFromContent(t *testing.T) {
	// given a registry whose content allows two monsters
	state := openState(t)
	reg := monsters.NewRegistry(monsters.NewTypeSet(twoTypes()), state, tuning{capacity: 2}.options())

	// when three placements arrive
	placed := []bool{
		placeAt(reg, 20),
		placeAt(reg, 21),
		placeAt(reg, 22),
	}

	// then the third is refused by the budget alone
	if !placed[0] || !placed[1] || placed[2] {
		t.Fatalf("placement results = %v, want the injected capacity to refuse the third", placed)
	}

	if reg.Count() != 2 {
		t.Fatalf("Count = %d after the refusal, want 2", reg.Count())
	}
}

// TestKillWritesThroughToTheSavesKillTable pins that a kill reaches the table a save writes.
func TestKillWritesThroughToTheSavesKillTable(t *testing.T) {
	// given a registry whose kill table is the session's own
	state := openState(t)
	sink := make([]int32, 8)
	opts := tuning{capacity: 4, damage: 64}.options()
	opts.KillSink = func(typeIndex int, count int32) { sink[typeIndex] = count }

	reg := monsters.NewRegistry(monsters.NewTypeSet(twoTypes()), state, opts)

	k := kernel.New(world.NewGate(state, 0), kernel.NewStreams(1, monsters.StreamCombat))
	monsters.RegisterPlacement(k, reg, monsters.StreamPlacement)
	monsters.RegisterAttack(k, reg, &entities.Player{Level: 1}, monsters.AttackConfig{Stream: monsters.StreamCombat})

	// when a placed monster is killed
	k.Submit(kernel.Command{Tick: 0, Kind: kernel.KindPlaceMonster, A: 1, B: 20, C: 20})
	k.Pass(0)

	k.Submit(kernel.Command{Tick: 1, Kind: kernel.KindMouseAttack, B: monsters.VerbIDAttack, C: 0})
	k.Pass(1)

	// then the session's table counts the kill, under the placed type's index
	if sink[1] != 1 {
		t.Fatalf("the kill table entry for type 1 = %d, want 1", sink[1])
	}

	if got := reg.KillCount(1); got != 1 {
		t.Fatalf("the registry's own count = %d, want 1", got)
	}
}

// TestKillCountsUseTheTypesGlobalRow pins MonsterKillCounts[monster.type().type]
// (monster.cpp:4008): a kill writes the type's global monstdat row, not its slot.
func TestKillCountsUseTheTypesGlobalRow(t *testing.T) {
	// given a type table per case: a global row differing from its slot, and a
	// global row absent from the boot slots
	tests := []killCountRowCase{
		{
			name: "global row differs from the level slot",
			types: []monsters.Type{
				{ID: "MT_SLOT_ZERO", Index: 0, MinHP: 1, MaxHP: 1, Frames: 1},
				{ID: "MT_SKELETON", Index: 8, MinHP: 1, MaxHP: 1, Frames: 1},
			},
			placed: 1, wantRow: 8, wantSlot: 1,
		},
		{
			name: "global row has no boot slot",
			types: []monsters.Type{
				{ID: "MT_GZOMBIE", Index: 2, MinHP: 1, MaxHP: 1, Frames: 1},
			},
			placed: 0, wantRow: 2, wantSlot: 0,
		},
	}

	// when each placed monster is killed through the production attack path
	for _, tc := range tests {
		// then the kill lands on the global row, not the slot
		t.Run(tc.name, func(t *testing.T) { assertKillCountGlobalRow(t, tc) })
	}
}

// TestRestoreLeavesTheSavesOwnCellsAlone pins that a restored monster never overwrites a cell the save wrote.
func TestRestoreLeavesTheSavesOwnCellsAlone(t *testing.T) {
	// given a grid whose dMonster holds an in-flight monster on its tile
	state := openState(t)
	inFlight := world.Tile{X: 21, Y: 20}
	state.Grid().Occupancy.Monster[inFlight.Y][inFlight.X] = -1

	reg := monsters.NewRegistry(monsters.NewTypeSet(twoTypes()), state, tuning{capacity: 4}.options())

	// when the save's monster record standing on that tile is restored
	monster := entities.Monster{HitPoints: 64, MaxHitPoints: 64}
	monster.Position.Tile = engine.Point{X: inFlight.X, Y: inFlight.Y}
	monster.Position.Temp = engine.Point{X: inFlight.X, Y: inFlight.Y}

	if got := reg.Restore([]entities.Monster{monster}, nil); got != 1 {
		t.Fatalf("Restore wrote %d monsters, want 1", got)
	}

	// then the cell keeps the sign the save's own dMonster carried
	if got := state.Grid().Occupancy.Monster[inFlight.Y][inFlight.X]; got != -1 {
		t.Fatalf("dMonster at %v = %d after the restore, want the save's -1", inFlight, got)
	}

	// and the record is live in the registry, which reads the block, not the cell
	if !reg.Alive(0) || reg.Count() != 1 {
		t.Fatalf("registry count = %d, want the restored record", reg.Count())
	}
}

// TestKillPathIsTheInjectedDamage pins that the kill path applies the content's
// damage word and announces a death only when the hit-point word runs out.
func TestKillPathIsTheInjectedDamage(t *testing.T) {
	// given a monster with the injected hit points and a lethal content damage word
	state := openState(t)
	opts := tuning{capacity: 4, damage: 64}.options()
	reg := monsters.NewRegistry(monsters.NewTypeSet(twoTypes()), state, opts)

	k := kernel.New(world.NewGate(state, 0), kernel.NewStreams(1, monsters.StreamCombat))
	monsters.RegisterPlacement(k, reg, monsters.StreamPlacement)
	monsters.RegisterAttack(k, reg, &entities.Player{Level: 1}, monsters.AttackConfig{Stream: monsters.StreamCombat})

	// when one placement and one attack settle
	k.Submit(kernel.Command{Tick: 0, Kind: kernel.KindPlaceMonster, A: 0, B: 20, C: 20})
	roster := k.Pass(0)

	k.Submit(kernel.Command{Tick: 1, Kind: kernel.KindMouseAttack, B: monsters.VerbIDAttack, C: 0})
	events := k.Pass(1)

	// then the placement announced the monster and the blow killed it
	if len(roster) != 1 || roster[0].Kind != kernel.KindMonsterPlaced {
		t.Fatalf("placement pass emitted %v, want one %q", roster, kernel.KindMonsterPlaced)
	}

	if len(events) != 1 || events[0].Kind != kernel.KindMonsterDied {
		t.Fatalf("attack pass emitted %v, want one %q (64 damage vs 64 hit points)",
			events, kernel.KindMonsterDied)
	}
}

// TestSpawnWritesOnlyTheGenericFields pins the layer boundary: a spawn writes the
// generic position and hit-point words, and the content's Place hook writes the
// rest. A barebones ARPG with no hook must still get a usable monster.
func TestSpawnWritesOnlyTheGenericFields(t *testing.T) {
	// given a monster and the mechanism's options with no content hook
	monster := entities.Monster{}
	opts := tuning{capacity: 1}.options()

	// when the monster spawns
	monsters.Spawn(&monster, twoTypes()[0], 3, world.Tile{X: 30, Y: 31}, zeroRnd, nil, opts)

	// then the generic words landed and nothing content-specific did
	if monster.Position.Tile.X != 30 || monster.Position.Tile.Y != 31 {
		t.Fatalf("tile = %v, want (30,31)", monster.Position.Tile)
	}

	if monster.Direction != 3 || monster.MaxHitPoints != 64 || monster.HitPoints != 64 {
		t.Fatalf("direction/hit points = (%d,%d,%d), want (3,64,64)",
			monster.Direction, monster.MaxHitPoints, monster.HitPoints)
	}

	if monster.AI != 0 || monster.TalkMsg != 0 {
		t.Fatalf("content fields = (AI %d, TalkMsg %d), want both zero from a nil Place hook",
			monster.AI, monster.TalkMsg)
	}
}

// assertKillCountGlobalRow kills one placed monster and checks its row and slot.
func assertKillCountGlobalRow(t *testing.T, tc killCountRowCase) {
	t.Helper()

	state := openState(t)
	sink := make([]int32, 16)
	opts := tuning{capacity: 16, damage: 1 << 20}.options()
	opts.KillSink = func(row int, count int32) { sink[row] = count }
	reg := monsters.NewRegistry(monsters.NewTypeSet(tc.types), state, opts)

	id, ok := reg.Add(tc.placed, world.Tile{X: 20, Y: 20}, 0, zeroRnd, nil)
	if !ok {
		t.Fatal("Add refused the tile")
	}

	killOne(t, reg, id)

	if sink[tc.wantRow] != 1 {
		t.Fatalf("the kill sink's row %d = %d, want 1", tc.wantRow, sink[tc.wantRow])
	}

	if got := reg.KillCount(tc.wantRow); got != 1 {
		t.Fatalf("the global row %d = %d, want 1", tc.wantRow, got)
	}

	if got := reg.KillCount(tc.wantSlot); got != 0 {
		t.Fatalf("the slot row %d = %d, want 0", tc.wantSlot, got)
	}
}

// options builds the mechanism's options over the test's own tuning, so every
// number the generic layer needs comes from outside it. A zero hit-point word means
// "the test does not care": one whole hit point then, so liveness is not the
// assertion's subject.
func (c tuning) options() monsters.Options {
	if c.hp == 0 {
		c.hp = 64
	}

	return monsters.Options{
		Capacity:       c.capacity,
		HitPointsShift: 6,
		RollHP:         func(monsters.Type, kernel.Rnd) int { return c.hp },
		Content: monsters.Content{
			Resolve: func(monsters.AttackInput, kernel.Rnd) (bool, int64) { return true, c.damage },
		},
	}
}

// twoTypes is the smallest content corpus: two rows the mechanism can address.
func twoTypes() []monsters.Type {
	return []monsters.Type{
		{ID: "MT_ONE", Index: 0, Name: "One", Level: 1, Experience: 10, MinHP: 1, MaxHP: 4, Frames: 1},
		{ID: "MT_TWO", Index: 1, Name: "Two", Level: 2, Experience: 20, MinHP: 2, MaxHP: 6, Frames: 1},
	}
}

// placeAt places one type-0 monster at x on row 20 and reports whether it landed.
func placeAt(reg *monsters.Registry, x int) bool {
	_, ok := reg.Add(0, world.Tile{X: x, Y: 20}, 0, zeroRnd, nil)

	return ok
}

// zeroRnd is the constant random source: every draw answers 0, so a placement's
// direction is the first enum value and no roll varies the outcome.
func zeroRnd(int) int { return 0 }

// openState is a loaded level with every tile walkable, so the placement rules see
// no wall and the assertions are about the mechanism alone.
func openState(t *testing.T) *world.State {
	t.Helper()

	state := world.NewState()

	layout := &world.LevelLayout{
		Piece: make([]int, world.SizeX*world.SizeY),
		SOL:   make([]byte, 1),
	}

	if _, ok := state.LoadLevel(layout, world.Tile{X: 1, Y: 1}, 1, 1); !ok {
		t.Fatal("LoadLevel: the open layout did not load")
	}

	return state
}
