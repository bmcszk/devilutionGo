// Package vision puts the golden-pinned vision and light mechanisms into a LIVE
// session: it adapts the session grid to the boundary the reveal passes read
// (adapter.go) and wires the per-tick command that runs them (register.go).
//
// The math itself is internal/light's and stays there — this package is the
// consumer the light port was missing, never a second copy of the ray walk.
package vision

import (
	"github.com/bmcszk/devilutionGo/internal/game/kernel"
	"github.com/bmcszk/devilutionGo/internal/game/world"
	"github.com/bmcszk/devilutionGo/internal/light"
)

// MyPlayerID is the local hero's slot in a single-player session: the one entry
// in the vision list and the id the reveal announces.
const MyPlayerID = 0

// heroPlayer is the session's PlayerView: the words ProcessVisionList reads to
// decide whether a slot still reveals. The session's hero is the local player
// and stands on the active level, so the only word that can refuse a reveal is
// the level-changing flag.
type heroPlayer struct{ state *world.State }

// SessionVision is the lighting subsystem's activation seam for a hydrated
// session: the hydrate verb calls ActivateHero so the loaded hero's reveal slot
// starts on the tile the save put it (player.cpp:2510).
type SessionVision struct {
	visions *light.VisionList
}

// Register wires the lighting subsystem's per-tick command on a kernel: ONE
// KindProcessVision command runs ProcessLightList and then ProcessVisionList, in
// upstream's own order (diablo.cpp:1544-1545), for the single player's one
// vision slot.
//
// The handler emits ONE KindVisionProcessed when the lists were dirty and
// NOTHING otherwise (ADR-018 law 2: UpdateLighting/UpdateVision false means
// neither pass changed a byte). A kernel with no vision registered dispatches
// nothing, which is what keeps every landed oracle that builds its kernel by
// hand unchanged.
func Register(k *kernel.Kernel, state *world.State, visions *light.VisionList, lights *light.LightList) {
	adapter := NewGridVision(state)

	k.Register(kernel.KindProcessVision, processVisionHandler(state, adapter, visions, lights))
}

// Activate is ActivateVision (lighting.cpp:406-415): the player's vision slot
// starts at tile with radius, and a reveal is pending. The hydrate handler calls
// it when a loaded save puts the hero on its tile (InitPlayer, player.cpp:2510),
// and the level load calls it for a freshly raised hero.
func Activate(visions *light.VisionList, tile world.Tile, radius uint8) {
	visions.Activate(light.Point{X: tile.X, Y: tile.Y}, radius, MyPlayerID)
}

// ChangeXY is ChangeVisionXY (lighting.cpp:427-435): the player moved, so the
// slot's old tile keeps its reveal until the next pass clears it. DoWalk calls
// this on the animation frame the hero's TILE changes (player.cpp:427-428).
func ChangeXY(visions *light.VisionList, tile world.Tile) {
	visions.ChangeXY(MyPlayerID, light.Point{X: tile.X, Y: tile.Y})
}

// TileLit is IsTileLit for one session tile (levels/dun_tile_data.hpp:214-217).
// It is the production read the cursor probe's selection gate takes
// (cursor.cpp:88), so a caller never re-derives the flag test.
func TileLit(state *world.State, tile world.Tile) bool {
	return state.Grid().IsTileLit(tile.X, tile.Y)
}

// TileVisible is IsTileVisible for one session tile
// (levels/dun_tile_data.hpp:204-207).
func TileVisible(state *world.State, tile world.Tile) bool {
	return state.Grid().IsTileVisible(tile.X, tile.Y)
}

// NewSessionVision binds the seam to the session's vision list.
func NewSessionVision(visions *light.VisionList) *SessionVision {
	return &SessionVision{visions: visions}
}

// ActivateHero is ActivateVision for the local player (lighting.cpp:406-415).
func (v *SessionVision) ActivateHero(tile world.Tile, radius uint8) {
	Activate(v.visions, tile, radius)
}

// ID is player.getId(): the local player's slot.
func (heroPlayer) ID() int { return MyPlayerID }

// MyPlayer is `&player == MyPlayer`.
func (heroPlayer) MyPlayer() bool { return true }

// Plractive is player.plractive: the hero is in play once the session loaded it.
func (heroPlayer) Plractive() bool { return true }

// OnActiveLevel is player.isOnActiveLevel(): the hero always stands on the level
// the session has loaded.
func (heroPlayer) OnActiveLevel() bool { return true }

// LvlChanging is player._pLvlChanging. MyPlayer keeps its vision while a level
// loads (lighting.cpp:453), so this word never refuses the local hero's reveal;
// it is reported honestly for the pass that reads it.
func (heroPlayer) LvlChanging() bool { return false }

// FriendlyMode is player.friendlyMode, the automap bit a PEER's reveal sets. The
// local hero's own reveal is MAP_EXP_SELF, which ignores it.
func (heroPlayer) FriendlyMode() bool { return false }

// processVisionHandler is the per-tick pass. The order inside it is upstream's
// and is load-bearing: ProcessLightList draws the cones into dLight, then
// ProcessVisionList clears the stale reveal and casts the rays, so a reveal sees
// the light the same tick drew.
func processVisionHandler(
	state *world.State, adapter *GridVision, visions *light.VisionList, lights *light.LightList,
) kernel.Handler {
	return func(_ kernel.Command, _ *kernel.Streams) []kernel.Event {
		dirty := lights.Pending() || visions.Pending()

		lights.ProcessLightList(state.Lights().Lighter(solidAt(state)))
		visions.ProcessVisionList(players(state), adapter.Boundary())

		if !dirty {
			return nil
		}

		return []kernel.Event{revealEvent(visions)}
	}
}

// revealEvent is the one event a dirty pass emits: the tile the slot was
// revealed around, packed as Y*SizeX+X, and the radius it used.
func revealEvent(visions *light.VisionList) kernel.Event {
	slot := visions.Slots[MyPlayerID]

	return kernel.Event{
		Kind: kernel.KindVisionProcessed,
		A:    int32(slot.Position.Tile.Y*world.SizeX + slot.Position.Tile.X),
		B:    int32(slot.Radius),
	}
}

// players is the vision pass's player list: the single player's ONE entry, read
// from the session. Upstream walks the Players array; a single-player session
// holds one hero, so the list is one view and its order is fixed.
func players(state *world.State) []light.PlayerView {
	return []light.PlayerView{heroPlayer{state: state}}
}

// solidAt is TileHasAny(tile, TileProperties::Solid), the light pool's
// "monster hidden in a wall" skip (lighting.cpp:392).
func solidAt(state *world.State) func(light.Point) bool {
	return func(position light.Point) bool {
		return state.Grid().TileHasAny(position.X, position.Y, world.TileSolid)
	}
}
