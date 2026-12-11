package integration_test

// Slice 2c: THE TAPE PIN.
//
// The committed timerun demo 0 tape (internal/testdata/demo/demo_0.dmo.hex) is
// replayed through a session that BOOTS FROM THE REFERENCE SAVE and has the hero's
// destination machine wired the way the window's lane wires it: the recorded
// clicks resolve through the engine's own pixel-to-tile seam and the production
// cursor probe, the bridge's own verb row (LeftMouseCmd) names the command, and
// the tick's parked verbs (the hero pass, the monsters' AI pass, the reveal pass)
// are submitted BEFORE the pass that dispatches them. Then the session is exported
// and the project's own detail diff walks the "game" entry against the reference
// archive.
//
// What this pin proves is TWO things, and they are different:
//
//  1. the replay is deterministic AND the destination machine is on the path: the
//     trace hash is a committed literal, the tape's clicks reach a handler, and
//     the hero's pass ran on every pass;
//  2. the export is byte-equal on every key the three goal7 waves own, and the
//     differing set is EXACTLY the named-deviation set — the monster CONTENT (the
//     RNG stream decision's residual), the level layout (the level-generation
//     bean) and the stores' premium stock. Anything else fails here by name.

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/bmcszk/devilutionGo/internal/diablo/controls"
	"github.com/bmcszk/devilutionGo/internal/diablo/gamedata/itemgen"
	"github.com/bmcszk/devilutionGo/internal/diablo/gamesave"
	"github.com/bmcszk/devilutionGo/internal/diablo/inputbridge"
	diabloitems "github.com/bmcszk/devilutionGo/internal/diablo/items"
	dmonsters "github.com/bmcszk/devilutionGo/internal/diablo/monsters"
	"github.com/bmcszk/devilutionGo/internal/game"
	"github.com/bmcszk/devilutionGo/internal/game/cursor"
	"github.com/bmcszk/devilutionGo/internal/game/entities"
	"github.com/bmcszk/devilutionGo/internal/game/items"
	"github.com/bmcszk/devilutionGo/internal/game/kernel"
	gamemonsters "github.com/bmcszk/devilutionGo/internal/game/monsters"
	"github.com/bmcszk/devilutionGo/internal/game/player"
	"github.com/bmcszk/devilutionGo/internal/game/session"
	"github.com/bmcszk/devilutionGo/internal/game/testsupport"
	"github.com/bmcszk/devilutionGo/internal/game/vision"
	"github.com/bmcszk/devilutionGo/internal/game/world"
	"github.com/bmcszk/devilutionGo/internal/light"
	"github.com/bmcszk/devilutionGo/internal/persist"
)

const (
	// tapePinFixturePath is the committed tape of timerun demo 0.
	tapePinFixturePath = "../../internal/testdata/demo/demo_0.dmo.hex"
	// tapePinKernelSeed is the kernel's RNG seed for the tape run: the boot's own
	// value (cmd/devilutionGo/device_lane.go's kernelSeed), restated here because a
	// seed is part of the trace hash contract.
	tapePinKernelSeed uint32 = 0xdeadbeef
	// tapePinGameTicks and tapePinPasses are the tape's recorded lengths:
	// demo_0.replay_stats.tsv's tape_game_ticks (the game ticks the stream
	// recorded) and replay_passes (what the adapter drains — a tick AND a render
	// record each close one kernel pass, demomode.cpp:539-542).
	tapePinGameTicks = 4853
	tapePinPasses    = 14560
	// tapeWiringUpstream is the committed wiring (this pin's own).
	tapeWiringUpstream tapeLaneWiring = iota
	// tapeWiringNoKillReseed drops the per-kill re-anchor.
	tapeWiringNoKillReseed

	// referenceDungeonLevel is the level the reference tape plays on
	// (demo_0.reference_census.tsv's currlevel row).
	referenceDungeonLevel = 1
	// referencePremiumCount and referencePremiumLevel are the reference census's
	// own smith counters (the stores feature owns generating a live stock).
	referencePremiumCount = 6
	referencePremiumLevel = 1
	// referenceAutoMapScale is the stream's zoom word (loadsave.cpp:2925-2926).
	referenceAutoMapScale = 50
)

// tapePinTraceHash is THE NEW ORACLE: the event-trace checksum of the tape
// replayed through the hydrated, destination-wired session, frozen by this pin's
// first GREEN run. The OLD observables the pass-order correction and the clicked
// verbs moved, each by name:
//
//	the pre-wave tree (hydrate only, no click path):   0x5f76fe9936c27d6f
//	the wired tree (verbs parked, no camera resolver): 0x22e12f9f41d70133
//	the wired tree, the tile seam over the surface:    0xe7ed9e2a40e8e064
//	the wired tree, the seam over the VIEWPORT:        0x0a6e967328622477
//
// The last row is the live-boot wave's: game.ScreenToTile counted its tile rows
// over the 480-pixel surface instead of the 352-pixel viewport the main panel
// leaves (control_panel.cpp:244-276), so every recorded press landed two tiles
// north-west of the tile upstream resolves (cursor.cpp:726-760). The replay booted
// from THIS save cannot consume the resolved destination — its hero is in PM_QUIT
// — but the armed path is traced, so the corrected tile shows up as a new
// PlayerPathed payload and the folded trace moves even though no hero steps. See
// the live-boot oracle (liveboot_oracle_test.go) for the same seam over a hero who
// walks.
const tapePinTraceHash uint64 = 0x0a6e967328622477

// waveOwnedKeys are the memory-map rows the bean's acceptance criteria name as
// ABSENT after this wave — the destination machine's own state.
var waveOwnedKeys = []string{
	"game.player._pmode", "game.player.currentFrame", "game.player.numberOfFrames",
	"game.player.ticksPerFrame", "game.player._ptargx", "game.player._ptargy",
	"game.player.destAction", "game.player.destParam1", "game.player.destParam2",
	"game.player.futureX", "game.player.futureY", "game.player.tileX", "game.player.tileY",
	"game.player.oldX", "game.player.oldY", "game.player.lastX", "game.player.lastY",
	"game.player._pLightRad", "game.player._pBFrames", "game.player._pDFrames",
	"game.player._pHFrames", "game.player._pNFrames", "game.player.plractive",
	"game.player.pfxnum", "game.viewX", "game.player._pSFrames", "game.player._pSFNum",
}

// waveDeviationKeys are the rows this wave leaves differing with a NAMED reason
// (deviationOwnerOf names it). They are asserted to STILL differ: a session that
// closed them would have stepped a hero upstream never moves.
//
// game.player.walkpath is that row, and the reason is a MEASURED fact, not a
// stub: the reference save's hero is in PM_QUIT (mode 11, the menu-quit stance
// GamemenuNewGame writes, gamemenu.cpp:105-108) and upstream loads it through
// `LoadGame(true)` -> `LoadGameLevel(firstflag, ENTRY_LOAD)`, where
// `LoadGameLevelInitPlayers` SKIPS `InitPlayer` exactly for `ENTRY_LOAD`
// (diablo.cpp:3223-3224).
//
// Upstream's ProcessPlayers do-while DOES call CheckNewPath for that hero — the
// call is unconditional in the loop body (player.cpp:3056); what makes it a
// no-op is CheckNewPath's OWN `_pmode == PM_STAND` guards (player.cpp:1119,
// :1192), which a PM_QUIT hero never passes, so the clicked path is never
// stepped and the reference walkpath stays all WALK_NONE while the tape's clicks
// still arm paths. Reproducing that IS the parity. (The 4 differing slots are
// the camera seam's too: the replay starts from the END-state save, so the
// original recording's click targets and the replay's differ — PM_QUIT only
// explains why NEITHER side consumes the path.)
var waveDeviationKeys = []string{"game.player.walkpath"}

// tapeRun is one finished tape replay: the session it played on, its kernel, the
// folded trace hash and the pass accounting.
type tapeRun struct {
	lane   *tapeLane
	kernel *kernel.Kernel
	stats  game.DemoReplayStats
	hash   uint64
}

// tapeLane is the session the tape plays on: the world slice, the two registries,
// the hero entity the save carries, and the destination machine over them.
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
	probe    *cursor.StateProbe
}

// tapeLaneWiring selects the RNG verb the lane's monster registry is given. The
// committed wiring is upstream's: a kill re-anchors the session's one vanilla
// stream to the dying monster's own seed before its drop roll
// (monster.cpp:4013-4015, SetRndSeed(monster.rndItemSeed) then SpawnLoot). The
// goal7 oracle's mutation probe uses the other value: the same replay with that
// re-anchor left out, so the drop rolls read the stream's standing state instead
// of the monster's seed.
type tapeLaneWiring int

// tapeSession is the boot's half: the lane plus the kernel it feeds.
type tapeSession struct {
	lane   *tapeLane
	kernel *kernel.Kernel
}

// tapeHydrate is the replay's boot command: the session's registered handler reads
// the save through the source the lane passed.
type tapeHydrate struct{}

// tapeTargets is the monster surface the destination machine reads.
type tapeTargets struct{ registry *gamemonsters.Registry }

// tapePickup is the floor half of ACTION_PICKUPAITEM: the item leaves the floor
// (the inventory add is the inventory machine's, home: the inventory bean).
type tapePickup struct {
	floor *items.Registry
	state *world.State
}

// warriorAnimSource serves the warrior's committed animations.tsv row, typed here
// because the player package may not import the diablo layer and this package may:
// the numbers are the fixture internal/diablo/txtdata reads at
// classes_test.go:225-241.
type warriorAnimSource struct{ class int }

// TestTapeReplayFoldsToTheCommittedTraceHash pins the deterministic replay: the
// exact trace hash, the pass count, and that the tape's clicks reached a handler.
//
// The pinned counts are UPSTREAM-DEVIANT: Ticks and ProcessPlayers are 14560, one
// hero pass per recorded RECORD, where upstream runs the game loop once per
// GameTick only (demomode.cpp:719 / diablo.cpp:925-941) — 4853 on this tape. The
// deviation is named in the liveboot wave log (defect #2) with its fix ready, and
// the counts stay pinned so they move with the hash deliberately, never by drift.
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

// TestTapeExportDiffersOnlyByTheNamedDeviations pins the byte-equality ceiling
// after this wave: export the replayed session, walk the "game" entry with the
// project's own detail diff, and require the differing set to be exactly the
// families this wave cannot close, each with a named owner.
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

// assertOwnedKeysAreClosed fails on any of the wave's own keys still differing.
func assertOwnedKeysAreClosed(t *testing.T, diffs map[string]int) {
	t.Helper()

	for _, key := range waveOwnedKeys {
		if _, ok := diffs[key]; ok {
			t.Fatalf("the wave's own key %q still differs after the tape: the destination machine did not run", key)
		}
	}
}

// assertDeviationKeysStillDiffer fails on a recorded deviation that closed.
func assertDeviationKeysStillDiffer(t *testing.T, diffs map[string]int) {
	t.Helper()

	for _, key := range waveDeviationKeys {
		if _, ok := diffs[key]; !ok {
			t.Fatalf("the recorded deviation %q now compares equal: the tape stepped a PM_QUIT hero", key)
		}
	}
}

// deviationOwnerOf names the bean a still-differing key belongs to, or "" when the
// key is one this wave (or an earlier one) owns and must have closed.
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
	default:
		return ""
	}
}

// hasKeyPrefix reports whether key starts with prefix.
func hasKeyPrefix(key, prefix string) bool {
	return len(key) >= len(prefix) && key[:len(prefix)] == prefix
}

// replayTheTape boots the session from the reference save, wires the destination
// machine, and runs the committed tape through it.
func replayTheTape(t *testing.T) tapeRun {
	t.Helper()

	return replayTheTapeWired(t, tapeWiringUpstream)
}

// replayTheTapeWired is the same replay over a lane wired as wiring says. The
// goal7 oracle's mutation probe is its only other caller: it replays with the
// per-kill re-anchor left out, so a byte comparison that still reports Same is not
// reading the run's draws at all.
func replayTheTapeWired(t *testing.T, wiring tapeLaneWiring) tapeRun {
	t.Helper()

	return replayTheTapeFrom(t, referenceSource(t), wiring)
}

// replayTheTapeFrom is the same replay booted from a SPECIFIC save: the reference
// save for the tape pin and the oracle's determinism half, the PRE-demo boot save
// for the live-boot oracle (timedemo_test.cpp:86's gbLoadGame boot).
func replayTheTapeFrom(t *testing.T, source gamesave.Source, wiring tapeLaneWiring) tapeRun {
	t.Helper()

	src := newTapeLaneFrom(t, source, wiring)

	replay := game.NewDemoReplay(src.kernel).
		WithHydrate(tapeHydrate{}).
		WithPerTickVerbs(src.lane.perTickVerbs).
		WithClickRouter(src.lane.clickRouter())

	hash, err := replay.ReplayUpstream(bytes.NewReader(readTapeFixture(t)))
	if err != nil {
		t.Fatalf("ReplayUpstream: %v", err)
	}

	return tapeRun{lane: src.lane, kernel: src.kernel, stats: replay.Stats(), hash: hash}
}

// newTapeLaneFrom builds the session over a SPECIFIC source save: the reference
// save for the tape pin, the PRE-demo boot save for the live-boot oracle
// (timedemo_test.cpp:86 boots the game from that save, gbLoadGame = true).
func newTapeLaneFrom(t *testing.T, source gamesave.Source, wiring tapeLaneWiring) tapeSession {
	t.Helper()

	loaded, ok := source.Loaded()
	if !ok {
		t.Fatal("the production import could not decode the boot save")
	}

	state := world.NewState()
	floor := items.NewRegistry(state)
	registry, streams := tapeRegistry(t, state, floor, loaded.Hero, wiring)
	state.SetMonsterView(registry)

	k := tapeKernel(state, registry, streams)
	gamemonsters.RegisterPlacement(k, registry, gamemonsters.StreamPlacement)

	visions := light.NewVisionList()
	lights := light.NewLightList()

	lane := &tapeLane{
		state: state, registry: registry, floor: floor, hero: loaded.Hero,
		view:    &session.Session{State: state, Monsters: registry, Floor: floor, Hero: loaded.Hero},
		visions: visions, lights: lights, kernel: k,
		probe: cursor.NewStateProbe(state, registry),
	}

	lane.view.Vision = vision.NewSessionVision(visions)

	// The hero's destination machine: the click verbs that arm a walk, an attack
	// or a pickup, and the per-tick pass that executes them at the action frame.
	lane.player = player.New(state, loaded.Hero, player.Options{
		Anims:      warriorAnimSource{class: int(loaded.Hero.Class)},
		Targets:    tapeTargets{registry: registry},
		Blow:       tapeBlow(registry, loaded.Hero),
		Pickup:     tapePickup{floor: floor, state: state},
		MoveVision: func(tile world.Tile) { vision.ChangeXY(visions, tile) },
	})

	if !lane.player.SetPlrAnims() {
		t.Fatal("SetPlrAnims refused the committed class row")
	}

	player.RegisterClicks(k, lane.player)
	player.RegisterPlayers(k, lane.player)
	session.RegisterHydrate(k, lane.view, fixedSpanSource{loaded: loaded})
	vision.Register(k, state, visions, lights)

	return tapeSession{lane: lane, kernel: k}
}

// killReseed is the registry's Reseed verb for this wiring. NOTE: the nil variant
// hands the registry nothing, and the registry's own nil-guard
// (game/monsters/death.go:60-64) then leaves the stream where it stands.
func (w tapeLaneWiring) killReseed(loot *diabloitems.Session) func(stream string, seed uint32) {
	if w == tapeWiringNoKillReseed {
		return nil
	}

	return loot.Reseed
}

// tapeRegistry builds the committed monster types over the session grid: the
// reference tape's own content (the monstdat table and the drop corpus).
func tapeRegistry(
	t *testing.T, state *world.State, floor *items.Registry, hero *entities.Player, wiring tapeLaneWiring,
) (*gamemonsters.Registry, *kernel.Streams) {
	t.Helper()

	streams := kernel.NewStreams(tapePinKernelSeed,
		gamemonsters.StreamCombat, gamemonsters.StreamPlacement, items.StreamLoot)

	loot := diabloitems.NewSession(diabloitems.SessionConfig{
		Floor: floor, Streams: streams, Corpus: loadParityCorpus(t),
		// The reference tape is shareware (gbIsSpawn, timedemo_test.cpp:66).
		Env:   diabloitems.DropEnv{Spawn: true},
		Level: func() int { return referenceDungeonLevel },
		Hero:  itemgen.HeroStats{MaxManaBase: hero.MaxManaBase, MaxHPBase: hero.MaxHPBase},
	})

	registry := gamemonsters.NewRegistry(loadParityTypes(t), state, dmonsters.Options(dmonsters.AttackConfig{
		BaseMeleeToHit: warriorBaseMeleeToHit,
		Reseed:         wiring.killReseed(loot),
		Loot:           loot.Loot,
	}))

	return registry, streams
}

// tapeKernel builds the session gate over the state with every rule the tape's
// clicks are judged by (ADR-018 law 6).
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

// MonsterAt reports the monster's future tile and whether it still has life.
func (t tapeTargets) MonsterAt(id int) (tile world.Tile, alive, ok bool) {
	monster, known := t.registry.At(id)
	if !known {
		return world.Tile{}, false, false
	}

	return world.Tile{X: monster.Position.Future.X, Y: monster.Position.Future.Y}, t.registry.Alive(id), true
}

// ItemTile reports where the floor item lies: the dItem cell holds index+1.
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

// Take removes the floor item and reports whether it left the floor.
func (p tapePickup) Take(index int) bool { return p.floor.Delete(index) }

// AnimRow implements player.AnimSource.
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

// perTickVerbs parks the tick's verbs before the pass: the hero's destination
// pass, the monsters' AI pass and the reveal pass, in the order GameLogic runs
// them (diablo.cpp:1528-1545).
func (l *tapeLane) perTickVerbs(tick uint32) {
	l.kernel.Submit(kernel.Command{Tick: tick, Kind: kernel.KindProcessPlayers})
	l.kernel.Submit(kernel.Command{Tick: tick, Kind: kernel.KindProcessMonsters})
	l.kernel.Submit(kernel.Command{Tick: tick, Kind: kernel.KindProcessVision})
}

// clickRouter wires the tape's recorded presses onto the hero's destinations: the
// recorded pointer pixel is mapped through the engine's own tile seam
// (game.ScreenToTile, cursor.cpp:902-931) over the ENGINE's logical surface,
// then the production probe selects the monster the diamond-snapped tile holds,
// and the bridge's own verb row (LeftMouseCmd) names the command. So the tape and
// the window cannot disagree about what a click means.
//
// Recorded deviation (home: the presenter slice): the press is counted from the
// hero's TILE, not from the mid-step pixel. Upstream slides the pointer by
// CalcTileOffset and by the walking displacement before the count
// (AlterMousePositionViaPlayer, cursor.cpp:699-723); this seam carries neither
// (game.ScreenToTile's own deviation note), so a press landing mid-step resolves
// up to one tile away from the pixel the player saw. Nothing else is dropped: the
// camera DOES follow the walk, because screenToTile resolves every press against
// state.Hero() — the word FixPlayerLocation writes at each step's end
// (player.cpp:2558-2563) — and the live replay's hero walks its 337 steps.
func (l *tapeLane) clickRouter() *game.ClickRouter {
	return game.NewClickRouter(l.state, nil).WithResolver(
		func(x, y uint16) game.CursorState {
			resolved := cursor.Select(l.probe, l.screenToTile(x, y))

			return game.CursorState{Tile: resolved.Tile, Monster: resolved.Monster, Held: resolved.Held}
		},
		func(state game.CursorState) (kernel.Command, bool) {
			return inputbridge.MousePathCommandForCursor(
				state, controls.MousePathTarget{X: state.Tile.X, Y: state.Tile.Y})
		},
	)
}

// screenToTile maps one recorded pointer pixel onto the dungeon tile under it: the
// SAME seam the production lane resolves its presses through (game.ScreenToTile —
// the engine's ConvertToTileGrid + diamond snap over a hero-centred view), reused
// rather than restated, so the two lanes cannot drift (review F3).
func (l *tapeLane) screenToTile(x, y uint16) world.Tile {
	return game.ScreenToTile(l.state.Hero(), x, y)
}

// tapeBlow binds the action frame's hit to the content's damage formula
// (HitMonster, the damage half of DoAttack, player.cpp:820-824).
func tapeBlow(
	registry *gamemonsters.Registry, hero *entities.Player,
) func(*kernel.Streams, int) []kernel.Event {
	return func(streams *kernel.Streams, id int) []kernel.Event {
		return gamemonsters.HitMonster(registry, hero, gamemonsters.AttackConfig{
			Stream: gamemonsters.StreamCombat,
		}, id, streams)
	}
}

// exportTapeSession exports the replayed session as the archive's game entry.
func exportTapeSession(t *testing.T, run tapeRun) []byte {
	t.Helper()

	return writeAndReadTapeArchive(t, tapeSaveRequest(t, run))
}

// exportTapeArchive writes the replayed session's archive and returns its PATH:
// the goal7 oracle compares two whole archives (pfile.cpp:476-524), so it needs
// the file the writer produced, not just the entry decoded back out of it.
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

// tapeSaveRequest builds the composer's input from a replayed session: the
// session's own state, its registry and its floor, with the reference census's
// store counters (the lane has no live stock yet: home, the stores feature).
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
			// The block's derived words are the SAVE's (DecodePlayerBlock read
			// them off the image); a re-composition that re-derived them would
			// write words the save never held.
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
		// The stream's last two words (loadsave.cpp:2925-2926), which a save
		// carries verbatim.
		AutomapActive: true,
		AutoMapScaleX: referenceAutoMapScale,
		// The smith's stock counters are the reference census's measured values:
		// the lane has no live stock yet (home: the stores feature).
		PremiumCount: referencePremiumCount,
		PremiumLevel: referencePremiumLevel,
	})
	if err != nil {
		t.Fatalf("SaveRequestFromSession: %v", err)
	}

	return request
}

// writeAndReadTapeArchive writes the request and reads its game entry back.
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

// tapeDroppedItems projects the live floor onto the save's dropped-item block.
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

// readTapeFixture reads and decodes the committed tape dump (xxd, comments
// allowed — the collection's own fixture form).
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
// save through the production import (_pAFNum, _pSFNum, the animation widths and
// the level ladder's next-experience word).
func referenceBlockWords(t *testing.T) persist.PlayerBlockWords {
	t.Helper()

	words := referenceSource(t).Span().Words

	if words.AFNum == 0 {
		t.Fatal("the reference block carries no _pAFNum: the import decoded nothing")
	}

	return words
}
