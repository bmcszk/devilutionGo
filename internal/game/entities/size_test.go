package entities_test

import (
	"testing"
	"unsafe"

	"github.com/bmcszk/devilutionGo/internal/game/entities"
)

// TestStructSizesPinned documents each ported struct's Go size at the time
// of the port. Go sizes do NOT match the C++ ABI (different alignment, no
// packed Item arrays, GC pointers); the pin is a change-detector: any field
// addition or type change that moves a size must update the table here
// deliberately, with a note in the bean's PoW. To re-pin: print
// unsafe.Sizeof of the new layout and update the expected value.
func TestStructSizesPinned(t *testing.T) {
	// given
	tests := []struct {
		name   string
		size   func() uintptr
		pinned uintptr
	}{
		// Player grew by 896 bytes for the same reason: its seven body slots, forty
		// inventory slots, eight belt slots and the cursor item are Items, so the
		// item's AnimInfo widening carries through (56 x 16).
		// Player grew by 8 bytes when the destination machine landed: _pAFNum and
		// _pSFNum (the two action-frame words the class row fills) plus the
		// _pgfxnum byte, padded to the word boundary (player.h:284-291).
		{"Player", func() uintptr { return unsafe.Sizeof(entities.Player{}) }, 20616},
		{"Monster", func() uintptr { return unsafe.Sizeof(entities.Monster{}) }, 224},
		{"Object", func() uintptr { return unsafe.Sizeof(entities.Object{}) }, 144},
		// Item grew by 16 bytes when AnimInfo landed (items.h:196-199): SaveItem
		// writes the item's own animation frames, and a loaded floor item must
		// carry them back out.
		{"Item", func() uintptr { return unsafe.Sizeof(entities.Item{}) }, 352},
		{"ActorPosition", func() uintptr { return unsafe.Sizeof(entities.ActorPosition{}) }, 80},
		{"SpellCastInfo", func() uintptr { return unsafe.Sizeof(entities.SpellCastInfo{}) }, 16},
		{"Corpse", func() uintptr { return unsafe.Sizeof(entities.Corpse{}) }, 24},
		{"AnimData", func() uintptr { return unsafe.Sizeof(entities.AnimData{}) }, 16},
	}
	// when
	type measurement struct {
		name string
		got  uintptr
		want uintptr
	}
	measurements := make([]measurement, len(tests))
	for i, tt := range tests {
		measurements[i] = measurement{name: tt.name, got: tt.size(), want: tt.pinned}
	}
	// then
	for _, m := range measurements {
		t.Run(m.name, func(t *testing.T) {
			if m.got != m.want {
				t.Fatalf("size drift: %s is %d bytes, pinned %d — update the table deliberately or revert the change",
					m.name, m.got, m.want)
			}
		})
	}
}
