package items

import (
	"github.com/bmcszk/devilutionGo/internal/game/kernel"
)

// SelectionBottom is the cell a landed floor item is selectable through.
const SelectionBottom uint8 = 1 << 0

// ProcessItems advances each dropping item and lands it on its last frame.
func (r *Registry) ProcessItems() {
	for i := range r.activeCount {
		item := &r.items[r.active[i]]
		if !item.AnimFlag {
			continue
		}
		item.AnimInfo.ProcessAnimation()
		if item.AnimInfo.IsLastFrame() {
			item.AnimInfo.CurrentFrame = item.AnimInfo.NumberOfFrames - 1
			item.AnimFlag = false
			item.SelectionRegion = SelectionBottom
		}
	}
}

// Register wires the floor's per-tick item pass.
func Register(k *kernel.Kernel, reg *Registry) {
	k.Register(kernel.KindProcessItems, func(kernel.Command, *kernel.Streams) []kernel.Event {
		reg.ProcessItems()

		return nil
	})
}
