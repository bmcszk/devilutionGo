// Headless run mode: the game loop advances on a mock tick source and exits
// after a fixed tick count, with no window (ADR-020, decision 1).
package main

import (
	"log/slog"
	"time"

	"github.com/bmcszk/devilutionGo/internal/engine"
	"github.com/bmcszk/devilutionGo/internal/game"
)

// tickDuration is the fixed step the headless loop advances the clock by.
const tickDuration = 50 * time.Millisecond

// runHeadless drives the tick loop and returns the process exit code. A tape
// replays through the device lane BEFORE the plain tick loop runs, so the loop
// then advances a session the tape left behind; the plain loop alone boots
// nothing and is the run-and-exit probe it always was.
func runHeadless(opts runOptions) int {
	if opts.tape != "" {
		return runHeadlessTape(opts)
	}

	src := &engine.MockTickSource{}

	g := game.NewGame(src)
	for range opts.ticks {
		src.NowValue += tickDuration
		g.Update(tickDuration)
	}

	slog.Info("headless run complete", "ticks", opts.ticks)

	return 0
}
