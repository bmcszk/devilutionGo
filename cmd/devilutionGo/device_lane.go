package main

import (
	"errors"

	"github.com/bmcszk/devilutionGo/internal/diablo/controls"
	"github.com/bmcszk/devilutionGo/internal/diablo/inputbridge"
	"github.com/bmcszk/devilutionGo/internal/diablo/monsters"
	monsterai "github.com/bmcszk/devilutionGo/internal/diablo/monsters/ai"
	"github.com/bmcszk/devilutionGo/internal/engine"
	"github.com/bmcszk/devilutionGo/internal/game"
	"github.com/bmcszk/devilutionGo/internal/game/cursor"
	"github.com/bmcszk/devilutionGo/internal/game/entities"
	gameitems "github.com/bmcszk/devilutionGo/internal/game/items"
	"github.com/bmcszk/devilutionGo/internal/game/kernel"
	gamemonsters "github.com/bmcszk/devilutionGo/internal/game/monsters"
	coreai "github.com/bmcszk/devilutionGo/internal/game/monsters/ai"
	"github.com/bmcszk/devilutionGo/internal/game/player"
	"github.com/bmcszk/devilutionGo/internal/game/session"
	"github.com/bmcszk/devilutionGo/internal/game/vision"
	"github.com/bmcszk/devilutionGo/internal/game/world"
	"github.com/bmcszk/devilutionGo/internal/light"
)

// Device lane boot constants: the kernel seed and stream name are fixed so two
// boots draw the same walk, and the spawn tile is the bootstrap shortcut's
// fixed raise (see bootDeviceLane).
const (
	kernelSeed     uint32 = 0xdeadbeef
	movementStream        = "movement"
	// heroSpawnX/heroSpawnY raise the boot hero on the first-scene hero tile
	// (75,68 — ViewPosition of ENTRY_MAIN, town.cpp:363-365): the live view
	// composes at the state's hero tile (devilGo-njzu), so the spawn IS the
	// baseline tile and the validated first frame stays byte-identical.
	heroSpawnX = 75
	heroSpawnY = 68
)

// laneTargets is the monster surface the destination machine reads: where a
// monster's FUTURE tile is (the path target) and whether it still has life.
type laneTargets struct{ registry *gamemonsters.Registry }

// lanePickup is the floor half of ACTION_PICKUPAITEM: InvGetItem's placeItem
// half (inv.cpp:1685-1700) as far as the lane carries it — the item leaves the
// floor and the inventory add is the inventory machine's, which the goal6 wave
// landed in internal/diablo/inventory and the lane does not own (recorded
// deviation, home: the inventory bean).
type lanePickup struct {
	floor *gameitems.Registry
	state *world.State
}

// hydrateCommandSource is the HydrateSource the lane's demo replay boots from.
type hydrateCommandSource struct{}

// deviceLane is the device lane's boot: the kernel-wired game, the world slice
// its movement verbs write, the one bridge session the window layer submits
// through, and the frame clock that drives the game's settled ticks.
//
// It lives in the untagged build on purpose: the device-lane test drives this
// exact wiring (device_lane_test.go), which it cannot do through the ebiten
// window type. The kernel wiring itself is ebiten-free — v9xy's dep-graph guard
// pins that this package still links no display stack.
//
// The lane never passes the kernel. The Game is the single pass driver
// (game.Game.runKernelPass, internal/game/game.go:217-223): a frame queues its
// decisions and then runs the settled ticks, whose pass drains the queue. That
// is ADR-018 laws 1 and 3, and it is the fix for review s6e F2.
//
// lanePackSource (boot_pack.go) is the PackSource the create verb serves: the
// untagged default is the warrior-only boot source; the windowed boot installs the
// data-built classdat source (classdat_pack_source.go, review R1 F9).
type deviceLane struct {
	game  *game.Game
	state *world.State
	// monsters is the lane's live monster registry: the placement verb fills it
	// and the attack/experience handlers resolve ids through it.
	monsters *gamemonsters.Registry
	// content is the committed monster/item corpus the boot loaded: the types
	// the placement verb serves and the loot session a kill drives.
	content laneContent
	// contentErr is the corpus read failure the boot tolerated: with it set the
	// lane serves no monster type and rolls no drop (the recorded deviation).
	contentErr error
	// hero is the hero entity the attack formula reads, raised from the pack.
	hero *entities.Player
	// session is the hydrate verb's session: the world state, the two registries
	// and the hero entity, as the save restore writes them.
	session *session.Session
	// floor is the session's floor-item set: the death flow writes it (a kill's
	// drop) and the export reads it.
	floor *gameitems.Registry
	// streams is the kernel's RNG bookkeeping, kept so a caller can re-anchor a
	// stream (the loot stream is re-anchored by every kill).
	streams *kernel.Streams
	input   *inputbridge.Session
	clock   *frameClock

	// heroPlayer is the hero's destination machine: the click verbs that arm a
	// walk, an attack or a pickup, and the per-tick pass that executes them at
	// the action frame (player.cpp:1070-1300, :2973-3061).
	heroPlayer *player.Session
	// attackConfig is the blow's content half: the action frame's hit rolls on
	// the vanilla stream through the same formula the click handler used to run
	// inline.
	attackConfig gamemonsters.AttackConfig
	// router is the tape-true click resolution: the production cursor probe over
	// the session's own grid and monster registry, turned into the bridge's verb
	// row by the caller that has one.
	router *game.ClickRouter

	// visions is the session's vision list: the hero's slot, activated at hydrate
	// or at a level load (player.cpp:2510). lights is the runtime light pool the
	// session's torch and the monsters' lights are drawn from
	// (lighting.cpp:254-430).
	visions *light.VisionList
	lights  *light.LightList

	// outcomes are the decision-outcome flows the screens arm: create
	// (KindCreatePack -> KindCreatedPack), load (KindLoadSlot ->
	// KindLoadedSlot) and save (KindSaveSlot -> KindSavedSlot, the game-menu
	// row). The delivery mechanics are generic (game.Outcomes); the flows are
	// the screens'.
	outcomes game.Outcomes
}

// bootDeviceLane wires the kernel exactly as the windowed run boots it: a world
// slice, the session gate over it, a seeded kernel, the movement verbs, and the
// bridge session the window submits through.
//
// Disclosures (review s6e F3/F4/F5 — recorded here, updated devilGo-5fr4;
// rewritten at the S8 load slice):
//   - The hero raise was DIRECT state mutation; the selhero slice registers the
//     event-sourced CreatePack verb (world.RegisterCreatePack over
//     bootPackSource) and the selhero screen submits KindCreatePack. The boot
//     itself keeps the bootstrap raise so the live-view baseline tile stays
//     byte-identical before the front flow ever reaches selhero.
//   - The mouse lane IS wired: windowMovement (window_scene.go) reads the
//     arrows into PushStick, so a stick step walks. The mouse click-to-walk
//     path (inputbridge.Session.MouseDecision) has no window caller yet.
//   - The SaveLoad verbs register through lane.attachSaveLoad, called after
//     the boot opens the store (buildWindowGame): the archive is the per-hero
//     store, the LevelSource is town-only — a record saved inside a dungeon
//     restores nothing (the handler stays silent, ADR-018 law 2) until a
//     production dungeon corpus loader exists.
//   - The front flow owns the screen; FrontGame is entered only from the
//     LoadedSlot/CreatedPack outcome, never from a key.
//   - The sim walks the bare empty grid world.NewState builds while the presenter
//     shows the static retail-town scene: sim and picture are unrelated until the
//     town-consumption slice feeds one from the other (pre-existing).
//   - One settled tick per frame: the clock steps a fixed 50ms per frame
//     (frameDuration, window_shared.go) and the game settles one tick per 50ms,
//     so walking runs at frame rate rather than at a 20 TPS budget (cadence
//     record).
//

// bootDeviceLane is the lane's ASSEMBLY: the world slice, the monster registry the
// placement verb fills, the kernel over the session gate, and the verbs. Every
// content decision it used to make is now one call into the pack that owns it.
//
// It raises a FRESH hero on the bootstrap tile — the from-scratch boot. The save
// boot is bootDeviceLaneFromSave, and the two are exclusive by design (the
// hydrate verb's gate rule, ADR-018 law 6).
func bootDeviceLane(src *engine.MockTickSource, g *game.Game) *deviceLane {
	lane := assembleDeviceLane(src, g)
	lane.state.CreateFromPack(world.StartingPack{Class: bootClass}, world.Tile{X: heroSpawnX, Y: heroSpawnY})

	return lane
}

// assembleDeviceLane is the shared wiring both boots use: the world slice, the
// registries, the kernel over the session gate and every verb, with NO hero
// raised. Each caller raises (or hydrates) its own.
func assembleDeviceLane(src *engine.MockTickSource, g *game.Game) *deviceLane {
	state := world.NewState()

	// The kernel's streams exist before the monster layer because a kill's re-anchor
	// (kernel.Streams.Reseed) and the drop's draws both come from them. Every vanilla
	// consumer draws from the ONE vanilla LCG the book always serves; "movement" is
	// the surface's own walk aid and rolls nothing upstream ticks a generator for.
	streams := kernel.NewStreams(kernelSeed, movementStream)

	// The floor-item registry over the session grid: the death flow writes it and
	// the exporter reads it (items.cpp's ActiveItems/dItem, saves' dropped-items
	// block).
	floor := gameitems.NewRegistry(state)

	content, contentErr := bootLaneContent(floor, streams, world.StartingPack{Class: bootClass}, stateLevel(state))

	// The monster layer over the committed monstdat types, with the kill path's
	// content half wired: the stream re-anchor and the drop decision.
	registry := bootMonsterRegistry(state, content)
	state.SetMonsterView(registry)

	gate := world.NewSessionGate(state, state, 0)
	gate.SetPlacementView(registry)
	// The hydrate verb's exclusivity rule: a session that raised a hero from a
	// class pack cannot then be replaced by a save (ADR-018 law 6).
	gate.SetHydrateView(state)
	// The walk click's own reach: a click is a DESTINATION and the gate drops one
	// no path reaches (RuleNoPath, ADR-018 law 6). Without this view the gate
	// judges no click and dispatches it into a handler that emits nothing.
	gate.SetPathView(state)

	k := kernel.New(gate, streams)
	// The stick push is the window's walk verb (the arrow keys); the walk CLICK
	// kinds belong to the hero's destination machine registered below, so one
	// click arms a path instead of teleporting (review F1).
	world.RegisterStickMovement(k, state)
	world.RegisterCreatePack(k, state, lanePackSource)
	monsters.RegisterPlacement(k, registry)
	// The hero's blow's content half: Diablo's damage formula over the hero
	// entity the pack raised. It is deliberately NOT registered on the click kind
	// — a click arms ACTION_ATTACKMON and this runs on the action frame
	// (player.cpp:779-857), which is what makes the attack non-instant.
	attackConfig := gamemonsters.AttackConfig{Stream: gamemonsters.StreamCombat}
	// The monster AI's per-tick driver, with Diablo's four L1 strategies. The boot's
	// type table is empty until the level-generation wiring lands, so no monster is
	// placed yet and the step is a no-op on the trace; it is registered so a placed
	// monster acts from the tick it exists. Its vision query is the SESSION GRID's
	// own flags (coreai.NewSight): a monster the reveal did not reach runs no enemy
	// search (monster.cpp:4288-4303).
	monsterai.Register(k, coreai.StateWorld{State: state, Sight: coreai.NewSight(state)}, registry)

	g.Kernel = k

	lane := &deviceLane{
		game: g, state: state, monsters: registry,
		content: content, contentErr: contentErr, hero: content.hero, streams: streams,
		floor: floor, input: inputbridge.NewSession(k), clock: newFrameClock(src, g),
		session: &session.Session{State: state, Monsters: registry, Floor: floor, Hero: content.hero},
		visions: light.NewVisionList(), lights: light.NewLightList(), attackConfig: attackConfig,
	}

	// The hydrate verb's vision half: a loaded save starts the hero's reveal slot
	// on the tile it puts the hero on (ActivateVision, player.cpp:2510).
	lane.session.Vision = vision.NewSessionVision(lane.visions)

	// The lighting subsystem's per-tick pass: ProcessLightList then
	// ProcessVisionList in ONE command (diablo.cpp:1544-1545). Registering it is
	// what makes runGameTick's phase write the grid's Lit/Visible flags every
	// tick; a kernel that builds its handlers by hand does not register it and
	// dispatches nothing, so those oracles' traces stay what they were.
	vision.Register(k, state, lane.visions, lane.lights)

	// The hero's destination machine: the click verbs that ARM a walk, an attack
	// or a pickup, and the per-tick pass that executes them at the action frame.
	// Blow is the frame's hit, MoveVision is ChangeVisionXY on every completed
	// walk step (player.cpp:427-428) and Pickup is the floor half of
	// ACTION_PICKUPAITEM.
	lane.heroPlayer = player.New(state, content.hero, player.Options{
		Town:       false,
		Anims:      laneAnimSource,
		Targets:    laneTargets{registry: registry},
		Blow:       laneBlow(registry, content.hero, attackConfig),
		Pickup:     lanePickup{floor: floor, state: state},
		MoveVision: func(tile world.Tile) { vision.ChangeXY(lane.visions, tile) },
	})

	if !lane.heroPlayer.SetPlrAnims() {
		// A lane whose class row is missing cannot compute one action frame, so
		// no attack would ever land. The boot keeps the hero standing instead of
		// failing the frame loop, and every action_frame literal is absent.
		lane.contentErr = errors.New("device lane: the class row names no animation row")
	}

	player.RegisterClicks(k, lane.heroPlayer)
	player.RegisterPlayers(k, lane.heroPlayer)

	// The click path's resolution: the production cursor probe over the session's
	// own grid and monster registry, so a recorded press selects the monster
	// upstream's seven-offset probe selects and the tile under the diamond snap.
	lane.router = game.NewClickRouter(state, lane.tileAt)

	return lane
}

// laneBlow binds the action frame's hit to the content's damage formula
// (HitMonster, the damage half of DoAttack, player.cpp:820-824).
func laneBlow(
	registry *gamemonsters.Registry, hero *entities.Player, cfg gamemonsters.AttackConfig,
) func(*kernel.Streams, int) []kernel.Event {
	return func(streams *kernel.Streams, id int) []kernel.Event {
		return gamemonsters.HitMonster(registry, hero, cfg, id, streams)
	}
}

// PushStick hands one classified left-stick decision to the submit site and
// reports whether the gate accepted it. The command carries the tick the next
// settled pass will run — the game advances TickCount in that same pass — so the
// window layer never invents a tick number of its own (ADR-018 law 1; the review
// s6e F2 stamping defect).
//
// inputbridge.Session.Tick is deliberately not used here: it also runs a kernel
// pass (internal/diablo/inputbridge/session.go:65-73), which would make the
// window layer a second pass driver. The decision goes through the bridge's own
// adapter and the session's submit contract instead.
func (l *deviceLane) PushStick(push controls.StickPush, dir controls.AxisDirection) bool {
	cmd, ok := inputbridge.StickCommand(push, dir)
	if !ok {
		return false
	}

	cmd.Tick = l.game.TickCount

	return l.input.SubmitDecision(cmd)
}

// perTickVerbs is the demo replay's per-tick phase hook: it submits the tick's
// gameplay commands — the hero's destination pass and the monsters' AI pass —
// which is the ProcessInput -> ProcessPlayers order a real GameLogic runs
// (diablo.cpp:1526-1531). The replay calls it AFTER buffering the tick's recorded
// inputs, so a click is dispatched before the pass that reads the destination it
// armed.
func (l *deviceLane) perTickVerbs(tick uint32) {
	l.game.Kernel.Submit(kernel.Command{Tick: tick, Kind: kernel.KindProcessPlayers})
	l.game.Kernel.Submit(kernel.Command{Tick: tick, Kind: kernel.KindProcessMonsters})
	l.game.Kernel.Submit(kernel.Command{Tick: tick, Kind: kernel.KindProcessVision})
}

// clickRouter is the tape's click resolution: the recorded pointer positions
// resolve through the production cursor probe over the lane's own grid and
// monster registry, and the bridge's own verb row (MousePathCommandForCursor)
// turns the resolved cursor into the command the click means. So a replayed tape
// drives the same destination machine the window's clicks do.
func (l *deviceLane) clickRouter() *game.ClickRouter {
	if l.router == nil {
		return nil
	}

	probe := l.cursorProbe()

	return l.router.WithResolver(
		func(x, y uint16) game.CursorState {
			resolved := cursor.Select(probe, l.tileAt(x, y))

			return game.CursorState{Tile: resolved.Tile, Monster: resolved.Monster, Held: resolved.Held}
		},
		func(state game.CursorState) (kernel.Command, bool) {
			return inputbridge.MousePathCommandForCursor(state, controls.MousePathTarget{X: state.Tile.X, Y: state.Tile.Y})
		},
	)
}

// tileAt resolves a recorded pointer to the tile under it through the engine's
// own screen-to-tile seam (game.ScreenToTile: ConvertToTileGrid + the diamond
// snap, cursor.cpp:902-931) over a view centred on the hero. It is the SAME
// seam the parity replay resolves its presses through, so the headless tape and
// the integration pin cannot disagree about what a recorded press means.
//
// Recorded deviation (home: the presenter slice): the scrolling camera is
// presentation state the session does not carry, so the view is centred on the
// hero's tile and does not follow the walk mid-replay.
func (l *deviceLane) tileAt(x, y uint16) world.Tile {
	return game.ScreenToTile(l.state.Hero(), x, y)
}

// cursorProbe is the production probe the click path resolves through
// (cursor.cpp:70-105): the session grid's own light gate and the registry's
// selection regions.
func (l *deviceLane) cursorProbe() *cursor.StateProbe {
	return cursor.NewStateProbe(l.state, l.monsters)
}

// armOutcome arms or replaces the outcome flow for kind: the screen sets the hook
// that fires on the settled pass's event (game.Outcomes.Arm).
func (l *deviceLane) armOutcome(kind, eventKind kernel.Kind, hook func(kernel.Event)) {
	l.outcomes.Arm(kind, eventKind, hook)
}

// attachSaveLoad registers the session's save and load verbs on the lane's
// kernel: the archive the boot opens (the production persist.SessionArchive)
// and the level source the restore asks for. Kernel.Register is a map write,
// legal any time before the first frame's pass, so the windowed boot calls
// this after the store opens without reordering bootDeviceLane.
func (l *deviceLane) attachSaveLoad(archive world.SessionArchive, levels world.LevelSource) {
	world.RegisterSaveLoad(l.game.Kernel, l.state, archive, levels)
}

// demoHydrate is the demo replay's hydrate source: the command that boots the
// session from the save the tape starts from — upstream's gbLoadGame = true path
// (timedemo_test.cpp:69-76).
//
// The from-scratch lane raises a hero from a pack, so the gate refuses this
// hydrate there: a lane that means to replay from a save must be built WITHOUT
// the pack raise (bootDeviceLaneFromSave), and the save boot must ALSO register
// the handler and the load source (registerHydrateFromReference) — a bare command
// into an empty handler chain is an empty session with a plausible-looking log.
func (*deviceLane) demoHydrate() game.HydrateSource {
	return hydrateCommandSource{}
}

// HydrateCommand implements game.HydrateSource: the bare command, no payload —
// the session's registered handler reads the save through its own source.
func (hydrateCommandSource) HydrateCommand() (kernel.Command, bool) {
	return kernel.Command{Kind: kernel.KindHydrateSession}, true
}

// registerHydrateFromReference wires the save boot the tape needs: the hydrate
// verb over the lane's own session, with a LoadSource that decodes the committed
// reference save. It returns the error the boot must fail on — a lane that cannot
// load its save cannot play the tape.
func (l *deviceLane) registerHydrateFromReference() error {
	source, err := loadReferenceSource()
	if err != nil {
		return err
	}

	session.RegisterHydrate(l.game.Kernel, l.session, laneSource{inner: source, hero: l.hero})

	return nil
}

// bootDeviceLaneFromSave is the lane's SAVE boot: the same wiring as
// bootDeviceLane with one difference, and it is the point of the function — the
// hero is NOT raised from a class pack, so the hydrate verb's exclusivity rule
// leaves the save room to boot (world.RuleAlreadyLoaded, ADR-018 law 6). This is
// the entry a tape replay from the committed reference uses (gbLoadGame,
// timedemo_test.cpp:69-76).
func bootDeviceLaneFromSave(src *engine.MockTickSource, g *game.Game) *deviceLane {
	return assembleDeviceLane(src, g)
}

// frame runs one window frame in the order the single pass driver requires:
// readInput queues the frame's decisions first (StickDecision buffers, nothing
// dispatches), then the clock steps and the game's settled ticks — and only their
// passes — drain the queue, and the outcome flows read the ticks they settled.
//
// The read cursor advances once, after every pending flow has iterated: a hook
// registered later never reads a stale tick's events as its own (review F5), and no
// flow consumes the others' ticks first. game.Outcomes owns that cursor.
//
// The fixed 50ms step (frameDuration, window_shared.go) is why one settled tick
// per frame is the norm — the cadence the town slice will change.
func (l *deviceLane) frame(readInput func()) {
	readInput()
	l.clock.step(frameDuration)
	l.outcomes.Deliver(l.game.Kernel, l.game.TickCount)
}

// framePaused is the Esc-menu frame: the world tick is paused (GameLogic's
// ProcessInput gate returns before any phase), but the KERNEL PASS runs —
// review F1 fix shape (b1): RunKernelPassWhilePaused drains the command
// queue on a tick that is allowed to run, so a menu decision (SetTickRate)
// dispatches and its outcome delivers while the player watches the menu.
func (l *deviceLane) framePaused(readInput func()) {
	readInput()
	l.clock.stepWhilePaused(frameDuration)
	l.outcomes.Deliver(l.game.Kernel, l.game.TickCount)
}

// bootMonsterRegistry builds the lane's registry over the session grid, with Diablo's
// content pack: the 1/64 hit-point scale, InitMonster's hit-point rule, the two AI
// hooks the pack cannot wire itself (it imports the mechanism's Type rows, not the
// other way round), and the kill path's content half — the loot stream's re-anchor
// (monster.cpp:4013) plus the drop decision (SpawnLoot, :911-944).
func bootMonsterRegistry(state *world.State, content laneContent) *gamemonsters.Registry {
	aiWorld := coreai.StateWorld{State: state}

	cfg := monsters.AttackConfig{
		BaseMeleeToHit: content.baseToHit,
		OnHit:          monsterai.HitHook(aiWorld),
		OnDeathArea:    monsterai.DeathHook(aiWorld),
	}

	if content.loot != nil {
		cfg.Reseed = content.loot.Reseed
		cfg.Loot = content.loot.Loot
	}

	return gamemonsters.NewRegistry(content.types, state, monsters.Options(cfg))
}

// stateLevel is ItemsGetCurrlevel() for the live lane: the level the session is
// on, and zero in town or before a descend (the drop's gold roll and staff walk
// read it, items.cpp:2371-2387).
func stateLevel(state *world.State) func() int {
	return func() int {
		level, _, ok := state.Level()
		if !ok {
			return 0
		}

		return level
	}
}

// MonsterAt reports the monster's future tile and whether it still has life.
func (t laneTargets) MonsterAt(id int) (tile world.Tile, alive, ok bool) {
	monster, known := t.registry.At(id)
	if !known {
		return world.Tile{}, false, false
	}

	return world.Tile{X: monster.Position.Future.X, Y: monster.Position.Future.Y}, t.registry.Alive(id), true
}

// ItemTile reports where the floor item lies: the dItem cell holds index+1
// (items.cpp:100), so the grid is the tile's own record.
func (p lanePickup) ItemTile(index int) (world.Tile, bool) {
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
func (p lanePickup) Take(index int) bool { return p.floor.Delete(index) }
