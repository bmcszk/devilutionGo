package game

import (
	"fmt"
	"io"

	"github.com/bmcszk/devilutionGo/internal/engine/demo"
	"github.com/bmcszk/devilutionGo/internal/game/kernel"
)

// HydrateSource is the decoded save a replay boots from, when one is wired. It
// lives here rather than in a session package so the demo adapter keeps its one
// dependency (the kernel) and the caller states the boot explicitly.
type HydrateSource interface {
	// HydrateCommand returns the command that boots the session from the save,
	// and ok=false when there is no save to boot from.
	HydrateCommand() (kernel.Command, bool)
}

// DemoReplay turns a recorded demo stream into kernel commands, so a .dmo file
// replays through the deterministic kernel (ADR-015 consequences). It is the
// only place demo records become commands; the input direction stays
// game -> engine/demo.
//
// Record mapping, all integer payloads per ADR-015:
//
//	MouseMotion(x, y)          -> MouseMotion  A=x, B=y
//	MouseButton(button, x, y)  -> MouseButton  A=button, B=x<<16|y, C=mod, Down
//	MouseWheel(x, y, mod)      -> MouseWheel   A=x, B=y, C=mod
//	Key(sym, mod)              -> Key          A=sym, B=mod, Down
//	Quit                       -> Quit         no payload
//	Tick(progress)             -> one ordered kernel pass for the buffered
//	                              inputs, then the tick advances
type DemoReplay struct {
	kernel  *kernel.Kernel
	pending []kernel.Command
	tick    uint32
	stats   DemoReplayStats
	// router is the tape-true click resolution: when one is wired, a recorded left
	// press ALSO submits the gameplay command the cursor probe + verb row mean, so
	// the demo path replays the original's clicks instead of only its raw buttons.
	router *ClickRouter
	// hydrate is the save the replay boots FROM, when one is wired: the upstream
	// tape's `gbLoadGame = true` path (timedemo_test.cpp:69-76 -> diablo.cpp:2712-2715),
	// where the hero at tick 0 is the reference save's and not a fresh raise.
	hydrate HydrateSource
	// booted records that the hydrate command was submitted, so a second replay on
	// the same adapter does not boot twice.
	booted bool
	// frame is the per-pass hook that runs on every pass, tick or render.
	frame    func(tick uint32, progress uint8)
	pointer  PointerSink
	progress uint8
	// verbs is the per-tick phase hook: the driver submits the tick's gameplay
	// commands (ProcessPlayers and its siblings) AFTER the recorded inputs are
	// buffered and BEFORE the pass, which is the ProcessInput -> ProcessPlayers
	// order a real GameLogic runs (diablo.cpp:1526-1531). A nil hook leaves the
	// replay driving the recorded input alone.
	verbs func(tick uint32)
	// inPass marks the frame hook running inside a live pass, so a frame command
	// queues for the next tick (ProcessInput's RepeatPlayerAction order).
	inPass bool
}

// DemoReplayStats is the accounting of one replay: the record histogram, the
// kernel passes the stream drove and how many commands each pass dispatched.
// A replay fixture pins these numbers because TraceHash alone proves little
// for a kernel with no handlers (the trace stays empty).
type DemoReplayStats struct {
	// Ticks is the number of kernel passes the stream drove.
	Ticks int
	// Commands is the number of kernel commands the stream submitted.
	Commands int
	// Records is the record-type histogram of the stream.
	Records DemoRecordCounts
	// CommandsPerTick is the command count of every pass, in pass order.
	CommandsPerTick []int
	// Hydrated reports that the replay booted from a save before its first
	// recorded input (the gbLoadGame path).
	Hydrated bool
}

// DemoRecordCounts is the record-type histogram of a demo stream.
type DemoRecordCounts struct {
	// GameTicks counts frame-boundary records.
	GameTicks int
	// Renders counts render-only frames.
	Renders int
	// MouseMotions, MouseButtonDowns, MouseButtonUps, MouseWheels count the
	// pointer records.
	MouseMotions, MouseButtonDowns, MouseButtonUps, MouseWheels int
	// KeyDowns and KeyUps count the keyboard records.
	KeyDowns, KeyUps int
	// Quits counts the recorded quit events.
	Quits int
	// Customs counts recorded SDL custom events, which carry no command.
	Customs int
}

// PointerSink receives the raw pointer and key records before they are buffered.
type PointerSink interface {
	MouseMotion(x, y uint16)
	Button(down bool)
	KeyDown(sym uint32)
	KeyUp(sym uint32)
}

// NewDemoReplay binds the adapter to the kernel that will run the passes.
func NewDemoReplay(k *kernel.Kernel) *DemoReplay {
	return &DemoReplay{kernel: k}
}

func (d *DemoReplay) WithFrameHook(hook func(tick uint32, progress uint8)) *DemoReplay {
	d.frame = hook
	return d
}

func (d *DemoReplay) WithPointer(sink PointerSink) *DemoReplay { d.pointer = sink; return d }

// WithClickRouter wires the tape-true click resolution onto the replay: every recorded
// left press resolves through the router into the gameplay command it means, and that
// command is buffered beside the raw button record for the same tick.
//
// This is what puts the seven-offset probe ON the demo path: without it a replay
// carries the recorded pointer events and nothing else, which is the state the mhw0
// draft called "the click resolution does not exist".
func (d *DemoReplay) WithClickRouter(router *ClickRouter) *DemoReplay {
	d.router = router

	return d
}

// WithHydrate wires the save the replay boots from: the demo path then submits
// the hydrate command BEFORE the first recorded input, which is what makes a
// tape replay from the reference session instead of from scratch
// (timedemo_test.cpp:69-76). A nil source leaves the replay booting as before.
func (d *DemoReplay) WithHydrate(source HydrateSource) *DemoReplay {
	d.hydrate = source

	return d
}

// WithPerTickVerbs wires the per-tick phase hook: after the tick's recorded inputs
// are buffered and before the pass, the hook submits the tick's gameplay commands
// — the hero's KindProcessPlayers, the monsters' KindProcessMonsters — so a
// replayed tape advances the DESTINATION machine exactly as the window's Game
// does. Without it a replay carries inputs and dispatches them, but no phase ever
// reads the state they armed.
//
// The order is load-bearing: the buffered input is submitted first, so the click
// is dispatched before the pass that reads the destination it set.
func (d *DemoReplay) WithPerTickVerbs(verbs func(tick uint32)) *DemoReplay {
	d.verbs = verbs

	return d
}

// Replay runs the whole stream through the adapter and returns the event-trace
// hash: the same stream and the same kernel seed must yield the same hash.
// The stream uses this engine's 5-byte header framing.
func (d *DemoReplay) Replay(stream io.Reader) (uint64, error) {
	return d.drain(stream, demo.EngineFraming)
}

// ReplayUpstream runs a devilutionX .dmo through the adapter. Its header
// carries the settings block between the save number and the first record
// (demomode.cpp:157-187), so the first record sits at offset 32.
func (d *DemoReplay) ReplayUpstream(stream io.Reader) (uint64, error) {
	return d.drain(stream, demo.UpstreamFraming)
}

// Stats returns the accounting of the last replay.
func (d *DemoReplay) Stats() DemoReplayStats { return d.stats }

// QueueCommand buffers a command a frame hook raised: ProcessInput commands queue
// for the next GameTick (diablo.cpp:240-241, :1528).
func (d *DemoReplay) QueueCommand(command kernel.Command) {
	if d.inPass {
		command.Tick = d.tick + 1
	} else {
		command.Tick = d.tick
	}
	d.pending = append(d.pending, command)
	d.stats.Commands++
}

// Tick closes the tick boundary the stream recorded: the buffered inputs are
// submitted at the current tick and the kernel runs its single ordered pass.
func (d *DemoReplay) Tick(progress uint8) {
	d.stats.Records.GameTicks++
	d.progress = progress
	d.pass()
}

// Render closes a render-only frame: upstream's !runGameLoop arm runs ProcessInput
// and draws, never GameLogic (diablo.cpp:925-941).
func (d *DemoReplay) Render(progress uint8) {
	d.stats.Records.Renders++
	d.progress = progress
	if d.frame != nil {
		d.frame(d.tick, progress)
	}
}

// QuitPass runs the pass a quit record owns before Quit is delivered: it is a
// kernel pass, but not a recorded game tick.
func (d *DemoReplay) QuitPass() { d.pass() }

// Custom accounts one recorded SDL custom event, which carries no command.
func (d *DemoReplay) Custom(uint8) {
	d.stats.Records.Customs++
}

// MouseMotion records the recorded pointer position for the current tick.
func (d *DemoReplay) MouseMotion(x, y uint16) {
	d.stats.Records.MouseMotions++
	if d.pointer != nil {
		d.pointer.MouseMotion(x, y)
	}
	d.buffer(kernel.Command{Kind: kernel.KindMouseMotion, A: int32(x), B: int32(y)})
}

// MouseButton records a button press or release for the current tick.
//
//nolint:revive // "down" is the recorded event direction (demomode.cpp:833-840), not a control flag.
func (d *DemoReplay) MouseButton(button uint8, x, y, mod uint16, down bool) {
	if down {
		d.stats.Records.MouseButtonDowns++
	} else {
		d.stats.Records.MouseButtonUps++
	}

	if d.pointer != nil {
		d.pointer.MouseMotion(x, y)
		d.pointer.Button(down)
	}
	d.buffer(kernel.Command{
		Kind: kernel.KindMouseButton,
		A:    int32(button),
		B:    int32(x)<<16 | int32(y),
		C:    int32(mod),
		Down: down,
	})

	if down {
		d.bufferClick(x, y)
	}
}

// MouseWheel records wheel motion for the current tick.
func (d *DemoReplay) MouseWheel(x, y int16, mod uint16) {
	d.stats.Records.MouseWheels++
	d.buffer(kernel.Command{Kind: kernel.KindMouseWheel, A: int32(x), B: int32(y), C: int32(mod)})
}

// Key records a key press or release for the current tick.
//
//nolint:revive // "down" is the recorded event direction (demomode.cpp:891-901), not a control flag.
func (d *DemoReplay) Key(sym uint32, mod uint16, down bool) {
	if down {
		d.stats.Records.KeyDowns++
	} else {
		d.stats.Records.KeyUps++
	}

	if d.pointer != nil {
		if down {
			d.pointer.KeyDown(sym)
		} else {
			d.pointer.KeyUp(sym)
		}
	}
	d.buffer(kernel.Command{Kind: kernel.KindKey, A: int32(sym), B: int32(mod), Down: down})
}

// Quit submits the quit command at once: a stream may end right after it, with
// no further tick record to flush a buffered command.
func (d *DemoReplay) Quit() {
	d.stats.Records.Quits++
	d.stats.Commands++

	d.kernel.Submit(kernel.Command{Tick: d.tick, Kind: kernel.KindQuit})
}

// drain consumes one stream with the given framing and reports the trace hash.
// The hydrate command, when one is wired, is submitted FIRST: upstream sets
// gbLoadGame before StartGame, so the save exists before the first record is
// read (timedemo_test.cpp:69-76).
func (d *DemoReplay) drain(stream io.Reader, framing demo.Framing) (uint64, error) {
	d.stats = DemoReplayStats{}
	d.bootFromSave()

	if err := demo.NewPlaybackFramed(stream, d, framing).Run(); err != nil {
		return 0, fmt.Errorf("game: demo replay: %w", err)
	}

	return d.kernel.TraceHash(), nil
}

// bootFromSave submits the hydrate command the wired source states, ONCE: the
// pass that dispatches it is the tick the save's hero already exists on, and the
// tape's own records follow it (ADR-018 laws 1 and 3).
//
// A KERNEL WITH NO REGISTERED HYDRATE HANDLER accepts the command and emits
// nothing, so "accepted" is not "booted": the booted flag is set from the
// KindSessionHydrated EVENT the pass actually emitted. That distinction is the
// difference between a tape that plays the reference session and a tape that
// plays an empty one with a plausible-looking log.
func (d *DemoReplay) bootFromSave() {
	if d.hydrate == nil || d.booted {
		return
	}

	command, ok := d.hydrate.HydrateCommand()
	if !ok {
		return
	}

	d.booted = true
	d.stats.Commands++

	command.Tick = d.tick
	d.kernel.Submit(command)
}

// noteHydrated records the boot the pass actually produced: the flag is set from
// the KindSessionHydrated EVENT, which only a registered handler can emit.
func (d *DemoReplay) noteHydrated(events []kernel.Event) {
	for _, event := range events {
		if event.Kind == kernel.KindSessionHydrated {
			d.stats.Hydrated = true
		}
	}
}

// pass submits the buffered inputs and runs one kernel pass.
func (d *DemoReplay) pass() {
	d.stats.Ticks++
	d.stats.CommandsPerTick = append(d.stats.CommandsPerTick, len(d.pending))
	d.stats.Commands += len(d.pending)

	for _, cmd := range d.pending {
		d.kernel.Submit(cmd)
	}

	d.pending = nil

	d.inPass = true
	d.noteHydrated(d.kernel.PassBetween(d.tick, func() {
		if d.frame != nil {
			d.frame(d.tick, d.progress)
		}
		if d.verbs != nil {
			d.verbs(d.tick)
		}
	}))
	d.inPass = false
	d.tick++
}

// buffer holds one input command until the tick boundary that owns it.
func (d *DemoReplay) buffer(cmd kernel.Command) {
	cmd.Tick = d.tick
	d.pending = append(d.pending, cmd)
}

// bufferClick resolves one recorded press into the gameplay command it means, when a
// click router is wired. A record that raises no command (a non-left button, or a
// held button keeping its target) buffers nothing.
func (d *DemoReplay) bufferClick(x, y uint16) {
	if d.router == nil {
		return
	}

	command, ok := d.router.Command(demo.MouseButtonRecord{Button: leftButton, X: x, Y: y, Down: true})
	if !ok {
		return
	}

	d.buffer(command)
}
