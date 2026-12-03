package monsters_test

import (
	"testing"

	"github.com/bmcszk/devilutionGo/internal/game/entities"
	"github.com/bmcszk/devilutionGo/internal/game/items"
	"github.com/bmcszk/devilutionGo/internal/game/kernel"
	"github.com/bmcszk/devilutionGo/internal/game/monsters"
	"github.com/bmcszk/devilutionGo/internal/game/world"
)

// deathTapeCapacity is the monster budget the death-flow tapes place within.
const deathTapeCapacity = 4

// deathTape records the death flow's steps in the order the mechanism runs them.
type deathTape struct {
	// steps is every hook's name, appended as it runs.
	steps []string
	// reseeds is every reseed the flow asked for.
	reseeds []reseedCall
	// lootSeed is the seed the stream held when the loot hook ran.
	lootSeed uint32
	// drops collects the drop events the loot hook raised.
	drops []kernel.Event
}

// reseedCall is one re-anchor request.
type reseedCall struct {
	stream string
	seed   uint32
}

// countTape records the count one hook observed.
type countTape struct{ observed int32 }

// openItemTiles is the items.Tiles surface with no occupant at all.
type openItemTiles struct{}

func (openItemTiles) ItemSlotAt(world.Tile) int        { return 0 }
func (openItemTiles) OccupyItem(int, world.Tile) bool  { return true }
func (openItemTiles) ReleaseItem(int, world.Tile) bool { return true }
func (openItemTiles) CanPlaceItem(world.Tile) bool     { return true }

// TestKillReseedsBeforeItLoots pins THE RESEED LAW (monster.cpp:4013-4015):
// MonsterDeath re-anchors the stream to the dying monster's rndItemSeed BEFORE
// SpawnLoot, so the drop roll and everything after it read the re-anchored
// stream.
func TestKillReseedsBeforeItLoots(t *testing.T) {
	// given a registry whose monster carries a known item seed
	tape := &deathTape{}
	state := openState(t)
	reg := monsters.NewRegistry(monsters.NewTypeSet(twoTypes()), state, tape.options())

	id, ok := reg.Add(0, world.Tile{X: 20, Y: 20}, 0, zeroRnd, scriptedSeed(4242))
	if !ok {
		t.Fatal("Add refused the tile")
	}

	// when the monster is killed through the production attack path
	killOne(t, reg, id)

	// then the flow ran in upstream's order
	assertSteps(t, tape.steps, []string{"death-state", "reseed", "loot", "quest-kill", "death-area"})

	// and the reseed carried the monster's own item seed on the loot stream
	if len(tape.reseeds) != 1 || tape.reseeds[0].seed != 4242 {
		t.Fatalf("reseeds = %v, want one re-anchor to 4242", tape.reseeds)
	}

	// and the loot hook saw that same seed
	if tape.lootSeed != 4242 {
		t.Fatalf("loot ran with seed %d, want the re-anchored 4242", tape.lootSeed)
	}
}

// TestKillFlowIsSilentWithoutHooks pins the barebones answer: a registry built
// with no content hooks kills exactly as before and reseeds nothing.
func TestKillFlowIsSilentWithoutHooks(t *testing.T) {
	// given a registry with only the attack resolver wired
	state := openState(t)
	opts := tuning{capacity: 4, damage: 1 << 20}.options()
	reg := monsters.NewRegistry(monsters.NewTypeSet(twoTypes()), state, opts)

	id, ok := reg.Add(0, world.Tile{X: 20, Y: 20}, 0, zeroRnd, nil)
	if !ok {
		t.Fatal("Add refused the tile")
	}

	k := kernel.New(nil, nil)
	monsters.RegisterAttack(k, reg, &entities.Player{}, monsters.AttackConfig{
		Rnd: func(*kernel.Streams) kernel.Rnd { return zeroRnd },
	})

	// when the monster is killed
	k.Submit(kernel.Command{Kind: kernel.KindMouseAttack, A: 0, B: 0, C: int32(id)})
	events := k.Pass(1)

	// then the death is announced and nothing else happened
	if len(events) != 1 || events[0].Kind != kernel.KindMonsterDied {
		t.Fatalf("events = %v, want the death alone", events)
	}

	if reg.KillCount(0) != 1 {
		t.Fatalf("kill count = %d, want 1", reg.KillCount(0))
	}
}

// TestKillCountsBeforeTheReseed pins the count's position: MonsterKillCounts
// advances (monster.cpp:4006) before the stream is re-anchored (:4013).
func TestKillCountsBeforeTheReseed(t *testing.T) {
	// given a death tape whose quest hook records the count it observes
	tape := &deathTape{}
	counter := &countTape{}

	opts := tape.options()
	opts.Content.QuestKill = func(reg *monsters.Registry, _ int) { counter.observed = reg.KillCount(0) }

	state := openState(t)
	reg := monsters.NewRegistry(monsters.NewTypeSet(twoTypes()), state, opts)

	id, ok := reg.Add(0, world.Tile{X: 20, Y: 20}, 0, zeroRnd, nil)
	if !ok {
		t.Fatal("Add refused the tile")
	}

	// when the monster dies
	killOne(t, reg, id)

	// then the later hook already saw the kill counted
	if counter.observed != 1 {
		t.Fatalf("kill count seen by the quest hook = %d, want 1", counter.observed)
	}
}

// TestKillLootHookPlacesOnTheFloor pins the whole seam: the content's Loot hook
// runs the floor registry's own Loot, so one kill places exactly one item and
// announces it with the seed the stream was re-anchored to.
func TestKillLootHookPlacesOnTheFloor(t *testing.T) {
	// given a floor registry wired into a registry's loot hook
	floor := items.NewRegistry(openItemTiles{})
	tape := &deathTape{}
	opts := tape.options()
	opts.Content.Loot = lootInto(floor, tape)

	state := openState(t)
	reg := monsters.NewRegistry(monsters.NewTypeSet(twoTypes()), state, opts)

	id, ok := reg.Add(0, world.Tile{X: 45, Y: 45}, 0, zeroRnd, scriptedSeed(99))
	if !ok {
		t.Fatal("Add refused the tile")
	}

	// when the monster dies on its tile
	killOne(t, reg, id)

	// then exactly one item lies on the floor, announced with the re-anchored seed
	if floor.Count() != 1 {
		t.Fatalf("floor count = %d, want 1", floor.Count())
	}

	assertDropEvent(t, tape.drops)
}

// TestKillLootHookEventsLandInTheKillTrace pins the announcement half of the loot
// seam: a hook that places a drop REPORTS it, so the kill pass carries
// KindItemDropped on the trace — a drop nobody announces is invisible to a replay
// (ADR-018 law 5) and to the exporter's own readers.
func TestKillLootHookEventsLandInTheKillTrace(t *testing.T) {
	// given a floor registry wired into a registry's loot hook
	floor := items.NewRegistry(openItemTiles{})
	tape := &deathTape{}
	opts := tape.options()
	opts.Content.Loot = lootInto(floor, tape)

	state := openState(t)
	reg := monsters.NewRegistry(monsters.NewTypeSet(twoTypes()), state, opts)

	id, ok := reg.Add(0, world.Tile{X: 45, Y: 45}, 0, zeroRnd, scriptedSeed(99))
	if !ok {
		t.Fatal("Add refused the tile")
	}

	// when the monster dies on its tile
	events := killEvents(t, reg, id)

	// then the drop the hook placed is on the trace, before the death
	if len(events) != 2 {
		t.Fatalf("events = %v, want the drop and the death", events)
	}

	if events[0].Kind != kernel.KindItemDropped || events[0].A != 0 || events[0].Roll != 99 {
		t.Fatalf("event 0 = %+v, want ItemDropped{A:0, Roll:99}", events[0])
	}

	if events[1].Kind != kernel.KindMonsterDied {
		t.Fatalf("event 1 = %+v, want the death", events[1])
	}
}

// lootInto is the content loot hook a death-flow test wires: it runs the floor
// registry's own Loot and returns the event the placement raises.
func lootInto(floor *items.Registry, tape *deathTape) func(*monsters.Registry, int, world.Tile, string) []kernel.Event {
	return func(_ *monsters.Registry, id int, tile world.Tile, _ string) []kernel.Event {
		looter := items.Looter{Registry: floor, Rnd: zeroRnd}

		index, placed, ok := looter.Loot(alwaysDrop, id, tile)
		tape.steps = append(tape.steps, "loot")

		if !ok {
			return nil
		}

		event := items.DropEvent(index, placed, tape.lootSeed)
		tape.drops = append(tape.drops, event)

		return []kernel.Event{event}
	}
}

// options is the content a death-flow test injects: every hook records its own
// position.
func (t *deathTape) options() monsters.Options {
	return monsters.Options{
		Capacity: deathTapeCapacity, HitPointsShift: 6,
		RollHP: func(monsters.Type, kernel.Rnd) int { return 1 << 6 },
		Reseed: func(stream string, seed uint32) {
			t.steps = append(t.steps, "reseed")
			t.reseeds = append(t.reseeds, reseedCall{stream: stream, seed: seed})
			t.lootSeed = seed
		},
		Content: monsters.Content{
			Resolve: func(monsters.AttackInput, kernel.Rnd) (bool, int64) { return true, 1 << 20 },
			OnDeath: func(*entities.Monster) { t.steps = append(t.steps, "death-state") },
			Loot: func(*monsters.Registry, int, world.Tile, string) []kernel.Event {
				t.steps = append(t.steps, "loot")

				return nil
			},
			QuestKill:   func(*monsters.Registry, int) { t.steps = append(t.steps, "quest-kill") },
			OnDeathArea: func(*monsters.Registry, world.Tile) { t.steps = append(t.steps, "death-area") },
		},
	}
}

// alwaysDrop is a decision that reports one item every time.
func alwaysDrop(*items.Registry, int, world.Tile, kernel.Rnd) items.Decision {
	return items.Decision{Dropped: true, Item: entities.Item{Itype: 3, Seed: 5}}
}

// killOne runs one lethal attack through the production handler.
func killOne(t *testing.T, reg *monsters.Registry, id int) {
	t.Helper()

	killEvents(t, reg, id)
}

// killEvents runs one lethal attack through the production handler and returns
// the events its pass emitted.
func killEvents(t *testing.T, reg *monsters.Registry, id int) []kernel.Event {
	t.Helper()

	k := kernel.New(nil, nil)
	monsters.RegisterAttack(k, reg, &entities.Player{}, monsters.AttackConfig{
		Rnd: func(*kernel.Streams) kernel.Rnd { return zeroRnd },
	})
	k.Submit(kernel.Command{Kind: kernel.KindMouseAttack, A: 0, B: 0, C: int32(id)})

	return k.Pass(1)
}

// scriptedSeed is a raw-word source that answers one word per call: enough for
// the two seeds a placement takes.
func scriptedSeed(word uint32) kernel.Next {
	return func() uint32 { return word }
}

// assertSteps pins a recorded step list.
func assertSteps(t *testing.T, got, want []string) {
	t.Helper()

	if len(got) != len(want) {
		t.Fatalf("flow steps = %v, want %v", got, want)
	}

	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("flow step %d = %q, want %q (all: %v)", i, got[i], want[i], got)
		}
	}
}

// assertDropEvent pins the one drop event a loot hook raised.
func assertDropEvent(t *testing.T, drops []kernel.Event) {
	t.Helper()

	if len(drops) != 1 {
		t.Fatalf("drop events = %v, want one", drops)
	}

	event := drops[0]
	if event.Kind != kernel.KindItemDropped || event.A != 0 || event.Roll != 99 {
		t.Fatalf("drop event = %+v, want ItemDropped{A:0, Roll:99}", event)
	}
}
