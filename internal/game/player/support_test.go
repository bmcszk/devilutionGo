package player_test

import (
	"testing"

	"github.com/bmcszk/devilutionGo/internal/engine"
	"github.com/bmcszk/devilutionGo/internal/game/entities"
	"github.com/bmcszk/devilutionGo/internal/game/kernel"
	"github.com/bmcszk/devilutionGo/internal/game/player"
	"github.com/bmcszk/devilutionGo/internal/game/world"
)

// east is the East direction's displacement (engine/displacement.hpp:247-275):
// the corridor the walk tests walk runs along it.
var east = world.Tile{X: 1, Y: -1}

// animSource serves the warrior row for the class ordinal the harness raises.
type animSource struct{ class int }

// targetTable is the scripted monster surface: id -> the tile it stands on.
type targetTable map[int]world.Tile

// pickupSink is the scripted floor-and-inventory half of the pickup row.
type pickupSink struct {
	items  map[int]world.Tile
	taken  []int
	refuse bool
}

// harness is one hero in a session with the click verbs and the per-tick pass
// wired exactly as the tick driver submits them: the queued input first, then
// the hero's per-tick verb, then ONE pass (diablo.cpp:1526-1531).
type harness struct {
	s     *player.Session
	k     *kernel.Kernel
	state *world.State
	hero  *entities.Player
	// pickup is the scripted floor-and-inventory sink.
	pickup *pickupSink
	// blows is how many action-frame blows the resolver was asked for.
	blows int
	// visionTiles is every tile MoveVision was called with.
	visionTiles []world.Tile
	now         uint32
}

// warriorRow is the committed class row of the sword+shield hero, read off
// internal/testdata/gamedata/classes/animations.tsv through the diablo layer's
// loader (internal/diablo/txtdata/classes_test.go:225-241). It is typed here
// rather than loaded because internal/game may not import the diablo layer
// (ADR-022); the numbers are the fixture's.
func warriorRow() player.AnimRow {
	return player.AnimRow{
		UnarmedFrames: 16, UnarmedActionFrame: 9,
		UnarmedShieldFrames: 16, UnarmedShieldActionFrame: 9,
		SwordFrames: 16, SwordActionFrame: 9,
		SwordShieldFrames: 16, SwordShieldActionFrame: 9,
		BowFrames: 16, BowActionFrame: 11,
		AxeFrames: 20, AxeActionFrame: 10,
		MaceFrames: 16, MaceActionFrame: 9,
		MaceShieldFrames: 16, MaceShieldActionFrame: 9,
		StaffFrames: 16, StaffActionFrame: 11,
		IdleFrames: 10, WalkingFrames: 8, BlockingFrames: 2, DeathFrames: 20,
		CastingFrames: 20, RecoveryFrames: 6, TownIdleFrames: 20, TownWalkingFrames: 8,
		CastingActionFrame: 14,
	}
}

// AnimRow implements player.AnimSource.
func (a animSource) AnimRow(class int) (player.AnimRow, bool) {
	return warriorRow(), class == a.class
}

// MonsterAt reports a scripted monster.
func (t targetTable) MonsterAt(id int) (tile world.Tile, alive, ok bool) {
	sited, known := t[id]

	return sited, known, known
}

// ItemTile reports where the scripted floor item lies.
func (p *pickupSink) ItemTile(index int) (world.Tile, bool) {
	tile, ok := p.items[index]

	return tile, ok
}

// Take records the pickup and reports whether it landed. refuse is the
// _iRequest guard's shape: a request already in flight changes nothing
// (player.cpp:1276, :1286).
func (p *pickupSink) Take(index int) bool {
	if p.refuse {
		return false
	}

	p.taken = append(p.taken, index)

	return true
}

// newHarness raises a sword+shield warrior on heroTile over the bare grid.
func newHarness(t *testing.T, heroTile world.Tile) *harness {
	t.Helper()

	state := world.NewState()
	hero := &entities.Player{Class: 0, GFXNum: player.WeaponSwordShield}
	hero.Position.Tile = engine.Point{X: heroTile.X, Y: heroTile.Y}
	hero.Position.Future = hero.Position.Tile

	// the world slice is the tile authority: the hero is put on its tile FIRST,
	// so the destination machine and the grid agree from the first click on (a
	// hydrate lands there in the same order, session.hydrate).
	state.MoveHero(heroTile)

	h := &harness{state: state, hero: hero, pickup: &pickupSink{items: map[int]world.Tile{}}}
	h.s = player.New(state, hero, player.Options{
		Anims: animSource{class: 0},
		Blow: func(*kernel.Streams, int) []kernel.Event {
			h.blows++

			return []kernel.Event{{Kind: kernel.KindMonsterDied}}
		},
		MoveVision: func(tile world.Tile) { h.visionTiles = append(h.visionTiles, tile) },
		Targets:    targetTable{},
		Pickup:     h.pickup,
	})

	if !h.s.SetPlrAnims() {
		t.Fatal("SetPlrAnims refused the committed class row")
	}

	h.k = kernel.New(nil, nil)
	player.RegisterClicks(h.k, h.s)
	player.RegisterPlayers(h.k, h.s)

	return h
}

// step runs one game tick with the click the input phase queued, if any.
func (h *harness) step(click *kernel.Command) []kernel.Event {
	if click != nil {
		click.Tick = h.now
		h.k.Submit(*click)
	}

	h.k.Submit(kernel.Command{Tick: h.now, Kind: kernel.KindProcessPlayers})
	events := h.k.Pass(h.now)
	h.now++

	return events
}

// placeMonster writes a monster into the session: the grid's dMonster cell (the
// blow's own target lookup reads it) and the destination machine's tile table.
func (h *harness) placeMonster(id int, tile world.Tile) {
	h.state.OccupyMonster(id, tile)

	table := targetTable{}
	if existing, ok := h.s.Targets.(targetTable); ok {
		for key, value := range existing {
			table[key] = value
		}
	}

	table[id] = tile
	h.s.Targets = table
}

// placeItem writes a scripted floor item at tile.
func (h *harness) placeItem(index int, tile world.Tile) {
	h.pickup.items[index] = tile
}

// heroTile is the tile the hero entity stands on.
func (h *harness) heroTile() world.Tile {
	return world.Tile{X: h.hero.Position.Tile.X, Y: h.hero.Position.Tile.Y}
}

// walkClick is the walk command a left press on tile raises.
func walkClick(tile world.Tile) kernel.Command {
	return kernel.Command{Kind: kernel.KindMouseWalk, A: int32(tile.X), B: int32(tile.Y)}
}

// attackClick is the attack command a left press on the harness's monster raises:
// the tests place one monster, id 0, so the click names id 0.
func attackClick() kernel.Command {
	return kernel.Command{Kind: kernel.KindMouseAttack, C: 0}
}

// pickupClick is the pickup command a left press on item index raises.
func pickupClick(index int) kernel.Command {
	return kernel.Command{Kind: kernel.KindMousePickup, A: int32(index)}
}

// countKind counts the events of one kind.
func countKind(events []kernel.Event, kind kernel.Kind) int {
	count := 0

	for _, event := range events {
		if event.Kind == kind {
			count++
		}
	}

	return count
}

// indexOfKind returns the first event index of kind, or -1.
func indexOfKind(events []kernel.Event, kind kernel.Kind) int {
	for i, event := range events {
		if event.Kind == kind {
			return i
		}
	}

	return -1
}

// setSolid makes one tile of the bare grid solid (the SOL record a wall's piece
// carries), so a step onto it is refused by PosOkPlayer.
func setSolid(h *harness, tile world.Tile) {
	const solidPiece = 1

	h.state.Grid().Piece[tile.Y][tile.X] = solidPiece

	if len(h.state.Grid().SOLData) <= solidPiece {
		h.state.Grid().SOLData = append(h.state.Grid().SOLData, world.TileSolid)
	}

	h.state.Grid().SOLData[solidPiece] = world.TileSolid
}

// wallRing walls a tile in: the eight neighbours of center become solid, so no
// path reaches anything outside the ring.
func wallRing(h *harness, center world.Tile) {
	for deltaX := -1; deltaX <= 1; deltaX++ {
		for deltaY := -1; deltaY <= 1; deltaY++ {
			if deltaX == 0 && deltaY == 0 {
				continue
			}

			setSolid(h, world.Tile{X: center.X + deltaX, Y: center.Y + deltaY})
		}
	}
}

// ptr returns a pointer to a command, for the ticks that carry a click.
func ptr[T any](value T) *T { return &value }
