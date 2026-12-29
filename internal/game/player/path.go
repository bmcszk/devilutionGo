package player

import (
	"github.com/bmcszk/devilutionGo/internal/engine"
	"github.com/bmcszk/devilutionGo/internal/engine/animation"
	"github.com/bmcszk/devilutionGo/internal/game/entities"
	"github.com/bmcszk/devilutionGo/internal/game/kernel"
	"github.com/bmcszk/devilutionGo/internal/game/world"
)

// Walk animation skipped frames (player.cpp:139-148): a dungeon walk starts at
// frame -2, a chained one (the mode function already ran this tick) at -1, and a
// town run starts at +2/+3.
const (
	walkSkipDungeon int8 = -2
	walkSkipChained int8 = 1 // added to walkSkipDungeon when pmWillBeCalled
	walkSkipTown    int8 = 2
)

// walkModeMode is the PM_WALK_* trio collapsed onto ModeWalk: the entity keeps
// one walk mode and the direction word carries the stance (the same collapse
// internal/diablo/controls already ports, movement.go:196-198).
const walkModeMode = entities.ModeWalk

// The endspace argument, NAMED because it is not a control flag but the two
// upstream call shapes (MakePlrPath's own bool, player.cpp:3114).
const (
	// pathEndsOnTarget keeps every step FindPath returned (`endspace = true`).
	pathEndsOnTarget = true
	// pathStopsShort drops the last step (`endspace = false`, an attack or
	// pickup approach, player.cpp:3126-3128).
	pathStopsShort = false
)

// walkToDirection maps a walkpath step onto its Direction ordinal
// (player.cpp:1160-1186: WALK_N -> Direction::North, WALK_NE -> NorthEast, ...).
var walkToDirection = [9]uint8{
	0,            // unused: WALK_NONE is -1
	DirNorthEast, // WALK_NE
	DirNorthWest, // WALK_NW
	DirSouthEast, // WALK_SE
	DirSouthWest, // WALK_SW
	DirNorth,     // WALK_N
	DirEast,      // WALK_E
	DirSouth,     // WALK_S
	DirWest,      // WALK_W
}

// MakePlrPath is MakePlrPath(player, target, endspace=true) (player.cpp:3114-3130):
// the whole path ends ON the target.
func (s *Session) MakePlrPath(target world.Tile) int {
	return s.makePlrPath(target, pathEndsOnTarget)
}

// MakePlrPathApproach is MakePlrPath(player, target, endspace=false): the last
// step is dropped, so an attack approach stops one tile short of the target
// (player.cpp:3126-3128).
func (s *Session) MakePlrPathApproach(target world.Tile) int {
	return s.makePlrPath(target, pathStopsShort)
}

// makePlrPath is MakePlrPath's body: a same-tile target writes nothing at all —
// it does not even clear a path already queued (player.cpp:3116-3118) — and a
// target no path reaches leaves the walkpath as it was (player.cpp:3121-3123).
// It reports how many steps the path holds, zero when nothing was written.
//
//nolint:revive // makePlrPath is MakePlrPath's own body (case-distinct by the house naming rule).
func (s *Session) makePlrPath(target world.Tile, endspace bool) int {
	hero, ok := s.hero()
	if !ok {
		return 0
	}

	if hero.Position.Future == pointOf(target) {
		return 0
	}

	path := engine.FindPath(s.canStep, s.posOk, hero.Position.Future, pointOf(target), hero.Walkpath[:])
	if path == 0 {
		return 0
	}

	if !endspace {
		path--
	}

	hero.Walkpath[path] = WalkNone

	return path
}

// canStep is FindPath's step predicate over the session grid.
func (s *Session) canStep(from, to engine.Point) bool {
	return s.State.CanStep(tileOf(from), tileOf(to))
}

// posOk is FindPath's standing predicate: PosOkPlayer over the session grid.
func (s *Session) posOk(point engine.Point) bool { return s.State.PosOkPlayer(tileOf(point)) }

// PlrDirOK is PlrDirOK (player.cpp:107-124): the future tile must be inside the
// dungeon and free, and the two sideways facings also test the tile the sprite
// would overlap.
func (s *Session) PlrDirOK(dir uint8) bool {
	hero, ok := s.hero()
	if !ok {
		return false
	}

	deltaX, deltaY := directionDelta(dir)
	future := engine.Point{X: hero.Position.Tile.X + deltaX, Y: hero.Position.Tile.Y + deltaY}

	if future.X < 0 || !s.State.PosOkPlayer(tileOf(future)) {
		return false
	}

	// IsTileSolid(position + Direction::SouthEast) for East and
	// (position + Direction::SouthWest) for West (player.cpp:113-121).
	overlap := DirEast
	if dir == DirWest {
		overlap = DirSouthWest
	}

	if dir == DirEast || dir == DirWest {
		overlapX, overlapY := directionDelta(overlap)

		return !s.State.Grid().IsTileSolid(hero.Position.Tile.X+overlapX, hero.Position.Tile.Y+overlapY)
	}

	return true
}

// HandleWalkMode is HandleWalkMode (player.cpp:126-148): it records the old
// tile, refuses a direction the map does not allow and otherwise writes the
// facing, the future tile and the walk stance. It reports the events it caused
// (law 2: a refused direction announces nothing).
func (s *Session) HandleWalkMode(dir uint8) []kernel.Event {
	rec := &tickRecorder{}
	s.handleWalkMode(rec, dir)

	return rec.events
}

// handleWalkMode is HandleWalkMode's body over a recorder: the refused direction
// returns before any write, so a blocked step changes nothing.
//
//nolint:revive // handleWalkMode is HandleWalkMode's own body (case-distinct by the house naming rule).
func (s *Session) handleWalkMode(rec *tickRecorder, dir uint8) {
	hero, _ := s.hero()
	s.setPlayerOld()

	if !s.PlrDirOK(dir) {
		return
	}

	hero.Direction = dir

	deltaX, deltaY := directionDelta(dir)
	hero.Position.Future = engine.Point{X: hero.Position.Tile.X + deltaX, Y: hero.Position.Tile.Y + deltaY}
	s.State.SetHeroFuture(world.Tile{X: hero.Position.Future.X, Y: hero.Position.Future.Y})

	// WalkInDirection (player.cpp:87-91) writes position.temp; the dPlayer write
	// it also performs for the future tile is a deviation here — the session's
	// grid keeps dPlayer on the tile the hero actually stands on (setHero), so a
	// claimed future cell would be a second truth for the same array.
	hero.Position.Temp = hero.Position.Future

	hero.TempDirection = dir
	hero.Mode = walkModeMode

	s.moveVision()

	if rec != nil {
		rec.modeChanged(walkModeMode)
	}
}

// startWalkFor starts the walk for one path step, with the caller's
// pmWillBeCalled (StartWalk, player.cpp:155-165).
func (s *Session) startWalkFor(rec *tickRecorder, dir uint8, pmWillBeCalled bool) {
	s.startWalk(rec, dir, s.walkSkippedFrames(pmWillBeCalled))
}

// startWalk is StartWalk's body with the resolved skipped-frame count.
func (s *Session) startWalk(rec *tickRecorder, dir uint8, skipped int8) {
	s.newPlrAnim(graphicWalk, animation.FlagProcessAnimationPending, int(skipped), 0)
	s.handleWalkMode(rec, dir)
}

// walkSkippedFrames is StartWalkAnimation's skippedFrames
// (player.cpp:139-148): -2 in a dungeon, -1 when the caller's own tick already
// ran, and the town run's +2/+3.
//
//nolint:revive // pmWillBeCalled is StartWalkAnimation's parameter (player.cpp:141).
func (s *Session) walkSkippedFrames(pmWillBeCalled bool) int8 {
	skipped := walkSkipDungeon
	if s.Town {
		skipped = walkSkipTown
	}

	if pmWillBeCalled {
		skipped += walkSkipChained
	}

	return skipped
}

// CheckNewPath is CheckNewPath (player.cpp:1070-1300): the pass's per-tick
// decision. A queued walkpath shifts one step and starts that walk; with no path
// left, the armed destination either converts into the action it names or stays
// armed for a later tick.
//
// The destination rows this slice does not execute are skipped exactly where
// upstream reads them: spells, talk, DISARM and OPERATETK are recorded
// deviations (their beans own them); ATTACKMON/OPERATE/PICKUP* are the executed rows.
func (s *Session) checkNewPath(rec *tickRecorder, streams *kernel.Streams, pmWillBeCalled bool) {
	hero, ok := s.hero()
	if !ok {
		return
	}

	if s.retargetAttack(hero) {
		return
	}

	if hero.Walkpath[0] != WalkNone {
		s.stepAlongPath(rec, pmWillBeCalled)

		return
	}

	if hero.DestAction == ActionNone {
		return
	}

	if hero.Mode == entities.ModeStand {
		s.runDestination(rec, streams, pmWillBeCalled)

		return
	}

	if hero.Mode == entities.ModeAttack && hero.AnimInfo.CurrentFrame >= hero.AFNum {
		s.chainDestination(rec, pmWillBeCalled)
	}
}

// chainDestination runs the PM_ATTACK destination tail for chained actions.
func (s *Session) chainDestination(rec *tickRecorder, pmWillBeCalled bool) {
	hero, ok := s.hero()
	if !ok {
		return
	}

	switch hero.DestAction {
	case ActionAttackMon:
		s.chainAttackMon(rec, hero, pmWillBeCalled)
	case ActionOperate:
		s.chainOperate(rec, hero, pmWillBeCalled)
	default:
	}
}

func (s *Session) chainAttackMon(rec *tickRecorder, hero *entities.Player, pmWillBeCalled bool) {
	if s.Targets == nil {
		hero.DestAction = ActionNone
		return
	}

	target, alive, ok := s.Targets.MonsterAt(hero.DestParam1)
	if ok && alive && absInt(hero.Position.Tile.X-target.X) <= 1 && absInt(hero.Position.Tile.Y-target.Y) <= 1 {
		s.startAttack(rec, directionOf(tileOf(hero.Position.Future), target), pmWillBeCalled)
	}

	hero.DestAction = ActionNone
}

func (s *Session) chainOperate(rec *tickRecorder, hero *entities.Player, pmWillBeCalled bool) {
	if s.Operate == nil {
		return
	}

	id := hero.DestParam1
	if !s.Operate.AdjacentToObject(tileOf(hero.Position.Tile), id) || !s.Operate.ObjectBreakable(id) {
		return
	}

	pos, ok := s.Operate.ObjectPosition(id)
	if !ok {
		return
	}

	s.startAttack(rec, directionOf(tileOf(hero.Position.Tile), pos), pmWillBeCalled)
}

// retargetAttack stops the hero on a dead target and rebuilds the path to a live target's future tile.
func (s *Session) retargetAttack(hero *entities.Player) bool {
	if hero.DestAction != ActionAttackMon || s.Targets == nil {
		return false
	}

	target, alive, ok := s.Targets.MonsterAt(hero.DestParam1)
	if !ok || !alive {
		s.clearPath()
		hero.DestAction = ActionNone

		return true
	}

	if hero.Position.Future != pointOf(target) {
		s.makePlrPath(target, pathStopsShort)
	}

	return false
}

// stepAlongPath is CheckNewPath's walkpath branch (player.cpp:1118-1188): the
// attack approach converts into a blow when both deltas drop below 2, then the
// head of the path starts a walk and the array shifts left.
//
//nolint:revive // pmWillBeCalled is CheckNewPath's parameter (player.cpp:1070), not a flag.
func (s *Session) stepAlongPath(rec *tickRecorder, pmWillBeCalled bool) {
	hero, _ := s.hero()

	if hero.Mode != entities.ModeStand {
		return
	}

	if s.approachConverted(rec, pmWillBeCalled) {
		return
	}

	dir := walkToDirection[hero.Walkpath[0]]
	s.startWalkFor(rec, dir, pmWillBeCalled)

	// The path shifts one step left and its tail is refilled with WALK_NONE
	// (player.cpp:1170-1176).
	copy(hero.Walkpath[:], hero.Walkpath[1:])
	hero.Walkpath[entities.MaxPathLengthPlayer-1] = WalkNone

	// A walk the map refused leaves the hero standing with the destination
	// dropped (player.cpp:1178-1181).
	if hero.Mode == entities.ModeStand {
		s.startStand(rec, hero.Direction)
		hero.DestAction = ActionNone
	}
}

// approachConverted is the attack-approach branch of CheckNewPath
// (player.cpp:1121-1128): with a monster destination and both deltas below 2,
// the path is cleared and the blow starts. It reports whether it acted.
func (s *Session) approachConverted(rec *tickRecorder, pmWillBeCalled bool) bool {
	hero, _ := s.hero()

	if hero.DestAction != ActionAttackMon || s.Targets == nil {
		return false
	}

	target, alive, ok := s.Targets.MonsterAt(hero.DestParam1)
	if !ok || !alive {
		return false
	}

	deltaX := absInt(hero.Position.Future.X - target.X)
	deltaY := absInt(hero.Position.Future.Y - target.Y)
	if deltaX >= 2 || deltaY >= 2 {
		return false
	}

	dir := directionOf(tileOf(hero.Position.Future), target)

	// The attack 1:1 clears the path and strikes; the talkMsg arm
	// (player.cpp:1127-1131) needs monster speech, which the shareware L1 tape
	// never reaches (recorded deviation, home: the quests bean).
	s.clearPath()
	s.startAttack(rec, dir, pmWillBeCalled)
	hero.DestAction = ActionNone

	return true
}

// runDestination is CheckNewPath's no-path branch (player.cpp:1190-1306): the
// standing hero executes the armed destination if it is in reach, and the
// PM_STAND tail then fixes the location and CLEARS the destination — upstream
// runs `FixPlayerLocation(player, player._pdir); player.destAction = ACTION_NONE;`
// after the switch for EVERY row, hit or not (player.cpp:1304-1306). One click is
// therefore one swing (or one request); a repeat is a new click.
func (s *Session) runDestination(rec *tickRecorder, streams *kernel.Streams, pmWillBeCalled bool) {
	_ = streams

	hero, ok := s.hero()
	if !ok {
		return
	}

	switch hero.DestAction {
	case ActionAttackMon:
		s.destinationAttackMon(rec, pmWillBeCalled)
	case ActionOperate:
		s.destinationOperate(rec, streams, pmWillBeCalled)
	case ActionPickupItem, ActionPickupAItem:
		s.destinationPickup(rec)
	default:
		// Objects execute; spells, talk, DISARM and OPERATETK are residuals; the tail still clears every row.
	}

	s.fixPlayerLocation(hero.Direction)
	hero.DestAction = ActionNone
}

// destinationAttackMon is ACTION_ATTACKMON's standing branch
// (player.cpp:1194-1206): both deltas within one tile start the blow, facing the
// monster's future tile from the hero's home tile.
func (s *Session) destinationAttackMon(rec *tickRecorder, pmWillBeCalled bool) {
	hero, _ := s.hero()

	if s.Targets == nil {
		return
	}

	target, alive, ok := s.Targets.MonsterAt(hero.DestParam1)
	if !ok || !alive {
		return
	}

	deltaX := absInt(hero.Position.Tile.X - target.X)
	deltaY := absInt(hero.Position.Tile.Y - target.Y)
	if deltaX > 1 || deltaY > 1 {
		return
	}

	dir := directionOf(tileOf(hero.Position.Future), target)
	s.startAttack(rec, dir, pmWillBeCalled)
}

// destinationOperate is ACTION_OPERATE's standing branch.
func (s *Session) destinationOperate(rec *tickRecorder, streams *kernel.Streams, pmWillBeCalled bool) {
	hero, _ := s.hero()
	if s.Operate == nil {
		return
	}
	id := hero.DestParam1
	if !s.Operate.AdjacentToObject(tileOf(hero.Position.Tile), id) {
		return
	}
	pos, ok := s.Operate.ObjectPosition(id)
	if !ok {
		return
	}
	if s.Operate.ObjectBreakable(id) {
		s.startAttack(rec, directionOf(tileOf(hero.Position.Tile), pos), pmWillBeCalled)
		return
	}
	rec.events = append(rec.events, s.Operate.OperateObject(id, streams)...)
}

// destinationPickup is ACTION_PICKUPITEM/ACTION_PICKUPAITEM's standing branch
// (player.cpp:1274-1293): an item within one tile is picked up. Upstream sends
// the request and guards it with _iRequest (a second request while the first is
// in flight changes nothing); the local session takes the item directly, and the
// guard is the sink's own refusal. The row itself clears nothing: the PM_STAND
// tail does (runDestination), so a refused request leaves the hero standing with
// no destination, exactly as upstream.
func (s *Session) destinationPickup(rec *tickRecorder) {
	hero, _ := s.hero()

	if s.Pickup == nil || !s.itemInReach() {
		return
	}

	if !s.Pickup.Take(hero.DestParam1) {
		return
	}

	if rec != nil {
		rec.note(kernel.KindItemPickedUp, int32(hero.DestParam1), 0, 0)
	}
}

// itemInReach reports whether the floor item the destination names lies within
// one tile of the hero (player.cpp:1277-1278, :1287-1288).
func (s *Session) itemInReach() bool {
	hero, _ := s.hero()

	tile, ok := s.Pickup.ItemTile(hero.DestParam1)
	if !ok {
		return false
	}

	return absInt(hero.Position.Tile.X-tile.X) <= 1 && absInt(hero.Position.Tile.Y-tile.Y) <= 1
}

// clearPath is ClrPlrPath (player.cpp:3074-3078).
func (s *Session) clearPath() {
	for i := range s.Hero.Walkpath {
		s.Hero.Walkpath[i] = WalkNone
	}
}

// directionOf is GetDirection (engine/direction.cpp): the facing that points
// from one tile at another.
func directionOf(from, to world.Tile) uint8 {
	deltaX := to.X - from.X
	deltaY := to.Y - from.Y

	for dir := range uint8(8) {
		dirX, dirY := directionDelta(dir)
		if dirX == deltaX && dirY == deltaY {
			return dir
		}
	}

	// GetDirection's `assert(dir != Direction::NoDirection)` grid is unreachable
	// for the eight compass sectors, so a delta outside them (a distant target)
	// keeps the hero facing South (recorded deviation: upstream aborts).
	return DirSouth
}

// directionDelta mirrors DisplacementOf::fromDirection
// (engine/displacement.hpp:247-275), in the Direction ordinal order.
func directionDelta(dir uint8) (deltaX, deltaY int) {
	switch dir {
	case DirSouth:
		return 1, 1
	case DirSouthWest:
		return 0, 1
	case DirWest:
		return -1, 1
	case DirNorthWest:
		return -1, 0
	case DirNorth:
		return -1, -1
	case DirNorthEast:
		return 0, -1
	case DirEast:
		return 1, -1
	case DirSouthEast:
		return 1, 0
	default:
		return 0, 0
	}
}

// pointOf converts a world tile onto the engine's point type.
func pointOf(tile world.Tile) engine.Point { return engine.Point{X: tile.X, Y: tile.Y} }

// tileOf converts an engine point onto the world's tile type.
func tileOf(point engine.Point) world.Tile { return world.Tile{X: point.X, Y: point.Y} }

// absInt is std::abs for the tile arithmetic.
func absInt(value int) int {
	if value < 0 {
		return -value
	}

	return value
}
