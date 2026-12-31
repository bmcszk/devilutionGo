package integration_test

import (
	"testing"

	"github.com/bmcszk/devilutionGo/internal/diablo/gamedata/itemgen"
	diabloinventory "github.com/bmcszk/devilutionGo/internal/diablo/inventory"
	"github.com/bmcszk/devilutionGo/internal/game/entities"
	"github.com/bmcszk/devilutionGo/internal/game/kernel"
	gamemonsters "github.com/bmcszk/devilutionGo/internal/game/monsters"
	"github.com/bmcszk/devilutionGo/internal/game/player"
)

// itemClassWeapon is the item_class Weapon ordinal the wear seam compares.
const itemClassWeapon uint8 = 1

// tapeWearProbe records the vanilla state around the first wear pass.
type tapeWearProbe struct {
	inner  player.DamageWeaponFunc
	before uint32
	after  uint32
	calls  int
}

func (p *tapeWearProbe) wear(streams *kernel.Streams) bool {
	if p.inner == nil {
		return false
	}

	p.calls++
	if p.calls == 1 {
		p.before, _ = streams.State(kernel.VanillaStream)
		broken := p.inner(streams)
		p.after, _ = streams.State(kernel.VanillaStream)

		return broken
	}

	return p.inner(streams)
}

// TestTapeLandedBlowDrawsOneWeaponWearCoin pins the one vanilla draw after a landed blow.
func TestTapeLandedBlowDrawsOneWeaponWearCoin(t *testing.T) {
	// given the live tape lane with its wear seam observed
	probe := &tapeWearProbe{}

	// when the live tape replays with its wear seam observed
	replayTheTapePrepared(t, liveBootSource(t), tapeWiringLiveAI, func(lane *tapeLane) {
		probe.inner = lane.player.DamageWeapon
		lane.player.DamageWeapon = probe.wear
	})

	// then a landed blow reached the seam
	if probe.calls == 0 {
		t.Fatal("the tape landed no blow through the DamageWeapon seam")
	}

	// and the first wear moved the vanilla stream by exactly one word
	next := kernel.NewStreams(probe.before)
	_, _ = next.Draw(kernel.VanillaStream)

	want, _ := next.State(kernel.VanillaStream)
	if probe.after != want {
		t.Fatalf("vanilla state after first wear = %#x, want one draw from %#x => %#x",
			probe.after, probe.before, want)
	}
}

// tapeBlowOutcome binds the action frame's hit to the content's damage formula.
func tapeBlowOutcome(
	registry *gamemonsters.Registry, hero *entities.Player,
) player.BlowOutcome {
	return func(streams *kernel.Streams, id int) ([]kernel.Event, bool) {
		return gamemonsters.HitMonsterOutcome(registry, hero, gamemonsters.AttackConfig{
			Stream: gamemonsters.StreamCombat,
		}, id, streams)
	}
}

// tapeDamageWeapon is DamageWeapon over the hero's held hands.
func tapeDamageWeapon(hero *entities.Player) player.DamageWeaponFunc {
	return func(streams *kernel.Streams) bool {
		state := itemgen.WeaponState{
			Left:  tapeHandState(hero.InvBody[diabloinventory.BodyHandLeft]),
			Right: tapeHandState(hero.InvBody[diabloinventory.BodyHandRight]),
		}
		result, err := itemgen.DamageWeapon(state, 30, func(bound int32) int32 {
			return int32(kernel.StreamRnd(streams, kernel.VanillaStream)(int(bound)))
		})
		if err != nil {
			return false
		}

		return tapeApplyWear(hero, result)
	}
}

// tapeHandState reads one equipped hand for the wear flow.
func tapeHandState(item entities.Item) itemgen.HandState {
	state := itemgen.HandState{
		Empty:      diabloinventory.ItemType(item.Itype) == diabloinventory.ItemTypeNone,
		Durability: item.Durability,
		PLDam:      int(item.PLDam),
	}
	if diabloinventory.ItemType(item.Itype) == diabloinventory.ItemTypeShield {
		state.ItemType = "Shield"
	}
	if item.Class == itemClassWeapon {
		state.Class = "Weapon"
	}

	return state
}

// tapeApplyWear replays DamageWeapon's actions onto the hero's hands.
func tapeApplyWear(hero *entities.Player, result itemgen.WearResult) bool {
	broken := false

	for _, action := range result.Actions {
		slot := diabloinventory.BodyHandLeft
		if action.Slot == itemgen.HandRight {
			slot = diabloinventory.BodyHandRight
		}

		item := &hero.InvBody[slot]
		switch action.Kind {
		case itemgen.WearDecayed:
			item.PLDam = int16(action.PLDam)
		case itemgen.WearDamaged:
			item.Durability = action.Durability
		case itemgen.WearBroken:
			item.Durability = action.Durability
			*item = diabloinventory.EmptyItem()
			broken = true
		default:
		}
	}

	return broken
}
