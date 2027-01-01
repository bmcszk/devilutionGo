package integration_test

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/bmcszk/devilutionGo/internal/diablo/controls"
	"github.com/bmcszk/devilutionGo/internal/diablo/enums"
	"github.com/bmcszk/devilutionGo/internal/diablo/gamedata/itemgen"
	"github.com/bmcszk/devilutionGo/internal/diablo/gamesave"
	"github.com/bmcszk/devilutionGo/internal/diablo/inputbridge"
	diabloinventory "github.com/bmcszk/devilutionGo/internal/diablo/inventory"
	diabloitems "github.com/bmcszk/devilutionGo/internal/diablo/items"
	"github.com/bmcszk/devilutionGo/internal/diablo/levels"
	dmonsters "github.com/bmcszk/devilutionGo/internal/diablo/monsters"
	monsterai "github.com/bmcszk/devilutionGo/internal/diablo/monsters/ai"
	"github.com/bmcszk/devilutionGo/internal/engine/animation"
	"github.com/bmcszk/devilutionGo/internal/engine/demo"
	"github.com/bmcszk/devilutionGo/internal/game"
	"github.com/bmcszk/devilutionGo/internal/game/cursor"
	"github.com/bmcszk/devilutionGo/internal/game/entities"
	"github.com/bmcszk/devilutionGo/internal/game/items"
	"github.com/bmcszk/devilutionGo/internal/game/kernel"
	gamemonsters "github.com/bmcszk/devilutionGo/internal/game/monsters"
	coreai "github.com/bmcszk/devilutionGo/internal/game/monsters/ai"
	"github.com/bmcszk/devilutionGo/internal/game/objects"
	"github.com/bmcszk/devilutionGo/internal/game/player"
	"github.com/bmcszk/devilutionGo/internal/game/session"
	"github.com/bmcszk/devilutionGo/internal/game/testsupport"
	"github.com/bmcszk/devilutionGo/internal/game/vision"
	"github.com/bmcszk/devilutionGo/internal/game/world"
	"github.com/bmcszk/devilutionGo/internal/light"
	"github.com/bmcszk/devilutionGo/internal/persist"
)

const (
	// The committed tape of timerun demo 0.
	tapePinFixturePath = "../../internal/testdata/demo/demo_0.dmo.hex"
	// The boot's own kernel seed, restated because a seed is part of the trace hash
	// contract.
	tapePinKernelSeed uint32 = 0xdeadbeef
	// The tape's recorded lengths: its game ticks and the passes the adapter drains
	// (a tick AND a render record each close one kernel pass).
	tapePinGameTicks = 4853
	tapePinPasses    = 4853
	// tapeWiringUpstream is the committed wiring; tapeWiringNoKillReseed drops the
	// per-kill re-anchor for the oracle's mutation probe.
	tapeWiringUpstream tapeLaneWiring = iota
	tapeWiringNoKillReseed
	tapeWiringLiveAI

	referenceDungeonLevel = 1
	// The reference census's own smith counters and zoom word.
	referencePremiumCount = 6
	referencePremiumLevel = 1
	referenceAutoMapScale = 50
)

// tapePinTraceHash is the event-trace checksum of the tape replayed through the
// hydrated, destination-wired session after render frames stopped running GameLogic.
const tapePinTraceHash uint64 = 0x4bae1e8fe2636a7d

// waveOwnedKeys are the destination machine's own memory-map rows: they must not
// differ after the tape.
var waveOwnedKeys = []string{
	"game.player._pmode", "game.player.numberOfFrames",
	"game.player.ticksPerFrame", "game.player._ptargx", "game.player._ptargy",
	"game.player.destAction", "game.player.destParam1", "game.player.destParam2",
	"game.player.futureX", "game.player.futureY", "game.player.tileX", "game.player.tileY",
	"game.player.oldX", "game.player.oldY", "game.player.lastX", "game.player.lastY",
	"game.player._pLightRad", "game.player._pBFrames", "game.player._pDFrames",
	"game.player._pHFrames", "game.player._pNFrames", "game.player.plractive",
	"game.player.pfxnum", "game.viewX", "game.player._pSFrames", "game.player._pSFNum",
}

// waveDeviationKeys are the rows left differing with a named reason (see
// deviationOwnerOf). They are asserted to STILL differ: a session that closed them
// would have stepped a hero upstream never moves.
var waveDeviationKeys = []string{"game.player.walkpath"}

// tapeRun is one finished tape replay: the session it played on, its kernel, the
// folded trace hash and the pass accounting.
type tapeRun struct {
	lane   *tapeLane
	kernel *kernel.Kernel
	stats  game.DemoReplayStats
	hash   uint64
}

// tapeLane is the session the tape plays on.
type tapeLane struct {
	state    *world.State
	registry *gamemonsters.Registry
	floor    *items.Registry
	hero     *entities.Player
	view     *session.Session
	player   *player.Session
	visions  *light.VisionList
	lights   *light.LightList
	kernel   *kernel.Kernel
	streams  *kernel.Streams
	probe    *cursor.StateProbe
	tracker  *game.CursorTracker
	// queueFrame buffers a ProcessInput repeat command for the next tick.
	queueFrame func(kernel.Command)
	// lastRepeat is track.cpp's LastWalkingRequest cache.
	lastRepeat    repeatRequest
	hasLastRepeat bool
}

// repeatRequest is track.cpp's WalkingRequest: the action, the start tile every
// path search starts from, the destination, the walkability epoch and the
// lifeless-player mask (none in single player).
type repeatRequest struct {
	action int
	start  world.Tile
	dest   world.Tile
	gen    uint64
}

// tapeLaneWiring selects the RNG verb the lane's monster registry is given: the
// committed wiring re-anchors the session's one vanilla stream on a kill.
type tapeLaneWiring int

// tapeSession is the boot's half: the lane plus the kernel it feeds.
type tapeSession struct {
	lane   *tapeLane
	kernel *kernel.Kernel
}

// tapeHydrate is the replay's boot command.
type tapeHydrate struct{}

// tapeTargets is the monster surface the destination machine reads.
type tapeTargets struct{ registry *gamemonsters.Registry }

// tapePickup is the floor half of ACTION_PICKUPAITEM (the inventory add is the
// inventory machine's, home: the inventory bean).
type tapePickup struct {
	floor   *items.Registry
	state   *world.State
	hero    *entities.Player
	streams *kernel.Streams
}

// warriorAnimSource serves the warrior's committed animations row, typed here because
// the player package may not import the diablo layer and this package may.
type warriorAnimSource struct{ class int }

// TestTapeReplayFoldsToTheCommittedTraceHash pins the deterministic replay: the
// exact trace hash, the pass count, and that the tape's clicks reached a handler.
type tapePointer struct{ lane *tapeLane }

func TestTapeReplayFoldsToTheCommittedTraceHash(t *testing.T) {
	// when the committed tape replays through the hydrated, destination-wired
	// session
	run := replayTheTape(t)

	// then the trace folds to the committed literal
	if run.hash != tapePinTraceHash {
		t.Fatalf("trace hash = %#x, want the committed %#x", run.hash, tapePinTraceHash)
	}

	// and the replay ran the tape's whole length: every pass and every game tick
	if run.stats.Ticks != tapePinPasses {
		t.Fatalf("replay passes = %d, want the tape's %d", run.stats.Ticks, tapePinPasses)
	}

	if run.stats.Records.GameTicks != tapePinGameTicks {
		t.Fatalf("game ticks = %d, want the tape's %d", run.stats.Records.GameTicks, tapePinGameTicks)
	}

	// and the destination machine is ON the path: the recorded presses reached a
	// handler instead of resolving to nothing
	if got := run.commandsOf(kernel.KindMouseWalk, kernel.KindMouseAttack, kernel.KindMousePickup); got == 0 {
		t.Fatal("no walk/attack/pickup command reached the kernel: the click path resolved nothing")
	}

	// and the tape drove the hero: the hero's own pass ran once per pass
	if got := run.commandsOf(kernel.KindProcessPlayers); got != tapePinPasses {
		t.Fatalf("hero passes submitted = %d, want one per pass (%d)", got, tapePinPasses)
	}
}

// TestTapeExportDiffersOnlyByTheNamedDeviations pins the byte-equality ceiling: the
// differing set of the "game" entry must be exactly the families this wave cannot
// close, each with a named owner.
func TestTapeExportDiffersOnlyByTheNamedDeviations(t *testing.T) {
	// when the replayed session is exported beside the reference archive
	run := replayTheTape(t)
	actual := exportTapeSession(t, run)

	// when the project's own detail diff walks both streams
	diffs, err := persist.DetailDiffEntry(persist.EntryDetail{
		Entry: persist.GameEntryName, MemMapDir: parityMemMapDir, Mode: referenceMode,
	}, referenceStreamEntry(t), actual)
	if err != nil {
		t.Fatalf("DetailDiffEntry: %v", err)
	}

	// then every differing key belongs to a named family
	for _, key := range sortedDiffKeysOf(diffs) {
		if owner := deviationOwnerOf(key); owner == "" {
			t.Fatalf("diff %q has no named owner: this wave closed it or opened something new", key)
		}
	}

	assertOwnedKeysAreClosed(t, diffs)
	assertDeviationKeysStillDiffer(t, diffs)
}

func assertOwnedKeysAreClosed(t *testing.T, diffs map[string]int) {
	t.Helper()

	for _, key := range waveOwnedKeys {
		if _, ok := diffs[key]; ok {
			t.Fatalf("the wave's own key %q still differs after the tape: the destination machine did not run", key)
		}
	}
}

func assertDeviationKeysStillDiffer(t *testing.T, diffs map[string]int) {
	t.Helper()

	for _, key := range waveDeviationKeys {
		if _, ok := diffs[key]; !ok {
			t.Fatalf("the recorded deviation %q now compares equal: the tape stepped a PM_QUIT hero", key)
		}
	}
}

// deviationOwnerOf names the owning surface of a still-differing key, or "" when the
// key is one this wave owns and must have closed.
func deviationOwnerOf(key string) string {
	switch {
	case hasKeyPrefix(key, "game.monsters."), key == "game.MonsterKillCounts",
		key == "game.ActiveMonsters", key == "game.NumMonsters", key == "game.dMonster":
		return "the RNG stream decision (World level init)"
	case hasKeyPrefix(key, "game.levelSeeds."), key == "game.dObject", key == "game.dCorpse",
		key == "game.ActiveObjects", key == "game.AvailableObjects", key == "game.NumObjects",
		key == "game.ActiveLightCount", key == "game.ActiveLights",
		key == "game.VisionCount",
		key == "game.VisionId", key == "game.dItem", key == "game.dFlags":
		return "the level-generation bean (World level init)"
	case key == "game.AutomapView", key == "game.dLight", key == "game.dPreLight":
		return "the windowed/demo wave (cmd/devilutionGo/lane_export.go passes no Lights/AutomapView)"
	case hasKeyPrefix(key, "game.PremiumItems."), key == "game.ItemCount", key == "game.AvailableItems",
		key == "game.PremiumItemCount", key == "game.PremiumItemLevel":
		return "the stores feature"
	case key == "game.player.walkpath":
		return "the tape's PM_QUIT hero (upstream's ENTRY_LOAD skips InitPlayer)"
	case key == "game.player.currentFrame", key == "game.player.tickCounterOfCurrentFrame":
		return "render-tick parity: the reference-boot save is a post-demo snapshot; only GameTicks advance animation now"
	default:
		return ""
	}
}

func hasKeyPrefix(key, prefix string) bool {
	return len(key) >= len(prefix) && key[:len(prefix)] == prefix
}

// replayTheTape boots the session from the reference save and runs the tape.
func replayTheTape(t *testing.T) tapeRun {
	t.Helper()

	return replayTheTapeWired(t, tapeWiringUpstream)
}

// replayTheTapeWired is the same replay over a lane wired as wiring says; the
// oracle's mutation probe is its only other caller.
func replayTheTapeWired(t *testing.T, wiring tapeLaneWiring) tapeRun {
	t.Helper()

	return replayTheTapeFrom(t, referenceSource(t), wiring)
}

// replayTheTapeFrom is the same replay booted from a specific save: the reference
// save for the tape pin and the oracle's determinism half, the PRE-demo boot save for
// the live-boot oracle.
func replayTheTapeFrom(t *testing.T, source gamesave.Source, wiring tapeLaneWiring) tapeRun {
	t.Helper()

	return replayTheTapePrepared(t, source, wiring, nil)
}

// replayTheTapePrepared replays the tape over a lane a test may inspect first.
func replayTheTapePrepared(
	t *testing.T, source gamesave.Source, wiring tapeLaneWiring, prepare func(*tapeLane),
) tapeRun {
	t.Helper()

	src := newTapeLaneFrom(t, source, wiring)
	if prepare != nil {
		prepare(src.lane)
	}

	raw := readTapeFixture(t)
	geometry := tapeGeometry(t, raw)
	src.lane.tracker = game.NewCursorTracker(geometry, src.lane.probe, src.lane.state.Hero())

	replay := game.NewDemoReplay(src.kernel)
	src.lane.queueFrame = replay.QueueCommand
	replay.
		WithHydrate(tapeHydrate{}).
		WithPerTickVerbs(src.lane.perTickVerbs).
		WithClickRouter(src.lane.clickRouter()).
		WithPointer(src.lane.pointerSink()).
		WithFrameHook(src.lane.cursorFrame())

	hash, err := replay.ReplayUpstream(bytes.NewReader(raw))
	if err != nil {
		t.Fatalf("ReplayUpstream: %v", err)
	}

	return tapeRun{lane: src.lane, kernel: src.kernel, stats: replay.Stats(), hash: hash}
}

// newTapeLaneFrom builds the session over a specific source save.
func newTapeLaneFrom(t *testing.T, source gamesave.Source, wiring tapeLaneWiring) tapeSession {
	t.Helper()

	loaded, ok := source.Loaded()
	if !ok {
		t.Fatal("the production import could not decode the boot save")
	}
	loaded = attachLoadReplay(t, loaded, source)

	state := world.NewState()
	floor := items.NewRegistry(state)
	aiWorld := coreai.StateWorld{State: state, Sight: coreai.NewSight(state)}
	registry, streams := tapeRegistry(t, state, floor, loaded.Hero, wiring, tapeLevelTypes(t, source, loaded), aiWorld)
	state.SetMonsterView(registry)

	k := tapeKernel(state, registry, streams)
	registerTapeLane(k, registry, aiWorld, wiring)

	visions := light.NewVisionList()
	lights := light.NewLightList()
	objectRegistry := objects.NewRegistry(state)

	lane := &tapeLane{
		state: state, registry: registry, floor: floor, hero: loaded.Hero,
		view:    &session.Session{State: state, Monsters: registry, Floor: floor, Objects: objectRegistry, Hero: loaded.Hero},
		visions: visions, lights: lights, kernel: k, streams: streams,
		probe: cursor.NewStateProbe(state, registry).WithItems(floor).WithObjects(objectRegistry),
	}

	lane.view.Vision = vision.NewSessionVision(visions)

	// the hero's destination machine: the click verbs and the per-tick pass that
	// executes them at the action frame
	lane.player = player.New(state, loaded.Hero, player.Options{
		Anims:        warriorAnimSource{class: int(loaded.Hero.Class)},
		Targets:      tapeTargets{registry: registry},
		BlowOutcome:  tapeBlowOutcome(registry, loaded.Hero),
		DamageWeapon: tapeDamageWeapon(loaded.Hero),
		Pickup:       tapePickup{floor: floor, state: state, hero: loaded.Hero, streams: streams},
		AutoPickup:   tapeAutoGold(t, floor, state, loaded.Hero, streams).Collect,
		MoveVision:   func(tile world.Tile) { vision.ChangeXY(visions, tile) },
		Operate: inputbridge.NewObjectOperator(inputbridge.ObjectOperateConfig{
			Objects: objectRegistry, State: state, Floor: floor, Streams: streams, Monsters: registry,
			AIWorld: aiWorld, Corpus: loadParityCorpus(t), Env: diabloitems.DropEnv{Spawn: true},
			Level: func() int { return referenceDungeonLevel },
			Hero:  itemgen.HeroStats{MaxManaBase: loaded.Hero.MaxManaBase, MaxHPBase: loaded.Hero.MaxHPBase},
		}),
	})

	if !lane.player.SetPlrAnims() {
		t.Fatal("SetPlrAnims refused the committed class row")
	}

	player.RegisterClicks(k, lane.player)
	player.RegisterPlayers(k, lane.player)
	items.Register(k, floor)
	// The award rides the per-tick pass that kills (ADR-018 law 3): registration order is run order.
	dmonsters.RegisterExperienceOn(k, kernel.KindProcessPlayers, registry, loaded.Hero, dmonsters.ProgressionConfig{
		Ladder: chainLadder(t), Vitals: chainVitals(), Flags: enums.SimFlags{Spawn: true},
	})
	session.RegisterHydrate(k, lane.view, fixedSpanSource{loaded: loaded})
	vision.Register(k, state, visions, lights)

	return tapeSession{lane: lane, kernel: k}
}

func registerTapeLane(k *kernel.Kernel, registry *gamemonsters.Registry, aiWorld coreai.World, wiring tapeLaneWiring) {
	gamemonsters.RegisterPlacement(k, registry, gamemonsters.StreamPlacement)
	if wiring == tapeWiringLiveAI {
		monsterai.Register(k, aiWorld, registry)
	}
}

// killReseed is the registry's Reseed verb for this wiring: nil leaves the stream
// where it stands, through the registry's own nil-guard.
func (w tapeLaneWiring) killReseed(loot *diabloitems.Session) func(stream string, seed uint32) {
	if w == tapeWiringNoKillReseed {
		return nil
	}

	return loot.Reseed
}

// tapeRegistry builds the committed monster types over the session grid.
func tapeRegistry(
	t *testing.T, state *world.State, floor *items.Registry, hero *entities.Player, wiring tapeLaneWiring,
	types *gamemonsters.TypeTable, aiWorld coreai.World,
) (*gamemonsters.Registry, *kernel.Streams) {
	t.Helper()

	streams := kernel.NewStreams(tapePinKernelSeed,
		gamemonsters.StreamCombat, gamemonsters.StreamPlacement, items.StreamLoot)

	loot := diabloitems.NewSession(diabloitems.SessionConfig{
		Floor: floor, Streams: streams, Corpus: loadParityCorpus(t),
		// the reference tape is shareware
		Env:   diabloitems.DropEnv{Spawn: true},
		Level: func() int { return referenceDungeonLevel },
		Hero:  itemgen.HeroStats{MaxManaBase: hero.MaxManaBase, MaxHPBase: hero.MaxHPBase},
	})

	registry := gamemonsters.NewRegistry(types, state, dmonsters.Options(dmonsters.AttackConfig{
		BaseMeleeToHit: warriorBaseMeleeToHit,
		Reseed:         wiring.killReseed(loot),
		Loot:           loot.Loot,
		OnHit:          monsterai.HitHook(aiWorld),
		OnDeathArea:    monsterai.DeathHook(aiWorld),
		// The kill table a save writes is the session's own.
		KillSink: state.SetKillCount,
	}))

	return registry, streams
}

// tapeLevelTypes builds the level's slot-indexed type table: upstream resolves a
// monster's levelType through LevelMonsterTypes, not the global monstdat row.
func tapeLevelTypes(t *testing.T, source gamesave.Source, loaded session.Loaded) *gamemonsters.TypeTable {
	t.Helper()

	req := levels.LoadReplayRequest{
		Level: loaded.World.Level, LevelType: loaded.World.LevelType,
		Seed:   source.Span().DungeonSeeds[loaded.World.Level],
		Layout: loaded.World.Lay, Tables: loadReplayTables(t), Spawn: true,
	}
	rows, err := levels.LevelMonsterTypeRows(req, kernel.NewStreams(0))
	if err != nil {
		t.Fatalf("LevelMonsterTypeRows: %v", err)
	}
	global := loadParityTypes(t)
	types := make([]gamemonsters.Type, len(rows))
	for i, row := range rows {
		spec, ok := global.At(row)
		if !ok {
			t.Fatalf("monstdat row %d (slot %d) is missing", row, i)
		}
		types[i] = spec
	}
	return gamemonsters.NewTypeTable(types)
}

// tapeKernel builds the session gate over the state with every rule the tape's
// clicks are judged by.
func tapeKernel(state *world.State, registry *gamemonsters.Registry, streams *kernel.Streams) *kernel.Kernel {
	gate := world.NewSessionGate(state, state, 0)
	gate.SetPlacementView(registry)
	gate.SetHydrateView(state)
	gate.SetPathView(state)

	return kernel.New(gate, streams)
}

// commandsOf counts the commands of the given kinds the replay dispatched.
//
//nolint:revive // the kind x pass matrix is the AC; splitting it would hide which cell failed
func (r tapeRun) commandsOf(kinds ...kernel.Kind) int {
	total := 0

	for tick := range uint32(r.stats.Ticks) {
		for _, command := range r.kernel.TraceCommandsAt(tick) {
			for _, kind := range kinds {
				if command.Kind == kind {
					total++
				}
			}
		}
	}

	return total
}

// HydrateCommand implements game.HydrateSource.
func (tapeHydrate) HydrateCommand() (kernel.Command, bool) {
	return kernel.Command{Kind: kernel.KindHydrateSession}, true
}

func (t tapeTargets) MonsterAt(id int) (tile world.Tile, alive, ok bool) {
	monster, known := t.registry.At(id)
	if !known {
		return world.Tile{}, false, false
	}

	return world.Tile{X: monster.Position.Future.X, Y: monster.Position.Future.Y}, t.registry.Alive(id), true
}

func (p tapePickup) ItemTile(index int) (world.Tile, bool) {
	if !p.floor.Live(index) {
		return world.Tile{}, false
	}

	for y := range world.SizeY {
		for x := range world.SizeX {
			if p.state.Grid().Occupancy.Item[y][x] == index+1 {
				return world.Tile{X: x, Y: y}, true
			}
		}
	}

	return world.Tile{}, false
}

//nolint:revive // the pickup classification is the oracle path.
func (p tapePickup) Take(index int) bool {
	tile, ok := p.ItemTile(index)
	if !ok {
		return false
	}
	item, ok := p.floor.At(index)
	if !ok || !p.floor.Live(index) {
		return false
	}
	if diabloinventory.ItemType(item.Itype) == diabloinventory.ItemTypeGold && !p.placeGold(index, tile, item) {
		return false
	}
	if diabloinventory.ItemType(item.Itype) != diabloinventory.ItemTypeGold {
		if !p.placeAuto(index, tile, item) {
			return false
		}
	}
	if !p.floor.Delete(index) {
		return false
	}
	p.state.ReleaseItem(index, tile)

	return true
}

func (p tapePickup) placeAuto(_ int, _ world.Tile, item entities.Item) bool {
	inv := diabloinventory.New(p.hero, diabloinventory.Data{
		Sprite: testSpriteSize, Usable: func(int16) bool { return true },
		MaxGold:  diabloinventory.MaxGoldLimit,
		NextSeed: func() uint32 { return uint32(kernel.StreamNext(p.streams, kernel.VanillaStream).AdvanceRndSeed()) },
	})
	item.StatFlag = p.hero.Strength >= int(item.MinStr) &&
		p.hero.Magic >= int(item.MinMag) && p.hero.Dexterity >= int(item.MinDex)
	if isAutoEquipWeapon(diabloinventory.ItemType(item.Itype)) &&
		diabloinventory.CanEquip(item) && inv.AutoEquip(item) {
		return true
	}
	if inv.PlaceInBelt(item) {
		return true
	}
	if inv.Place(item) {
		return true
	}
	return false
}

func testSpriteSize(curs uint8) diabloinventory.Size {
	switch curs {
	case 66, 64:
		return diabloinventory.Size{Width: 1, Height: 3}
	case 83, 150:
		return diabloinventory.Size{Width: 2, Height: 2}
	case 118:
		return diabloinventory.Size{Width: 2, Height: 3}
	default:
		return diabloinventory.Size{Width: 1, Height: 1}
	}
}

func isAutoEquipWeapon(t diabloinventory.ItemType) bool {
	switch t {
	case diabloinventory.ItemTypeSword, diabloinventory.ItemTypeAxe,
		diabloinventory.ItemTypeBow, diabloinventory.ItemTypeMace:
		return true
	default:
		return false
	}
}

func (p tapePickup) placeGold(index int, tile world.Tile, item entities.Item) bool {
	inv := diabloinventory.New(p.hero, diabloinventory.Data{
		MaxGold:  diabloinventory.MaxGoldLimit,
		NextSeed: func() uint32 { return uint32(kernel.StreamNext(p.streams, kernel.VanillaStream).AdvanceRndSeed()) },
	})
	if inv.GoldAutoPlace(&item) {
		return true
	}
	p.floor.Put(index, item, tile)

	return false
}

func tapeAutoGold(
	t *testing.T, floor *items.Registry, state *world.State, hero *entities.Player, streams *kernel.Streams,
) diabloitems.AutoGold {
	t.Helper()

	return diabloitems.AutoGold{
		Floor: floor, State: state, Hero: hero, Enabled: tapeAutoGoldOption(t),
		NextSeed: func() uint32 {
			return uint32(kernel.StreamNext(streams, kernel.VanillaStream).AdvanceRndSeed())
		},
	}
}

// tapeAutoGoldOption reads the recorded autoGoldPickup option byte.
func tapeAutoGoldOption(t *testing.T) bool {
	t.Helper()
	reader := bytes.NewReader(readTapeFixture(t))
	if _, err := demo.ReadHeader(reader); err != nil {
		t.Fatalf("read tape header: %v", err)
	}
	settings, err := demo.ReadSettings(reader)
	if err != nil {
		t.Fatalf("read tape settings: %v", err)
	}

	return settings.Options[3] != 0
}

func (a warriorAnimSource) AnimRow(class int) (player.AnimRow, bool) {
	if class != a.class {
		return player.AnimRow{}, false
	}

	return player.AnimRow{
		UnarmedFrames: 16, UnarmedActionFrame: 9,
		UnarmedShieldFrames: 16, UnarmedShieldActionFrame: 9,
		SwordFrames: 16, SwordActionFrame: 9,
		SwordShieldFrames: 16, SwordShieldActionFrame: 9,
		BowFrames: 16, BowActionFrame: 11,
		AxeFrames: 20, AxeActionFrame: 10,
		MaceFrames: 16, MaceActionFrame: 9,
		MaceShieldFrames: 16, MaceShieldActionFrame: 9,
		StaffFrames: 16, StaffActionFrame: 11,
		IdleFrames: 10, WalkingFrames: 8, BlockingFrames: 2, DeathFrames: 20,
		CastingFrames: 20, RecoveryFrames: 6, TownIdleFrames: 20, TownWalkingFrames: 8,
		CastingActionFrame: 14,
	}, true
}

// perTickVerbs parks the tick's verbs before the pass, in the order GameLogic runs
// them.
func (l *tapeLane) perTickVerbs(tick uint32) {
	l.kernel.Submit(kernel.Command{Tick: tick, Kind: kernel.KindProcessPlayers})
	l.kernel.Submit(kernel.Command{Tick: tick, Kind: kernel.KindProcessMonsters})
	l.kernel.Submit(kernel.Command{Tick: tick, Kind: kernel.KindProcessItems})
	l.kernel.Submit(kernel.Command{Tick: tick, Kind: kernel.KindProcessVision})
}

// clickRouter resolves the tape's presses through the tracked cursor.
func (l *tapeLane) clickRouter() *game.ClickRouter {
	return game.NewClickRouter(l.state, nil).WithResolver(
		func(x, y uint16) game.CursorState {
			state, ok := l.tracker.Click(x, y)
			if !ok {
				state.Held = true
			}
			return state
		},
		func(state game.CursorState) (kernel.Command, bool) {
			return inputbridge.MousePathCommandForCursor(
				state, controls.MousePathTarget{X: state.Tile.X, Y: state.Tile.Y})
		},
	)
}

func tapeGeometry(t *testing.T, raw []byte) game.ScreenGeometry {
	t.Helper()

	reader := bytes.NewReader(raw)
	if _, err := demo.ReadHeader(reader); err != nil {
		t.Fatalf("read tape header: %v", err)
	}
	settings, err := demo.ReadSettings(reader)
	if err != nil {
		t.Fatalf("read tape settings: %v", err)
	}

	return game.ScreenGeometry{Width: int(settings.Width), Height: int(settings.Height)}
}

func (p tapePointer) MouseMotion(x, y uint16) { p.lane.tracker.MouseMove(x, y) }
func (p tapePointer) Button(down bool)        { p.lane.tracker.Button(down) }
func (p tapePointer) ButtonEvent(button uint8, down bool) {
	p.lane.tracker.ButtonEvent(button, down)
}

func (p tapePointer) KeyDown(sym uint32) {
	switch sym {
	case 105:
		p.lane.tracker.ToggleInventory()
	case 99:
		p.lane.tracker.ToggleCharacter()
	case 27:
		p.lane.tracker.ClosePanels()
	default:
	}
}

func (tapePointer) KeyUp(uint32) {}

func (l *tapeLane) pointerSink() game.PointerSink { return tapePointer{lane: l} }

func (l *tapeLane) cursorFrame() func(tick uint32, progress uint8) {
	return func(_ uint32, progress uint8) {
		if l.hero == nil {
			return
		}
		if l.hero.Mode == entities.ModeWalk {
			l.tracker.ResolveFrameWalking(l.state.Hero(), l.hero.Direction, l.hero.AnimInfo, progress)
		} else {
			l.tracker.ResolveFrame(l.state.Hero())
		}
		l.repeatPlayerAction(progress)
	}
}

// repeatPlayerAction is RepeatPlayerAction (track.cpp:126-193), the ProcessInput
// half that runs on both GameTicks and render frames.
func (l *tapeLane) repeatPlayerAction(progress uint8) {
	if l.queueFrame == nil || !l.tracker.ButtonHeld() || l.hero.DestAction != player.ActionNone {
		return
	}
	if !l.canChangeAction() {
		return
	}
	switch {
	case l.tracker.ActionAttack():
		l.repeatAttack()
	case l.tracker.ActionWalk():
		l.repeatWalk(progress)
	default:
	}
}

func (l *tapeLane) canChangeAction() bool {
	h := l.hero
	switch h.Mode {
	case entities.ModeStand:
		return true
	case entities.ModeAttack:
		return h.AnimInfo.CurrentFrame >= h.AFNum
	case entities.ModeWalk:
		return h.AnimInfo.IsLastFrame()
	default:
		return false
	}
}

func (l *tapeLane) repeatAttack() {
	cur := l.tracker.Cursor()
	if cur.Monster == cursor.None {
		return
	}
	monster, ok := l.registry.At(cur.Monster)
	if !ok {
		return
	}
	target := world.Tile{X: monster.Position.Future.X, Y: monster.Position.Future.Y}
	start := world.Tile{X: l.hero.Position.Future.X, Y: l.hero.Position.Future.Y}
	if walkingDistance(start, target) > 1 && l.repeatRedundant(2, start, target) {
		return
	}
	l.queueFrame(kernel.Command{Kind: kernel.KindMouseAttack, C: int32(cur.Monster)})
}

func (l *tapeLane) repeatWalk(progress uint8) {
	tile := l.tracker.Cursor().Tile
	if !world.InDungeonBounds(tile.X, tile.Y) {
		return
	}
	if l.hero.Mode != entities.ModeStand {
		sink := &animation.ProgressSink{ProgressToNextGameTick: progress}
		if l.hero.Mode != entities.ModeWalk || l.hero.AnimInfo.FrameToUseForRendering(sink) <= 6 {
			return
		}
	}
	if tile == l.targetPosition() {
		return
	}
	start := world.Tile{X: l.hero.Position.Future.X, Y: l.hero.Position.Future.Y}
	if l.repeatRedundant(1, start, tile) {
		return
	}
	l.queueFrame(kernel.Command{Kind: kernel.KindMouseWalk, A: int32(tile.X), B: int32(tile.Y)})
}

func (l *tapeLane) repeatRedundant(action int, start, dest world.Tile) bool {
	req := repeatRequest{action: action, start: start, dest: dest, gen: l.state.WalkabilityGeneration()}
	if l.hasLastRepeat && l.lastRepeat == req {
		return true
	}
	l.lastRepeat = req
	l.hasLastRepeat = true
	return false
}

// targetPosition is Player::GetTargetPosition (player.cpp:1642-1658): the tile
// the queued path ends on, starting from position.future.
func (l *tapeLane) targetPosition() world.Tile {
	offsetX := [8]int{0, -1, 1, 0, -1, 1, 1, -1}
	offsetY := [8]int{-1, 0, 0, 1, -1, -1, 1, 1}
	target := world.Tile{X: l.hero.Position.Future.X, Y: l.hero.Position.Future.Y}
	for _, step := range l.hero.Walkpath {
		if step == player.WalkNone {
			break
		}
		if step > 0 {
			target.X += offsetX[step-1]
			target.Y += offsetY[step-1]
		}
	}
	return target
}

func walkingDistance(a, b world.Tile) int {
	dx, dy := a.X-b.X, a.Y-b.Y
	if dx < 0 {
		dx = -dx
	}
	if dy < 0 {
		dy = -dy
	}
	return max(dx, dy)
}

func exportTapeSession(t *testing.T, run tapeRun) []byte {
	t.Helper()

	return writeAndReadTapeArchive(t, tapeSaveRequest(t, run))
}

// exportTapeArchive writes the replayed session's archive and returns its path: the
// oracle compares two whole archives, so it needs the file, not the decoded entry.
func exportTapeArchive(t *testing.T, run tapeRun) string {
	t.Helper()

	request := tapeSaveRequest(t, run)

	path, err := persist.SaveNamespace{Spawn: true}.SavePath(t.TempDir(), 0, persist.DemoActualPrefix(0))
	if err != nil {
		t.Fatalf("actual archive path: %v", err)
	}

	if err := persist.WriteHeroDemoArchive(path, request.Mode, request); err != nil {
		t.Fatalf("WriteHeroDemoArchive: %v", err)
	}

	return path
}

// tapeSaveRequest builds the composer's input from a replayed session.
func tapeSaveRequest(t *testing.T, run tapeRun) persist.SaveGameDataRequest {
	t.Helper()

	level, levelType, _ := run.lane.state.Level()
	heroTile := run.lane.state.Hero()

	hero := *run.lane.hero
	hero.PlrLevel = uint8(level)

	request, err := persist.SaveRequestFromSession(persist.SessionState{
		Mode: referenceMode,
		Header: persist.GameHeader{
			Spawn: true, CurrLevel: uint32(level), LevelType: uint32(levelType),
			ViewX: int32(heroTile.X), ViewY: int32(heroTile.Y),
		},
		Hero: persist.PlayerRecord{
			Player: hero, Mode: referenceMode,
			// The derived words are the save's own: re-deriving them would write words
			// the save never held.
			Words: referenceBlockWords(t),
		},
		LevelSeed:      run.lane.state.LoadedLevelSeed(),
		LevelType:      int32(levelType),
		HeroTile:       heroTile,
		KillCounts:     run.lane.state.KillCounts(),
		Monsters:       tapeMonsters(run.lane.registry),
		Grid:           run.lane.state.Grid(),
		DroppedItems:   tapeDroppedItems(run.lane.floor),
		UniqueItemFlag: make([]bool, persist.UniqueItemFlagSlots),
		Quests:         chainQuests(t),
		AutomapActive:  true,
		AutoMapScaleX:  referenceAutoMapScale,
		// The store counters are the reference census's: the lane has no live stock
		// (home: the stores feature).
		PremiumCount: referencePremiumCount,
		PremiumLevel: referencePremiumLevel,
	})
	if err != nil {
		t.Fatalf("SaveRequestFromSession: %v", err)
	}

	return request
}

func writeAndReadTapeArchive(t *testing.T, request persist.SaveGameDataRequest) []byte {
	t.Helper()

	path, err := persist.SaveNamespace{Spawn: true}.SavePath(t.TempDir(), 0, persist.DemoActualPrefix(0))
	if err != nil {
		t.Fatalf("actual archive path: %v", err)
	}

	if err := persist.WriteHeroDemoArchive(path, request.Mode, request); err != nil {
		t.Fatalf("WriteHeroDemoArchive: %v", err)
	}

	entry, err := persist.ReadArchiveEntry(
		persist.LegacySVStore{Path: path, Mode: request.Mode}, persist.GameEntryName)
	if err != nil {
		t.Fatalf("read exported game entry: %v", err)
	}

	return entry
}

// tapeMonsters freezes the registry's live monsters in id order, with the
// row-derived values SaveMonster reads from the data tables.
func tapeMonsters(registry *gamemonsters.Registry) []persist.SessionMonster {
	live := make([]persist.SessionMonster, 0, registry.Count())

	for id := range registry.Count() {
		monster, ok := registry.At(id)
		if !ok {
			continue
		}

		stats, ok := registry.Type(id)
		if !ok {
			continue
		}

		live = append(live, persist.SessionMonster{
			ID: uint32(id), Monster: *monster,
			Derived: persist.MonsterDerived{Level: int8(stats.Level), Experience: uint16(stats.Experience)},
		})
	}

	return live
}

func tapeDroppedItems(floor *items.Registry) *persist.DroppedItems {
	block := persist.DroppedItems{ActiveCount: floor.Count()}

	for _, index := range floor.ActiveIndexes()[:block.ActiveCount] {
		item, ok := floor.At(index)
		if !ok {
			continue
		}

		block.Records = append(block.Records, persist.ItemSaveFromEntities(item).Encode(referenceMode))
	}

	return &block
}

func readTapeFixture(t *testing.T) []byte {
	t.Helper()

	body, err := os.ReadFile(filepath.Clean(tapePinFixturePath))
	if err != nil {
		t.Fatalf("read committed tape: %v", err)
	}

	raw, err := testsupport.DecodeXXD(body)
	if err != nil {
		t.Fatalf("decode committed tape: %v", err)
	}

	return raw
}

// referenceBlockWords reads the reference block's derived words off the committed
// save through the production import.
func referenceBlockWords(t *testing.T) persist.PlayerBlockWords {
	t.Helper()

	words := referenceSource(t).Span().Words

	if words.AFNum == 0 {
		t.Fatal("the reference block carries no _pAFNum: the import decoded nothing")
	}

	return words
}
