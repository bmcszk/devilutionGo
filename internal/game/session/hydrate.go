// Package session owns the verbs that BOOT a session, as opposed to the ones
// that advance it: today the hydrate verb, which replaces a fresh session with
// the state a decoded save carries.
//
// It exists because the load verb is the one place three layers meet — the world
// grids, the monster registry and the floor registry — and none of them may
// reach into another's slots (ADR-008). The verb composes the three restore
// verbs the layers already expose and emits ONE event for the change (ADR-018
// law 2).
//
// Layer law (ADR-022): this package imports internal/game only. The DECODER and
// the save format live in internal/persist, which the caller wires in through
// the LoadSource seam — so a session package never reads a file and never learns
// the .sv layout.
package session

import (
	"github.com/bmcszk/devilutionGo/internal/game/entities"
	"github.com/bmcszk/devilutionGo/internal/game/items"
	"github.com/bmcszk/devilutionGo/internal/game/kernel"
	"github.com/bmcszk/devilutionGo/internal/game/monsters"
	"github.com/bmcszk/devilutionGo/internal/game/objects"
	"github.com/bmcszk/devilutionGo/internal/game/world"
)

// Loaded is one decoded save's whole session state, as the three layers below
// the verb each need it. It is a plain value, so the decoder owns no layer type.
type Loaded struct {
	// World is the world half: the level image, the grids, the hero tile and the
	// level identity.
	World world.LoadedState
	// Monsters is the live monster set in id order, plus MonsterKillCounts.
	Monsters monsters.LoadedMonsters
	// Floor is the item set the save carries, in SaveDroppedItems order.
	Floor items.LoadedFloor
	// Objects is the save's object block.
	Objects objects.Loaded
	// Hero is the hero entity the save carries: the entity and the block words
	// the persist decoder produced. The session keeps it for the export and for
	// the formulas that read it; a nil pointer means the caller had no entity.
	Hero *entities.Player
	// Replay runs the level-load consumers the save's own load applies to the RNG.
	Replay func(*kernel.Streams)
}

// LoadSource serves the decoded save a hydrate command writes: the seam the
// diablo layer's persist import fills. It is PURE — no clock, no environment, no
// map iteration — because two calls on the same bytes must produce equal state
// (the determinism contract).
type LoadSource interface {
	// Loaded returns the decoded session, ok=false when the save cannot be read.
	Loaded() (Loaded, bool)
}

// Registry is the monster registry surface the verb writes.
type Registry interface {
	// Restore replaces the live monster set and returns how many it wrote.
	Restore(live []entities.Monster, killCounts []int32) int
	// Count is how many monsters the registry now holds.
	Count() int
}

// Floor is the item registry surface the verb writes.
type Floor interface {
	// Restore replaces the floor with the save's items and returns how many it
	// wrote.
	Restore(floor items.LoadedFloor) int
}

// HeroState is the session state surface the verb writes: the world slice's
// loaded-state restore plus the hero entity the export reads.
type HeroState interface {
	// RestoreLoadedState writes the world half and reports whether it landed.
	RestoreLoadedState(loaded world.LoadedState) bool
	// RestoreHero puts the hero on its tile, the loaded sibling of CreateFromPack.
	RestoreHero(tile world.Tile)
	// Hero is the tile the hero stands on.
	Hero() world.Tile
}

// ObjectRegistry restores the object block onto the grid.
type ObjectRegistry interface {
	Restore(objects.Loaded) int
}

// Vision is the lighting subsystem's activation seam: the hero's reveal slot,
// which a load starts on the tile the save puts the hero on (ActivateVision,
// InitPlayer, player.cpp:2510). A session with no lighting subsystem supplies
// nil, and the loaded session then reveals nothing until something else
// activates the slot.
type Vision interface {
	// ActivateHero starts the local hero's vision slot on tile with the light
	// radius the hero block carries (_pLightRad).
	ActivateHero(tile world.Tile, radius uint8)
}

// Session is the live session the hydrate verb writes: the three states and the
// hero entity the export reads back.
type Session struct {
	State    HeroState
	Monsters Registry
	Floor    Floor
	// Hero is the entity the save carries, kept for the export and the formulas.
	Hero *entities.Player
	// Objects is the object registry the verb hydrates; nil skips it.
	Objects ObjectRegistry
	// Vision is the lighting subsystem's activation seam; nil leaves the hero's
	// reveal slot alone.
	Vision Vision
}

// RegisterHydrate wires the session's load verb: a HydrateSession command writes
// the state the source serves into the three registries and announces it once.
// A source that cannot read the save, and a session that already booted, emits
// nothing (ADR-018 law 2) — the gate owns the second-hydrate refusal
// (world.RuleAlreadyLoaded), so a command that reaches the handler is a command
// that may run.
func RegisterHydrate(k *kernel.Kernel, live *Session, source LoadSource) {
	k.Register(kernel.KindHydrateSession, hydrateHandler(live, source))
}

// hydrateHandler applies one HydrateSession command.
func hydrateHandler(live *Session, source LoadSource) kernel.Handler {
	return func(_ kernel.Command, streams *kernel.Streams) []kernel.Event {
		loaded, ok := source.Loaded()
		if !ok || !live.hydrate(loaded) {
			return nil
		}

		if loaded.Replay != nil {
			loaded.Replay(streams)
		}

		return []kernel.Event{{
			Kind: kernel.KindSessionHydrated,
			A:    int32(loaded.World.Level),
			B:    int32(loaded.World.HeroTile.Y*world.SizeX + loaded.World.HeroTile.X),
			C:    int32(live.Monsters.Count()),
		}}
	}
}

// hydrate writes the three layers in the order the save's own load reads them —
// the level and the hero first, then the monsters, then the floor — and reports
// whether the world half landed. A refused world half leaves every registry
// untouched.
func (s *Session) hydrate(loaded Loaded) bool {
	if !s.State.RestoreLoadedState(loaded.World) {
		return false
	}

	s.State.RestoreHero(loaded.World.HeroTile)
	s.activateVision(loaded)
	s.Monsters.Restore(loaded.Monsters.Monsters, loaded.Monsters.KillCounts)
	s.Floor.Restore(loaded.Floor)
	if s.Objects != nil {
		s.Objects.Restore(loaded.Objects)
	}
	s.Hero = loaded.Hero

	return true
}

// activateVision starts the hero's reveal slot where the save put it — the
// ActivateVision half of InitPlayer (player.cpp:2510). The radius is the block's
// own _pLightRad, so a hero who equipped a brighter torch reveals further
// without a second rule. A session with no vision wired, and a save with no hero
// entity, activate nothing.
func (s *Session) activateVision(loaded Loaded) {
	if s.Vision == nil || loaded.Hero == nil {
		return
	}

	s.Vision.ActivateHero(loaded.World.HeroTile, uint8(loaded.Hero.LightRad))
}
