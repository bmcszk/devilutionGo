package main

import (
	"testing"
	"time"

	"github.com/bmcszk/devilutionGo/internal/diablo/controls"
	"github.com/bmcszk/devilutionGo/internal/engine"
	"github.com/bmcszk/devilutionGo/internal/engine/demo"
	"github.com/bmcszk/devilutionGo/internal/game"
	"github.com/bmcszk/devilutionGo/internal/game/kernel"
	"github.com/bmcszk/devilutionGo/internal/game/world"
)

// PlayerMoved is the event kind this lane's walk announces
// (kernel.KindPlayerMoved, the movement verb's only event).
const playerMovedKind = kernel.KindPlayerMoved

// TestDeviceLane_BootWiresKernelAndBridgeSession pins the boot wiring the
// windowed run depends on: the kernel is real (not nil), the world slice behind
// it raised a hero, and the window's submit site exists. A nil kernel here is
// exactly the s6e gap — the window would tick a bus no handler listens to.
func TestDeviceLane_BootWiresKernelAndBridgeSession(t *testing.T) {
	// given the windowed boot's wiring on a scripted frame clock
	src := &engine.MockTickSource{}
	g := game.NewGame(src)

	// when the boot wires the lane
	lane := bootDeviceLane(src, g)

	// then the kernel is wired
	if g.Kernel == nil {
		t.Fatal("boot left g.Kernel nil, want the movement verbs' kernel")
	}

	// and the bridge session exists
	if lane.input == nil {
		t.Fatal("boot left the bridge session nil, want the window's submit site")
	}

	// and a hero stands on the spawn tile
	pack, tile, ok := lane.state.RaisedPack()
	if !ok {
		t.Fatal("boot raised no hero, want the spawn raise")
	}

	if tile != (world.Tile{X: heroSpawnX, Y: heroSpawnY}) {
		t.Fatalf("hero tile = %v, want the spawn tile (%d,%d)", tile, heroSpawnX, heroSpawnY)
	}

	if pack != (world.StartingPack{Class: 0}) {
		t.Fatalf("raised pack = %+v, want the warrior pack", pack)
	}
}

// TestDeviceLane_StickPushThroughTheGamePassMovesTheHero is the lane's real
// walk: a stick push queued by the window layer lands on the kernel through the
// bridge, and the Game's own settled-tick pass dispatches it — the hero tile
// changes and PlayerMoved lands in the kernel's trace, stamped with the game's
// tick, not a frame counter.
//
//nolint:revive // the push x packet-phase matrix is the AC; splitting it would hide which cell failed
func TestDeviceLane_StickPushThroughTheGamePassMovesTheHero(t *testing.T) {
	// given the booted lane
	src := &engine.MockTickSource{}
	g := game.NewGame(src)
	lane := bootDeviceLane(src, g)
	requireKernel(t, g)
	start := lane.state.Hero()

	// when a firm east push is queued
	if !lane.PushStick(controls.PushFirm, eastPush()) {
		t.Fatal("gate refused the firm east push, want it accepted")
	}

	// then queuing dispatched nothing yet: the window layer only submits, and the
	// frame's own settled pass is the single pass driver (review s6e F2)
	if events := g.Kernel.Trace(); len(events) != 0 {
		t.Fatalf("queuing the push emitted %d events before any settled tick, want 0", len(events))
	}

	if got := lane.state.Hero(); got != start {
		t.Fatalf("hero tile = %v before the settled tick, want the untouched %v", got, start)
	}

	// when the frame settles
	lane.frame(func() {})

	// then the hero stepped one tile east
	want := world.Tile{X: start.X + 1, Y: start.Y - 1}
	if got := lane.state.Hero(); got != want {
		t.Fatalf("hero tile = %v, want %v after the east push", got, want)
	}

	// and the kernel recorded the move at the game's tick
	if got := g.TickCount; got == 0 {
		t.Fatal("TickCount = 0, want the settled pass to advance it")
	}

	tick := g.TickCount - 1
	assertPlayerMovedOnce(t, g.Kernel, tick, want)

	// and the command carried the tick its pass ran: the window layer stamps no
	// frame counter of its own (review s6e F2). The tick ALSO carries the hero's
	// per-tick verb, which the tick driver submits BEFORE the pass (the
	// ProcessInput position, diablo.cpp:1526-1531) — so the push is the FIRST
	// command and the destination machine's pass follows it.
	commands := g.Kernel.TraceCommandsAt(tick)
	if len(commands) != 2 {
		t.Fatalf("tick %d dispatched %d commands, want the queued push and the hero's per-tick verb",
			tick, len(commands))
	}

	if commands[0].Tick != tick || commands[0].Kind != kernel.KindStickPush {
		t.Fatalf("first command = %+v, want the push stamped with the pass tick %d", commands[0], tick)
	}

	if commands[1].Kind != kernel.KindProcessPlayers {
		t.Fatalf("second command kind = %q, want %q", commands[1].Kind, kernel.KindProcessPlayers)
	}
}

// TestDeviceLane_EachFrameSubmitsUnderItsOwnTick pins the single pass driver:
// two frames queue two pushes and each lands in its own settled tick. A second
// pass driver in the window layer suppresses one of them (the s6e F2 defect).
func TestDeviceLane_EachFrameSubmitsUnderItsOwnTick(t *testing.T) {
	// given the booted lane
	src := &engine.MockTickSource{}
	g := game.NewGame(src)
	lane := bootDeviceLane(src, g)
	requireKernel(t, g)
	start := lane.state.Hero()

	// when two frames each queue one firm east push
	for range 2 {
		if !lane.PushStick(controls.PushFirm, eastPush()) {
			t.Fatal("gate refused the firm east push, want it accepted")
		}

		lane.frame(func() {})
	}

	// then each settled tick dispatched its own push
	for tick := range uint32(2) {
		assertPlayerMovedOnce(t, g.Kernel, tick, world.Tile{X: start.X + int(tick) + 1, Y: start.Y - int(tick) - 1})
	}

	// and the hero walked both steps
	if got, want := lane.state.Hero(), (world.Tile{X: start.X + 2, Y: start.Y - 2}); got != want {
		t.Fatalf("hero tile = %v, want %v after two east pushes", got, want)
	}
}

// TestDeviceLane_QuietFrameMovesNobody pins the complement: a frame with no
// decision settles business as usual and walks nobody, so the lane cannot pass
// its assertion by moving unconditionally.
func TestDeviceLane_QuietFrameMovesNobody(t *testing.T) {
	// given the booted lane
	src := &engine.MockTickSource{}
	g := game.NewGame(src)
	lane := bootDeviceLane(src, g)
	requireKernel(t, g)
	start := lane.state.Hero()

	// when two frames settle with no stick input
	lane.frame(func() {})
	lane.frame(func() {})

	// then nobody moved and no PlayerMoved was announced
	if got := lane.state.Hero(); got != start {
		t.Fatalf("hero tile = %v, want the untouched %v", got, start)
	}

	for _, ev := range g.Kernel.Trace() {
		if ev.Kind == playerMovedKind {
			t.Fatalf("quiet frame announced %s at %v, want silence", ev.Kind, (world.Tile{X: int(ev.A), Y: int(ev.B)}))
		}
	}
}

// TestDeviceLane_FrameReadsInputBeforeItSettles pins the frame order: the read
// callback queues the frame's decision before the clock steps, so the decision
// rides the settled pass of that same frame. Reverse the order and the push
// lands a frame late — a visible input lag and, with the gate's cooldown armed,
// a dropped walk (review s6e F2's ordering half).
func TestDeviceLane_FrameReadsInputBeforeItSettles(t *testing.T) {
	// given the booted lane
	src := &engine.MockTickSource{}
	g := game.NewGame(src)
	lane := bootDeviceLane(src, g)
	requireKernel(t, g)
	start := lane.state.Hero()

	// when ONE frame reads a firm east push as its input
	lane.frame(func() {
		if !lane.PushStick(controls.PushFirm, eastPush()) {
			t.Fatal("gate refused the firm east push, want it accepted")
		}
	})

	// then that same frame already walked: the read preceded the settled pass
	if got, want := lane.state.Hero(), (world.Tile{X: start.X + 1, Y: start.Y - 1}); got != want {
		t.Fatalf("hero tile = %v after one frame, want %v (the read must precede the settled tick)", got, want)
	}
}

// TestDeviceLane_FramePausedRunsThePassNotTheWorld pins the Esc-menu frame
// (review hl4 F1 fix shape b1): with the world paused, the kernel pass still
// drains the command queue so a menu decision (SetTickRate) dispatches, while
// no world/sim tick runs.
func TestDeviceLane_FramePausedRunsThePassNotTheWorld(t *testing.T) {
	// given the boot lane with the tick-rate verb and a world-tick probe
	src := &engine.MockTickSource{}
	g := game.NewGame(src)
	lane := bootDeviceLane(src, g)
	game.RegisterTickRate(g.Kernel, g, nil)

	// the boot's startup burst fires OnTick; measure only the paused frame
	g.StartupBurst = false
	lane.frame(func() {})

	worldTicks := 0
	g.OnTick = func() { worldTicks++ }

	// when a rate decision rides a paused frame
	if !lane.input.SubmitDecision(kernel.Command{Kind: kernel.KindSetTickRate, A: 21}) {
		t.Fatal("gate refused SetTickRate")
	}

	lane.framePaused(func() {})

	// then the pass ran (the rate landed) and the world stayed paused
	if got := g.TickDelay(); got != time.Second/21 {
		t.Fatalf("TickDelay() = %v after a paused frame, want %v", got, time.Second/21)
	}

	if worldTicks != 0 {
		t.Fatalf("%d world ticks ran on a paused frame, want 0", worldTicks)
	}
}

// TestDeviceLane_MouseWalkArmsThePathNotATeleport pins the walk click on the
// PRODUCTION lane: a KindMouseWalk one tile east announces the PATH it armed and
// moves nobody in the click's pass, and the destination machine then walks the
// hero there on the walk animation's ninth tick. The legacy instant step handler
// must not own the walk kinds in this lane (review F1): two handlers on one kind
// would teleport an adjacent click and stamp a PlayerMoved the destination
// machine never raises.
func TestDeviceLane_MouseWalkArmsThePathNotATeleport(t *testing.T) {
	// given the booted lane, the hero standing on the spawn tile
	src := &engine.MockTickSource{}
	g := game.NewGame(src)
	lane := bootDeviceLane(src, g)
	requireKernel(t, g)
	start := lane.state.Hero()
	// one tile East is DisplacementOf::fromDirection(East) = (+1,-1)
	// (engine/displacement.hpp:247-275).
	target := world.Tile{X: start.X + 1, Y: start.Y - 1}

	// when a walk click names the neighbour tile and the frame settles
	click := kernel.Command{Kind: kernel.KindMouseWalk, A: int32(target.X), B: int32(target.Y), Tick: g.TickCount}
	if !lane.input.SubmitDecision(click) {
		t.Fatal("gate refused the adjacent walk click, want it accepted")
	}

	lane.frame(func() {})

	// then the click's pass announced the path it armed and moved nobody
	assertPathArmedNotTeleported(t, g.Kernel, lane.state.Hero(), start)

	// when the walk plays out (the step's tile moves on its ninth tick)
	for g.TickCount <= 9 {
		lane.frame(func() {})
	}

	// then the hero walked there, one step, announced by the destination machine
	assertWalkStepLands(t, g.Kernel, lane.state.Hero(), target)
}

// TestDeviceLane_ClickOffTheHeroTileArmsThePath pins the cmd lane's tile seam
// (review F3): a recorded press resolves through the engine's own
// screen-to-tile math to the tile under the pointer — NOT to the hero's own
// tile, which is the stub the wave logged as the oracle. A press the hero does
// not stand on arms the walk path it names.
func TestDeviceLane_ClickOffTheHeroTileArmsThePath(t *testing.T) {
	// given the booted lane on the bare grid
	src := &engine.MockTickSource{}
	g := game.NewGame(src)
	lane := bootDeviceLane(src, g)
	requireKernel(t, g)
	hero := lane.state.Hero()

	// when the tape's first recorded pointer position (331, 314 — the first
	// mouse motion of demo_0.dmo.hex) resolves through the lane's click router
	press := demo.MouseButtonRecord{Button: 1, X: 331, Y: 314, Down: true} // Button 1 is SDL_BUTTON_LEFT

	cmd, ok := lane.clickRouter().Command(press)
	if !ok {
		t.Fatal("the press raised no command, want the walk it names")
	}

	// then it resolved to a tile of its own, not the hero's
	target := world.Tile{X: int(cmd.A), Y: int(cmd.B)}
	if cmd.Kind != kernel.KindMouseWalk {
		t.Fatalf("the press raised %q, want the walk row %q", cmd.Kind, kernel.KindMouseWalk)
	}

	if target == hero {
		t.Fatalf("the press resolved to the hero's own tile %v: the cmd lane's tile seam is a stub", hero)
	}

	// and the walk it names arms the path
	if !lane.input.SubmitDecision(cmd) {
		t.Fatalf("gate refused the walk to %v, want it accepted", target)
	}

	lane.frame(func() {})

	if !hasEventKind(g.Kernel.TraceEventsAt(0), kernel.KindPlayerPathed) {
		t.Fatalf("the click's pass events = %v, want the path armed for %v",
			g.Kernel.TraceEventsAt(0), target)
	}
}

// TestDeviceLane_GateDropsAnUnreachableWalk pins the production gate's path view
// (review F4): a walk click NO PATH REACHES is dropped before dispatch (ADR-018
// law 6, RuleNoPath), not dispatched into a handler that silently emits nothing.
// assembleDeviceLane wires SetPathView beside the placement and hydrate views;
// without it the gate judged no click at all.
func TestDeviceLane_GateDropsAnUnreachableWalk(t *testing.T) {
	// given the booted lane with the hero walled in by a ring of solid tiles
	src := &engine.MockTickSource{}
	g := game.NewGame(src)
	lane := bootDeviceLane(src, g)
	requireKernel(t, g)
	hero := lane.state.Hero()
	wallRing(lane.state, hero)

	// when a walk click names a tile outside the ring
	outside := world.Tile{X: hero.X + 3, Y: hero.Y - 3}
	click := kernel.Command{Kind: kernel.KindMouseWalk, A: int32(outside.X), B: int32(outside.Y), Tick: g.TickCount}
	if lane.input.SubmitDecision(click) {
		t.Fatalf("gate accepted the walk to %v, want RuleNoPath to drop it", outside)
	}

	lane.frame(func() {})

	// then it never reached a handler (the trace carries no walk click)
	for _, command := range g.Kernel.TraceCommandsAt(0) {
		if command.Kind == kernel.KindMouseWalk {
			t.Fatalf("the unreachable walk was dispatched: tick 0 commands = %v", g.Kernel.TraceCommandsAt(0))
		}
	}
}

// wallRing walls a tile in: its eight neighbours become solid, so no path
// reaches anything outside the ring.
func wallRing(state *world.State, center world.Tile) {
	for deltaX := -1; deltaX <= 1; deltaX++ {
		for deltaY := -1; deltaY <= 1; deltaY++ {
			if deltaX == 0 && deltaY == 0 {
				continue
			}

			makeSolid(state, world.Tile{X: center.X + deltaX, Y: center.Y + deltaY})
		}
	}
}

// makeSolid walls one tile of the session grid: the SOL record a solid piece
// carries, so PosOkPlayer and the path search both refuse it.
func makeSolid(state *world.State, tile world.Tile) {
	const solidPiece = 1

	state.Grid().Piece[tile.Y][tile.X] = solidPiece

	if len(state.Grid().SOLData) <= solidPiece {
		state.Grid().SOLData = append(state.Grid().SOLData, world.TileSolid)
	}

	state.Grid().SOLData[solidPiece] = world.TileSolid
}

// requireKernel stops a test at a named failure when the boot left the kernel
// nil, so a wiring regression reports itself instead of panicking inside the
// kernel's accessors (review s6e F1's "assert the boot" clause).
func requireKernel(t *testing.T, g *game.Game) {
	t.Helper()

	if g.Kernel == nil {
		t.Fatal("boot left g.Kernel nil, want the movement verbs' kernel")
	}
}

// eastPush is the AxisDirection a firm east stick push carries
// (axis_direction.h:7-16 ordinals).
func eastPush() controls.AxisDirection {
	return controls.AxisDirection{X: controls.AxisXRight, Y: controls.AxisYNone}
}

// assertPlayerMovedOnce asserts tick's recorded events are exactly one
// PlayerMoved landing on want, the payload the movement verb emits
// (internal/game/world/movement.go step()).
func assertPlayerMovedOnce(t *testing.T, k *kernel.Kernel, tick uint32, want world.Tile) {
	t.Helper()

	events := k.TraceEventsAt(tick)
	if len(events) != 1 {
		t.Fatalf("tick %d recorded %d events, want exactly one %s", tick, len(events), playerMovedKind)
	}

	if got := events[0]; got.Kind != playerMovedKind || got.A != int32(want.X) || got.B != int32(want.Y) {
		t.Fatalf("tick %d event = %+v, want %s at %v", tick, got, playerMovedKind, want)
	}
}

// assertPathArmedNotTeleported asserts the click's pass armed the path and moved
// nobody: the destination machine's own events, and no instant-step PlayerMoved.
func assertPathArmedNotTeleported(t *testing.T, k *kernel.Kernel, heroAtClick, start world.Tile) {
	t.Helper()

	if heroAtClick != start {
		t.Fatalf("hero tile = %v in the click's pass, want the untouched %v (a click arms, it does not teleport)",
			heroAtClick, start)
	}

	clickEvents := k.TraceEventsAt(0)
	if !hasEventKind(clickEvents, kernel.KindPlayerPathed) {
		t.Fatalf("the click's pass events = %v, want the armed path", clickEvents)
	}

	if hasEventKind(clickEvents, playerMovedKind) {
		t.Fatalf("the click's pass announced %s: the legacy instant step still owns KindMouseWalk", playerMovedKind)
	}

	if hasEventKind(k.Trace(), playerMovedKind) {
		t.Fatalf("the lane's trace carries %s, want none: the walk kinds arm the path", playerMovedKind)
	}
}

// assertWalkStepLands asserts the destination machine's step landed the hero on
// target at the walk's ninth tick, and that it arrived there by the walked tile
// and not by an instant move.
func assertWalkStepLands(t *testing.T, k *kernel.Kernel, hero, target world.Tile) {
	t.Helper()

	if hero != target {
		t.Fatalf("hero tile = %v after the walk, want %v", hero, target)
	}

	if !hasEventKind(k.TraceEventsAt(9), kernel.KindPlayerStep) {
		t.Fatalf("tick 9 events = %v, want KindPlayerStep", k.TraceEventsAt(9))
	}
}

// hasEventKind reports whether events holds one of kind.
func hasEventKind(events []kernel.Event, kind kernel.Kind) bool {
	for _, event := range events {
		if event.Kind == kind {
			return true
		}
	}

	return false
}
