// The headless tape run: a committed .dmo replayed through the device lane from
// the reference save (gbLoadGame, timedemo_test.cpp:69-76), with no window.
package main

import (
	"bytes"
	"encoding/hex"
	"fmt"
	"log/slog"
	"os"
	"strings"

	"github.com/bmcszk/devilutionGo/internal/engine"
	"github.com/bmcszk/devilutionGo/internal/game"
)

// exitTapeFailed is the code a tape that cannot be read or replayed exits with:
// the process could not do what it was told, which is the same class of failure
// a flag error is.
const exitTapeFailed = exitUsage

// readTapeBytes reads a tape file. A committed xxd dump (the repository's own
// fixture form: plain hex, comments allowed) is decoded; anything else is taken
// as the raw .dmo bytes.
func readTapeBytes(path string) ([]byte, error) {
	body, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read tape %s: %w", path, err)
	}

	if bytes.HasPrefix(body, []byte("00000000:")) {
		return decodeXXDTape(body)
	}

	return body, nil
}

// decodeXXDTape decodes an xxd dump of a tape: the hex column of every line,
// provenance comments and blanks skipped. It is the collection's own fixture
// form (xxd's layout) and it lives here rather than in a testsupport package
// because the headless binary may not link the display stack.
func decodeXXDTape(body []byte) ([]byte, error) {
	var raw []byte

	for i, line := range strings.Split(string(body), "\n") {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}

		decoded, err := hex.DecodeString(tapeHexColumn(trimmed))
		if err != nil {
			return nil, fmt.Errorf("decode xxd tape line %d (%q): %w", i+1, trimmed, err)
		}

		raw = append(raw, decoded...)
	}

	return raw, nil
}

// tapeHexColumn returns the hex part of one dump line: everything after the
// "OFFSET:" prefix, cut before the two-space separator that opens xxd's ASCII
// column.
func tapeHexColumn(line string) string {
	_, after, ok := strings.Cut(line, ":")
	if !ok {
		return strings.Join(strings.Fields(line), "")
	}

	if hexPart, _, found := strings.Cut(after, "  "); found {
		return strings.Join(strings.Fields(hexPart), "")
	}

	return strings.Join(strings.Fields(after), "")
}

// runHeadlessTape replays the tape at opts.tape and returns the process exit
// code. The lane boots WITHOUT a pack raise (bootDeviceLaneFromSave), which is
// what leaves the hydrate verb room to boot the session from the save the tape
// starts from.
func runHeadlessTape(opts runOptions) int {
	raw, err := readTapeBytes(opts.tape)
	if err != nil {
		slog.Error("headless tape: read", "tape", opts.tape, "err", err)

		return exitTapeFailed
	}

	src := &engine.MockTickSource{}
	g := game.NewGame(src)
	lane := bootDeviceLaneFromSave(src, g)

	replay := game.NewDemoReplay(g.Kernel).WithHydrate(lane.demoHydrate())

	hash, err := replay.ReplayUpstream(bytes.NewReader(raw))
	if err != nil {
		slog.Error("headless tape: replay", "tape", opts.tape, "err", err)

		return exitTapeFailed
	}

	stats := replay.Stats()
	slog.Info("headless tape complete", "tape", opts.tape, "ticks", stats.Ticks,
		"commands", stats.Commands, "hydrated", stats.Hydrated, "hash", fmt.Sprintf("%#x", hash))

	return 0
}
