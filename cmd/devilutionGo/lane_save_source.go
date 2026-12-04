// The lane's SAVE source: the committed reference save decoded into the session
// the hydrate verb writes, so a tape replay boots from the save it was recorded
// against instead of from an empty session (gbLoadGame, timedemo_test.cpp:69-76
// -> diablo.cpp:2712-2715).
//
// The decode is production code (internal/diablo/gamesave), not a test copy: the
// same walk serves the import pin. What lives here is the composition root's own
// business — which file to read, and the fact that a save fixture is a committed
// hex dump of an MPQ archive, so the bytes take one trip through a temporary file
// to reach the project's archive reader.
package main

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/bmcszk/devilutionGo/internal/diablo/gamesave"
	"github.com/bmcszk/devilutionGo/internal/game/entities"
	"github.com/bmcszk/devilutionGo/internal/game/session"
	"github.com/bmcszk/devilutionGo/internal/persist"
)

const (
	// referenceSaveDump is the committed reference save the tape was recorded
	// against: timerun demo 0 from WarriorLevel1to2, an xxd dump so the suite never
	// reads a raw binary or a devilutionX checkout.
	referenceSaveDump = "internal/persist/testdata/demo_0_reference_spawn_0.sv.hex"
	// referenceMode is the tape's game mode: shareware Diablo (gbIsSpawn,
	// timedemo_test.cpp:66).
	referenceModeSpawn = true
	// repoRootDepth bounds the upward walk to the repository root.
	repoRootDepth = 8
)

// laneSource adapts a save source for the lane: the hero it serves IS the lane's
// hero entity, filled in place rather than replaced. Every registration that
// captured that pointer at assembly — the attack formula's, the export's — then
// reads the loaded hero, and the session keeps the same pointer too.
type laneSource struct {
	inner session.LoadSource
	hero  *entities.Player
}

// referenceSavePath resolves the committed reference save from the working
// directory, or "" when the repository is not reachable.
func referenceSavePath() string {
	dir, err := os.Getwd()
	if err != nil {
		return ""
	}

	for range repoRootDepth {
		candidate := filepath.Join(dir, referenceSaveDump)
		if _, statErr := os.Stat(candidate); statErr == nil {
			return candidate
		}

		parent := filepath.Dir(dir)
		if parent == dir {
			return ""
		}

		dir = parent
	}

	return ""
}

// loadReferenceSource decodes the committed reference save into the lane's hydrate
// source. Every failure is an error and never an empty source: a tape that cannot
// boot from its save must fail the run, not replay an empty session.
func loadReferenceSource() (gamesave.Source, error) {
	path := referenceSavePath()
	if path == "" {
		return gamesave.Source{}, fmt.Errorf("reference save: %s not found above the working directory: %w",
			referenceSaveDump, os.ErrNotExist)
	}

	mode := persist.GameMode{Spawn: referenceModeSpawn}

	entry, err := readGameEntryFromDump(path, mode)
	if err != nil {
		return gamesave.Source{}, err
	}

	source, err := gamesave.NewSource(entry, mode)
	if err != nil {
		return gamesave.Source{}, fmt.Errorf("reference save %s: %w", path, err)
	}

	return source, nil
}

// readGameEntryFromDump reads one committed save dump into its decoded game
// entry: the hex text is decoded, then handed to the archive reader, which takes a
// path — so the bytes make one trip through a temporary file.
func readGameEntryFromDump(path string, mode persist.GameMode) ([]byte, error) {
	dump, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read committed save dump %s: %w", path, err)
	}

	raw, err := decodeXXDTape(dump)
	if err != nil {
		return nil, fmt.Errorf("decode committed save dump %s: %w", path, err)
	}

	dir, err := os.MkdirTemp("", "devilutiongo-save")
	if err != nil {
		return nil, fmt.Errorf("save scratch directory: %w", err)
	}

	defer func() { _ = os.RemoveAll(dir) }()

	scratch := filepath.Join(dir, "reference_single_0.sv")
	if err := os.WriteFile(scratch, raw, 0o600); err != nil {
		return nil, fmt.Errorf("write save scratch %s: %w", scratch, err)
	}

	entry, err := persist.ReadArchiveEntry(persist.LegacySVStore{Path: scratch, Mode: mode}, persist.GameEntryName)
	if err != nil {
		return nil, fmt.Errorf("read committed save %s: %w", path, err)
	}

	return entry, nil
}

// Loaded implements session.LoadSource.
func (s laneSource) Loaded() (session.Loaded, bool) {
	loaded, ok := s.inner.Loaded()
	if !ok || loaded.Hero == nil || s.hero == nil {
		return loaded, ok
	}

	*s.hero = *loaded.Hero
	loaded.Hero = s.hero

	return loaded, true
}
