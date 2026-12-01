package persist_test

import (
	"testing"

	"github.com/bmcszk/devilutionGo/internal/game/entities"
	"github.com/bmcszk/devilutionGo/internal/persist"
)

// The fixed offsets the player.txt walk gives each section (bytes from the
// block's start), for the Diablo (non-Hellfire) mode with 368-byte items. They
// are literals, derived by hand from the descriptor: 892 is InvBody, the forty
// inventory records follow the seven body slots, _pNumInv (4) then the 40-byte
// grid, then the eight belt slots, then the cursor item.
const (
	// itemBlockOff is InvBody's first byte.
	itemBlockOff = 892
	// numInvOff is _pNumInv, right after the forty-seven item records.
	numInvOff = 892 + 47*368
	// spdBlockOff is SpdList's first byte.
	spdBlockOff = 892 + 47*368 + 4 + 40
	// holdItemOff is the cursor item.
	holdItemOff = 892 + 47*368 + 4 + 40 + 8*368
	// goldOff is _pGold.
	goldOff = 460
)

// TestComposePlayerBlockSize pins the block length against the memory-map walk
// (internal/persist/testdata/memory_map/player.txt with the Hellfire-only rows
// excluded and 368-byte item records): 21680 bytes, which is what the reference
// save's offset arithmetic demands — header 43 + the 17 seed pairs + this block
// lands the 16 quest records exactly where the census decoded them.
func TestComposePlayerBlockSize(t *testing.T) {
	// given a zero player
	var player entities.Player

	// when the block is composed
	block := persist.ComposePlayerBlock(player, persist.PlayerBlockEnv{})

	// then its length is the walk's own
	if got := len(block); got != persist.SavePlayerSize {
		t.Fatalf("block = %d bytes, want %d", got, persist.SavePlayerSize)
	}
}

// TestComposePlayerBlockCarriesTheItemBlock pins the half the hero pack cannot
// carry: the seven body slots, forty inventory slots, the count, the grid, the
// eight belt slots and the cursor item, at the offsets the walk fixes.
func TestComposePlayerBlockCarriesTheItemBlock(t *testing.T) {
	// given a player with one equipped, one inventory and one belt item
	player := entities.Player{NumInv: 1, Gold: 226}
	player.InvBody[4] = entities.Item{Itype: 1, IDidx: 1, Seed: 111}
	player.InvList[0] = entities.Item{Itype: 11, IDidx: 0, Seed: 222, Ivalue: 226}
	player.SpdList[0] = entities.Item{Itype: 0, IDidx: 24, Seed: 333}
	player.HoldItem = entities.Item{Itype: 5, IDidx: 2, Seed: 444}

	// when the block is composed
	block := persist.ComposePlayerBlock(player, persist.PlayerBlockEnv{})

	// then each item image sits at its walk offset
	checks := []struct {
		name string
		off  int
		want uint32
	}{
		{"InvBody[4].Seed", itemBlockOff + 4*persist.SaveItemSize(persist.GameMode{}), 111},
		{"InvList[0].Seed", itemBlockOff + 7*persist.SaveItemSize(persist.GameMode{}), 222},
		{"SpdList[0].Seed", spdBlockOff, 333},
		{"HoldItem.Seed", holdItemOff, 444},
	}

	for _, check := range checks {
		if got := persist.ReadLE32(block, check.off); got != check.want {
			t.Fatalf("%s at offset %d = %d, want %d", check.name, check.off, got, check.want)
		}
	}

	// and _pNumInv sits between the inventory list and the grid
	if got := int32(persist.ReadLE32(block, numInvOff)); got != 1 {
		t.Fatalf("_pNumInv = %d, want 1", got)
	}

	// and _pGold is the player's gold
	if got := int32(persist.ReadLE32(block, goldOff)); got != 226 {
		t.Fatalf("_pGold = %d, want 226", got)
	}
}
