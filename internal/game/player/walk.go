package player

import (
	"github.com/bmcszk/devilutionGo/internal/game/entities"
	"github.com/bmcszk/devilutionGo/internal/game/kernel"
	"github.com/bmcszk/devilutionGo/internal/game/world"
)

var autoPickupDirs = [8]world.Tile{
	{X: -1, Y: -1},
	{X: -1, Y: 1},
	{X: 1, Y: -1},
	{X: 1, Y: 1},
	{X: -1, Y: 0},
	{X: 0, Y: -1},
	{X: 1, Y: 0},
	{X: 0, Y: 1},
}

// DoWalk is DoWalk (player.cpp:403-441): the step's TILE moves on the walk
// animation's LAST frame, never before it, so a step costs the whole animation.
// The sound effect and sub-tile light offset stay presentation deviations.
func (s *Session) doWalk(rec *tickRecorder) bool {
	hero, ok := s.hero()
	if !ok || !hero.AnimInfo.IsLastFrame() {
		return false
	}

	// We reached the new tile: dPlayer moves with the hero (player.cpp:417-422).
	arrived := hero.Position.Temp
	s.State.MoveHero(tileOf(arrived))
	hero.Position.Tile = arrived

	// ChangeLightXY then ChangeVisionXY (player.cpp:425-430). The light slot is
	// the lighting slice's; the vision slot is wired through MoveVision.
	s.moveVision()

	// The stance the step leaves behind names the direction it walked.
	walked := hero.TempDirection
	s.startStand(rec, walked)
	s.clearStateVariables()
	s.autoPickup(rec, tileOf(arrived))

	if rec != nil {
		rec.note(kernel.KindPlayerStep, int32(walked), int32(arrived.Y*world.SizeX+arrived.X), 0)
	}

	return true
}

// autoPickup visits the eight neighbours in PathDirs order.
func (s *Session) autoPickup(rec *tickRecorder, tile world.Tile) {
	if s.AutoPickup == nil {
		return
	}
	for _, delta := range autoPickupDirs {
		next := world.Tile{X: tile.X + delta.X, Y: tile.Y + delta.Y}
		if !world.InDungeonBounds(next.X, next.Y) {
			continue
		}
		if ev, ok := s.AutoPickup(next); ok && rec != nil {
			rec.events = append(rec.events, ev)
		}
	}
}

// RegisterPlayers wires the hero's per-tick pass on k: one KindProcessPlayers
// command runs the mode function, the destination decision and the animation
// advance of ONE tick, in upstream's own order (player.cpp:3028-3061).
func RegisterPlayers(k *kernel.Kernel, s *Session) {
	k.Register(kernel.KindProcessPlayers, processPlayersHandler(s))
}

// processPlayersHandler is the per-tick pass handler.
func processPlayersHandler(s *Session) kernel.Handler {
	return func(_ kernel.Command, streams *kernel.Streams) []kernel.Event {
		return s.Tick(streams)
	}
}

// Tick is ProcessPlayers' body for the one local hero: the do-while that runs
// the mode function and the destination decision until the action finishes, then
// ONE animation advance (player.cpp:3028-3061).
//
// The per-player loop, ValidatePlayer, the death and drain-life guards of the
// same block (player.cpp:2979-3027) are single-player-free or belong to their own
// slices; this pass owns the destination machine.
func (s *Session) Tick(streams *kernel.Streams) []kernel.Event {
	hero, ok := s.hero()
	if !ok {
		return nil
	}

	s.syncHeroTile()

	rec := &tickRecorder{}

	for {
		finished := s.runMode(rec, streams)

		s.checkNewPath(rec, streams, finished)

		if !finished {
			break
		}
	}

	hero.AnimInfo.ProcessAnimation()

	return rec.events
}

// runMode is the switch on _pmode (player.cpp:3030-3055) for the two modes this
// slice drives; every other mode reports "not finished", exactly as upstream's
// stand/new-level/quit arm does.
func (s *Session) runMode(rec *tickRecorder, streams *kernel.Streams) bool {
	switch s.Hero.Mode {
	case entities.ModeWalk:
		return s.doWalk(rec)
	case entities.ModeAttack:
		return s.doAttack(rec, streams)
	default:
		return false
	}
}

// syncHeroTile mirrors the world slice's hero tile onto the entity when the two
// disagree. The grid holds the tile and the dPlayer cell together, so a level load
// (LoadLevel -> setHero) or a hydrate lands THERE first (LoadPlayer copies the
// save's position verbatim, loadsave.cpp:1380-1400, and RestoreHero writes the
// same tile). The walk writes both together, so this only ever picks up a load.
func (s *Session) syncHeroTile() {
	hero, _ := s.hero()

	tile := s.State.Hero()
	if tileOf(hero.Position.Tile) == tile {
		return
	}

	hero.Position.Tile = pointOf(tile)
	hero.Position.Future = pointOf(tile)
	hero.Position.Old = pointOf(tile)
	s.State.SetHeroFuture(tile)
}
