package integration_test

// The reference stream: the committed demo 0 save read through the PRODUCTION
// import (internal/diablo/gamesave), so this pin and the headless tape boot
// (`cmd/devilutionGo -headless -tape`) hydrate from one decoder instead of a
// test-side copy of the walk.
//
// What this file adds to the production read is only the fixture plumbing: the
// committed xxd dump on disk, decoded into the archive's game entry.

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/bmcszk/devilutionGo/internal/diablo/gamesave"
	"github.com/bmcszk/devilutionGo/internal/game/testsupport"
	"github.com/bmcszk/devilutionGo/internal/persist"
)

// referenceMode is the reference tape's mode: shareware Diablo (gbIsSpawn,
// timedemo_test.cpp:66).
var referenceMode = persist.GameMode{Spawn: true}

// referenceSource decodes the reference game stream into the import source the
// pin hydrates from.
func referenceSource(t *testing.T) gamesave.Source {
	t.Helper()

	source, err := gamesave.NewSource(referenceStreamEntry(t), referenceMode)
	if err != nil {
		t.Fatalf("gamesave.NewSource: %v", err)
	}

	return source
}

// referenceStreamEntry returns the reference archive's game entry, codec-decoded
// into the plaintext the memory map describes.
func referenceStreamEntry(t *testing.T) []byte {
	t.Helper()

	raw := decodeReferenceArchive(t)

	path := filepath.Join(t.TempDir(), "reference_single_0.sv")
	if err := os.WriteFile(path, raw, 0o600); err != nil {
		t.Fatalf("write reference archive: %v", err)
	}

	entry, err := persist.ReadArchiveEntry(persist.LegacySVStore{Path: path, Mode: referenceMode}, persist.GameEntryName)
	if err != nil {
		t.Fatalf("read reference game entry: %v", err)
	}

	return entry
}

// decodeReferenceArchive returns the committed reference archive's bytes: the xxd
// dump of the pinned upstream fixture (pin e1ad0c2b6, sha256 78c0708a...).
func decodeReferenceArchive(t *testing.T) []byte {
	t.Helper()

	dump, err := os.ReadFile(parityReferenceHex)
	if err != nil {
		t.Fatalf("read committed reference dump: %v", err)
	}

	raw, err := testsupport.DecodeXXD(dump)
	if err != nil {
		t.Fatalf("decode committed reference dump: %v", err)
	}

	return raw
}
