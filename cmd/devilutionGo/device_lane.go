package main

import (
	"github.com/bmcszk/devilutionGo/internal/diablo/controls"
	"github.com/bmcszk/devilutionGo/internal/diablo/inputbridge"
	"github.com/bmcszk/devilutionGo/internal/diablo/monsters"
	monsterai "github.com/bmcszk/devilutionGo/internal/diablo/monsters/ai"
	"github.com/bmcszk/devilutionGo/internal/engine"
	"github.com/bmcszk/devilutionGo/internal/game"
	"github.com/bmcszk/devilutionGo/internal/game/entities"
	gameitems "github.com/bmcszk/devilutionGo/internal/game/items"
	"github.com/bmcszk/devilutionGo/internal/game/kernel"
	gamemonsters "github.com/bmcszk/devilutionGo/internal/game/monsters"
	coreai "github.com/bmcszk/devilutionGo/internal/game/monsters/ai"
	"github.com/bmcszk/devilutionGo/internal/game/world"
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
	// floor is the session's floor-item set: the death flow writes it (a kill's
	// drop) and the export reads it.
	floor *gameitems.Registry
	// streams is the kernel's RNG bookkeeping, kept so a caller can re-anchor a
	// stream (the loot stream is re-anchored by every kill).
	streams *kernel.Streams
	input   *inputbridge.Session
	clock   *frameClock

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
func bootDeviceLane(src *engine.MockTickSource, g *game.Game) *deviceLane {
	state := world.NewState()
	state.CreateFromPack(world.StartingPack{Class: bootClass}, world.Tile{X: heroSpawnX, Y: heroSpawnY})

	// The kernel's streams exist before the monster layer because a kill's re-anchor
	// (kernel.Streams.Reseed) and the drop's draws both come from them. Every vanilla
	// consumer draws from the ONE vanilla LCG the book always serves; "movement" is
	// the surface's own walk aid and rolls nothing upstream ticks a generator for.
	streams := kernel.NewStreams(kernelSeed, movementStream)

	// The floor-item registry over the session grid: the death flow writes it and
	// the exporter reads it (items.cpp's ActiveItems/dItem, saves' dropped-items
	// block).
	floor := gameitems.NewRegistry(state)

	pack, _, _ := state.RaisedPack()
	content, contentErr := bootLaneContent(floor, streams, pack, stateLevel(state))

	// The monster layer over the committed monstdat types, with the kill path's
	// content half wired: the stream re-anchor and the drop decision.
	registry := bootMonsterRegistry(state, content)
	state.SetMonsterView(registry)

	gate := world.NewSessionGate(state, state, 0)
	gate.SetPlacementView(registry)

	k := kernel.New(gate, streams)
	world.RegisterMovement(k, state)
	world.RegisterCreatePack(k, state, lanePackSource)
	monsters.RegisterPlacement(k, registry)
	// The hero's attack: the mouse-attack command's kill path, whose content half
	// is Diablo's damage formula over the hero entity the pack raised. Nothing
	// produces the command yet (the destination-actions slice owns the click), so
	// it is registered for the tick a producer exists.
	gamemonsters.RegisterAttack(k, registry, content.hero, gamemonsters.AttackConfig{
		Stream: gamemonsters.StreamCombat,
	})
	// The monster AI's per-tick driver, with Diablo's four L1 strategies. The boot's
	// type table is empty until the level-generation wiring lands, so no monster is
	// placed yet and the step is a no-op on the trace; it is registered so a placed
	// monster acts from the tick it exists.
	monsterai.Register(k, coreai.StateWorld{State: state}, registry)
	g.Kernel = k

	return &deviceLane{
		game: g, state: state, monsters: registry,
		content: content, contentErr: contentErr, hero: content.hero, streams: streams,
		floor: floor, input: inputbridge.NewSession(k), clock: newFrameClock(src, g),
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
