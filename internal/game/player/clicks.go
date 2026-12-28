package player

import (
	"github.com/bmcszk/devilutionGo/internal/game/kernel"
	"github.com/bmcszk/devilutionGo/internal/game/world"
)

// RegisterClicks wires the click verbs that ARM a destination: a walk click
// builds the whole path to the tile it names, an attack click paths to the
// monster's future tile and arms ACTION_ATTACKMON, and a pickup click paths to
// the item and arms ACTION_PICKUPAITEM (or ACTION_PICKUPITEM when the inventory
// screen is open — the command's B word, diablo.cpp:258).
//
// None of them changes the hero's tile or rolls a die: the destination is
// executed by the per-tick pass at the action frame (ADR-018 laws 2 and 3). A
// click no path reaches emits nothing.
func RegisterClicks(k *kernel.Kernel, s *Session) {
	k.Register(kernel.KindMouseWalk, walkClickHandler(s))
	k.Register(kernel.KindPlayerMove, walkClickHandler(s))
	k.Register(kernel.KindMouseAttack, attackClickHandler(s))
	k.Register(kernel.KindMousePickup, pickupClickHandler(s))
	k.Register(kernel.KindMouseObject, objectClickHandler(s))
}

// walkClickHandler applies one walk click: A and B are the target tile.
func walkClickHandler(s *Session) kernel.Handler {
	return func(c kernel.Command, _ *kernel.Streams) []kernel.Event {
		return s.WalkTo(world.Tile{X: int(c.A), Y: int(c.B)})
	}
}

// attackClickHandler applies one attack click: C is the monster id.
func attackClickHandler(s *Session) kernel.Handler {
	return func(c kernel.Command, _ *kernel.Streams) []kernel.Event {
		return s.AttackMonster(int(c.C))
	}
}

// pickupClickHandler applies one pickup click: A is the item index and B the
// inventory-screen flag.
func pickupClickHandler(s *Session) kernel.Handler {
	return func(c kernel.Command, _ *kernel.Streams) []kernel.Event {
		return s.GoToItem(int(c.A), c.B != 0)
	}
}

// WalkTo arms a walk destination — CMD_WALKXY's state half (OnWalk,
// msg.cpp:1209-1220): the queued path is cleared FIRST, then the whole path to
// the tile is built, and no action is armed, so arriving leaves the hero
// standing.
//
// The verb reads the hero's TILE, and the world slice is the tile authority: the
// entity is synced first, because a click can arrive before the first per-tick
// pass did it (the window's opening frame after a pack raise, or a tape's click
// in the raise's own tick) — a path built from a stale (0,0) future would walk
// the wrong way (the new lane pin found it).
func (s *Session) WalkTo(target world.Tile) []kernel.Event {
	hero, ok := s.hero()
	if !ok || !world.InDungeonBounds(target.X, target.Y) {
		return nil
	}

	s.syncHeroTile()

	s.clearPath()
	hero.DestAction = ActionNone

	steps := s.MakePlrPath(target)
	if steps == 0 {
		return nil
	}

	return []kernel.Event{pathedEvent(steps, target)}
}

// AttackMonster arms ACTION_ATTACKMON on a monster id — OnAttackMonster
// (msg.cpp:1812-1821): the path is built only when the monster is farther than
// one tile, and the approach stops one tile short (endspace=false).
func (s *Session) AttackMonster(id int) []kernel.Event {
	hero, ok := s.hero()
	if !ok || s.Targets == nil {
		return nil
	}

	target, alive, ok := s.Targets.MonsterAt(id)
	if !ok || !alive {
		return nil
	}

	s.syncHeroTile()

	hero.DestAction = ActionAttackMon
	hero.DestParam1 = id

	steps := 0
	if walkingDistance(tileOf(hero.Position.Tile), target) > 1 {
		steps = s.MakePlrPathApproach(target)
	}

	if steps == 0 {
		// Already in reach: the destination is the whole announcement.
		return []kernel.Event{pathedEvent(0, target)}
	}

	return []kernel.Event{pathedEvent(steps, target)}
}

// GoToItem arms the pickup destination on a floor item — OnGotoGetItem /
// OnGotoAutoGetItem (msg.cpp:1263-1270, :1514-1522): the path to the item's tile
// (endspace=false, so the hero stops beside it) and the row the inventory-screen
// flag selects.
//
//nolint:revive // toHand is the inventory-screen flag the click row carries (msg.cpp:1262, :1513).
func (s *Session) GoToItem(index int, toHand bool) []kernel.Event {
	hero, ok := s.hero()
	if !ok || s.Pickup == nil {
		return nil
	}

	tile, ok := s.Pickup.ItemTile(index)
	if !ok {
		return nil
	}

	s.syncHeroTile()

	hero.DestAction = ActionPickupAItem
	if toHand {
		hero.DestAction = ActionPickupItem
	}

	hero.DestParam1 = index

	steps := s.MakePlrPathApproach(tile)

	// The item is neither in reach nor reachable when no step was queued and it
	// lies farther than a tile off.
	outOfReach := absInt(hero.Position.Tile.X-tile.X) > 1 || absInt(hero.Position.Tile.Y-tile.Y) > 1
	if steps == 0 && outOfReach {
		// Nothing was armed that could fire, so the click announces nothing
		// (law 2).
		hero.DestAction = ActionNone

		return nil
	}

	return []kernel.Event{pathedEvent(steps, tile)}
}

// objectClickHandler arms ACTION_OPERATE on the object at the packed cursor tile.
func objectClickHandler(s *Session) kernel.Handler {
	return func(c kernel.Command, _ *kernel.Streams) []kernel.Event {
		tile := world.Tile{X: int(uint32(c.C) & 0xFFFF), Y: int((uint32(c.C) >> 16) & 0xFFFF)}
		return s.GoToObject(tile)
	}
}

// GoToObject arms ACTION_OPERATE on the object at tile (msg.cpp:1770-1782).
func (s *Session) GoToObject(tile world.Tile) []kernel.Event {
	hero, ok := s.hero()
	if !ok || s.Operate == nil {
		return nil
	}
	id, ok := s.Operate.FindObject(tile)
	if !ok {
		return nil
	}
	s.syncHeroTile()
	hero.DestAction = ActionOperate
	hero.DestParam1 = id
	steps := 0
	if hero.Position.Future != pointOf(tile) {
		steps = s.makePlrPath(tile, !s.Operate.ObjectSolid(id) && !s.Operate.ObjectDoor(id))
	}
	if steps == 0 {
		return nil
	}
	return []kernel.Event{pathedEvent(steps, tile)}
}

// pathedEvent is the announcement a click's path raises (KindPlayerPathed).
func pathedEvent(steps int, target world.Tile) kernel.Event {
	return kernel.Event{
		Kind: kernel.KindPlayerPathed,
		A:    int32(steps),
		B:    int32(target.Y*world.SizeX + target.X),
		C:    0,
	}
}

// walkingDistance is Point::WalkingDistance (engine/point.hpp): the Chebyshev
// distance upstream measures a monster's approach by (msg.cpp:1815).
func walkingDistance(from, to world.Tile) int {
	return max(absInt(from.X-to.X), absInt(from.Y-to.Y))
}
