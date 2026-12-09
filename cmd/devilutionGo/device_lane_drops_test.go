package main

import (
	"testing"

	"github.com/bmcszk/devilutionGo/internal/engine"
	"github.com/bmcszk/devilutionGo/internal/game"
	gameitems "github.com/bmcszk/devilutionGo/internal/game/items"
	"github.com/bmcszk/devilutionGo/internal/game/kernel"
	gamemonsters "github.com/bmcszk/devilutionGo/internal/game/monsters"
	"github.com/bmcszk/devilutionGo/internal/game/world"
	"github.com/bmcszk/devilutionGo/internal/persist"
)

// The lane's production-reach constants: the census monster type that stands in
// for a dungeon kill, the tile offsets it is placed on, and the hero's damage
// words for the probe (a real weapon's, not the loadout's — the loadout is C1's).
const (
	dropProbeType   = "MT_RFALLSP"
	dropProbeDamage = 1000
	dropProbeLimit  = 8
	dropProbeTicks  = 64
)

// TestDeviceLane_KillReachesTheDropPipeline is the production-reach proof for the
// content-parity pipeline: the lane's own boot wires the floor registry, the loot
// stream's re-anchor and the drop decision, so a kill driven through the lane's
// kernel (the production attack handler, the production death flow) places an item
// on the floor, announces it on the trace with the dying monster's own item seed,
// and the live export carries the floor's items.
//
// Nothing here is wired by the test: the type table, the corpus, the loot session
// and the attack handler are the boot's (bootDeviceLane -> bootLaneContent ->
// bootMonsterRegistry), which is the review's whole point — before this round the
// lane had no drop hook at all and a kill could not produce an item.
func TestDeviceLane_KillReachesTheDropPipeline(t *testing.T) {
	// given the wired lane
	src := &engine.MockTickSource{}
	g := game.NewGame(src)
	lane := bootDeviceLane(src, g)

	if lane.contentErr != nil {
		t.Fatalf("boot content: %v", lane.contentErr)
	}

	if lane.content.loot == nil || lane.floor == nil {
		t.Fatal("boot wired no loot session or no floor registry, want both")
	}

	// and the hero's probe weapon, since the loadout that supplies one is C1's
	lane.hero.IMinDam, lane.hero.IMaxDam = dropProbeDamage, dropProbeDamage

	// when census monsters are placed through the production placement verb and
	// the hero kills them through the production attack handler
	seed := placeAndKillUntilDropped(t, lane, g)

	// then the kill's drop lies on the floor
	if lane.content.loot.Err() != nil {
		t.Fatalf("loot session failed: %v", lane.content.loot.Err())
	}

	if lane.floor.Count() == 0 {
		t.Fatalf("floor count = 0 after %d kills, want the drop the kill path places", dropProbeLimit)
	}

	// and the trace announced it, anchored to the dying monster's item seed
	assertLootEvent(t, g.Kernel.Trace(), seed)

	// and the export carries the live floor and the exporter's required inputs
	assertExportCarriesTheFloor(t, lane)
}

// assertExportCarriesTheFloor pins the export leg: the request the live lane
// assembles carries the floor's items, the mode's quest set and a full unique
// flag array — the three inputs the exporter refuses to synthesize.
func assertExportCarriesTheFloor(t *testing.T, lane *deviceLane) {
	t.Helper()

	request, err := lane.exportRequest()
	if err != nil {
		t.Fatalf("exportRequest: %v", err)
	}

	floor := lane.floor.Count()

	if int(request.Header.ActiveItems) != floor || len(request.DroppedItems.Records) != floor {
		t.Fatalf("exported items = (%d header, %d records), want the floor's %d",
			request.Header.ActiveItems, len(request.DroppedItems.Records), floor)
	}

	if want := persist.LevelCountsFor(persist.GameMode{}).Quests; len(request.Quests) != want {
		t.Fatalf("exported quests = %d, want the mode's %d", len(request.Quests), want)
	}

	if len(request.UniqueItemFlag) != persist.UniqueItemFlagSlots {
		t.Fatalf("exported unique flags = %d, want %d", len(request.UniqueItemFlag), persist.UniqueItemFlagSlots)
	}

	// and the store's compared counters are the census's, not blanks
	if request.PremiumCount != referencePremiumCount || request.PremiumLevel != referencePremiumLevel {
		t.Fatalf("exported premium counters = %d/%d, want the census's %d/%d",
			request.PremiumCount, request.PremiumLevel, referencePremiumCount, referencePremiumLevel)
	}
}

// placeAndKillUntilDropped places census monsters one at a time and kills each
// through the lane's kernel, until one of the kills drops something (the drop roll
// is SpawnItem's own, items.cpp:3258-3266: above 40 nothing drops). It returns the
// item seed of the monster whose kill dropped.
func placeAndKillUntilDropped(t *testing.T, lane *deviceLane, g *game.Game) uint32 {
	t.Helper()

	typeIndex, ok := lane.content.types.IndexOf(dropProbeType)
	if !ok {
		t.Fatalf("committed monstdat has no %s row", dropProbeType)
	}

	for attempt := range dropProbeLimit {
		id := placeProbeMonster(t, lane, g, typeIndex, attempt)

		monster, ok := lane.monsters.At(id)
		if !ok {
			t.Fatalf("At(%d) = false after placement", id)
		}

		seed := monster.RndItemSeed

		killProbeMonster(t, lane, g, id)

		if lane.floor.Count() > 0 {
			return seed
		}
	}

	return 0
}

// placeProbeMonster submits one placement command on the attempt's tile and
// returns the id the registry assigned.
func placeProbeMonster(t *testing.T, lane *deviceLane, g *game.Game, typeIndex, attempt int) int {
	t.Helper()

	tile := world.Tile{X: heroSpawnX - attempt, Y: heroSpawnY + 1}

	if !g.Kernel.Submit(kernel.Command{
		Kind: kernel.KindPlaceMonster, A: int32(typeIndex), B: int32(tile.X), C: int32(tile.Y), Tick: g.TickCount,
	}) {
		t.Fatalf("gate refused the placement on %v", tile)
	}

	// the game's own tick driver: it submits the hero's per-tick verb and runs the
	// tick's one ordered pass (diablo.cpp:1526-1531)
	g.GameLogic()

	if lane.monsters.Count() != attempt+1 {
		t.Fatalf("monster count = %d, want %d", lane.monsters.Count(), attempt+1)
	}

	ids := lane.monsters.ActiveIDs()

	return ids[len(ids)-1]
}

// killProbeMonster clicks id ONCE and lets the hero's own tick driver play the
// swing out: the click ARMS ACTION_ATTACKMON and the blow lands on the action
// frame (_pAFNum-1, player.cpp:792), so a kill takes a swing, not a command.
func killProbeMonster(t *testing.T, lane *deviceLane, g *game.Game, id int) {
	t.Helper()

	if !g.Kernel.Submit(kernel.Command{
		Kind: kernel.KindMouseAttack, B: gamemonsters.VerbIDAttack, C: int32(id), Tick: g.TickCount,
	}) {
		t.Fatalf("gate refused the attack click on monster %d", id)
	}

	for range dropProbeTicks {
		if !lane.monsters.Alive(id) {
			return
		}

		g.GameLogic()
	}

	t.Fatalf("the hero did not kill monster %d in %d ticks", id, dropProbeTicks)
}

// assertLootEvent pins the drop the trace must carry: one ItemDropped on the loot
// stream, anchored to the seed the kill re-anchored the stream to.
func assertLootEvent(t *testing.T, trace []kernel.Event, seed uint32) {
	t.Helper()

	for _, event := range trace {
		if event.Kind != kernel.KindItemDropped {
			continue
		}

		if event.Stream != gameitems.StreamLoot {
			t.Fatalf("drop event stream = %q, want %q", event.Stream, gameitems.StreamLoot)
		}

		if event.Roll != seed {
			t.Fatalf("drop event roll = %d, want the monster's rndItemSeed %d", event.Roll, seed)
		}

		return
	}

	t.Fatalf("trace carries no %q event: the kill path dropped nothing", kernel.KindItemDropped)
}
