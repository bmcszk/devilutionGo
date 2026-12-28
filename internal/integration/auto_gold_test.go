package integration_test

import (
	"testing"

	diabloinventory "github.com/bmcszk/devilutionGo/internal/diablo/inventory"
	diabloitems "github.com/bmcszk/devilutionGo/internal/diablo/items"
	"github.com/bmcszk/devilutionGo/internal/game/entities"
	gameitems "github.com/bmcszk/devilutionGo/internal/game/items"
	"github.com/bmcszk/devilutionGo/internal/game/kernel"
	"github.com/bmcszk/devilutionGo/internal/game/player"
	"github.com/bmcszk/devilutionGo/internal/game/world"
)

type autoGoldLane struct {
	state   *world.State
	floor   *gameitems.Registry
	hero    *entities.Player
	session *player.Session
	kernel  *kernel.Kernel
	arrival world.Tile
	pile    world.Tile
}

func TestAutoGoldPickupCollectsAPileTheHeroWalksPast(t *testing.T) {
	// given a hero walking one step past a gold pile next to the arrival tile
	lane := newAutoGoldLane(t)

	// when the hero walks to the arrival tile
	lane.walk()

	// then the hero arrived and the pile is in the inventory
	lane.assertCollected(t, 37)
}

func newAutoGoldLane(t *testing.T) *autoGoldLane {
	t.Helper()
	state := world.NewState()
	floor := gameitems.NewRegistry(state)
	start := world.Tile{X: 10, Y: 10}
	arrival := world.Tile{X: 10, Y: 11}
	pileTile := world.Tile{X: 11, Y: 10}
	hero := &entities.Player{Class: 0, GFXNum: player.WeaponSwordShield}
	state.MoveHero(start)
	streams := kernel.NewStreams(0)
	index, ok := floor.Allocate()
	if !ok {
		t.Fatal("Allocate refused")
	}
	gold := entities.Item{Itype: int8(diabloinventory.ItemTypeGold), IDidx: 0, Value: 37}
	if !state.OccupyItem(index, pileTile) || !floor.Put(index, gold, pileTile) {
		t.Fatal("place gold pile")
	}
	collector := diabloitems.AutoGold{
		Floor: floor, State: state, Hero: hero, Enabled: true,
		NextSeed: func() uint32 { return uint32(kernel.StreamNext(streams, kernel.VanillaStream).AdvanceRndSeed()) },
	}
	session := player.New(state, hero, player.Options{
		Anims:      warriorAnimSource{class: 0},
		AutoPickup: collector.Collect,
	})
	if !session.SetPlrAnims() {
		t.Fatal("SetPlrAnims refused")
	}
	k := kernel.New(nil, nil)
	player.RegisterClicks(k, session)
	player.RegisterPlayers(k, session)

	return &autoGoldLane{
		state: state, floor: floor, hero: hero, session: session, kernel: k, arrival: arrival, pile: pileTile,
	}
}

func (l *autoGoldLane) walk() {
	l.kernel.Submit(kernel.Command{Tick: 0, Kind: kernel.KindMouseWalk, A: int32(l.arrival.X), B: int32(l.arrival.Y)})
	for tick := range uint32(20) {
		l.kernel.Submit(kernel.Command{Tick: tick, Kind: kernel.KindProcessPlayers})
		l.kernel.Pass(tick)
		if l.state.Hero() == l.arrival {
			return
		}
	}
}

func (l *autoGoldLane) assertCollected(t *testing.T, want int) {
	t.Helper()
	if l.state.Hero() != l.arrival {
		t.Fatalf("hero tile = %v, want %v", l.state.Hero(), l.arrival)
	}
	if l.floor.Count() != 0 || l.state.ItemSlotAt(l.pile) != 0 {
		t.Fatalf("floor count/item cell = %d/%d, want 0/0", l.floor.Count(), l.state.ItemSlotAt(l.pile))
	}
	if l.hero.Gold != want || l.hero.NumInv != 1 || l.hero.InvList[0].Value != want {
		t.Fatalf("hero gold/numInv/pile = %d/%d/%d, want %d/1/%d",
			l.hero.Gold, l.hero.NumInv, l.hero.InvList[0].Value, want, want)
	}
}
