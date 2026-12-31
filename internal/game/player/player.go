// Package player ports the hero's DESTINATION state machine: the click that
// arms a destination (MakePlrPath + DestAction), the walk path that steps one
// tile per animation (CheckNewPath -> StartWalk -> DoWalk) and the action frames
// that fire a blow or a pickup (StartAttack -> DoAttack, ACTION_PICKUPAITEM).
//
// It exists because upstream hero actions are ASYNCHRONOUS: a click sets a
// DESTINATION and the per-tick player pass executes it, so CMD_ATTACKID and
// ACTION_PICKUP are not instant (player.cpp:779-857, :1070-1300, :3114-3130).
// The verbs live here rather than in the world slice because they write the hero
// entity's animation and mode, and they are separate from the monster registry
// because a blow is resolved by the content pack's formula, injected here
// (ADR-022).
//
// Layer law (binding): this package imports internal/game only. The class row,
// the damage formula and the inventory reach it through the seams below.
package player

import (
	"github.com/bmcszk/devilutionGo/internal/game/entities"
	"github.com/bmcszk/devilutionGo/internal/game/kernel"
	"github.com/bmcszk/devilutionGo/internal/game/world"
)

// Walkpath step words (player.h:47-60). They are NOT the Direction ordinals:
// upstream encodes a path step with its own WALK_* numbering and maps it to a
// Direction in CheckNewPath (player.cpp:1160-1186).
const (
	// WalkNE is WALK_NE.
	WalkNE int8 = 1
	// WalkNW is WALK_NW.
	WalkNW int8 = 2
	// WalkSE is WALK_SE.
	WalkSE int8 = 3
	// WalkSW is WALK_SW.
	WalkSW int8 = 4
	// WalkN is WALK_N.
	WalkN int8 = 5
	// WalkE is WALK_E.
	WalkE int8 = 6
	// WalkS is WALK_S.
	WalkS int8 = 7
	// WalkW is WALK_W.
	WalkW int8 = 8
	// WalkNone is WALK_NONE: the empty tail of the path array.
	WalkNone int8 = -1
)

// Direction ordinals (engine/direction.hpp:10-20): South is 0, NoDirection 8.
// They are exported because a caller names a facing and the walk table is
// indexed by it (WalkSettings, player.cpp:92-103).
const (
	DirSouth uint8 = iota
	DirSouthWest
	DirWest
	DirNorthWest
	DirNorth
	DirNorthEast
	DirEast
	DirSouthEast
	DirNoDirection
)

// Destination rows: ACTION_OPERATE executes; residuals are spells, DISARM, OPERATETK traps and rteleport.
const (
	// ActionNone is ACTION_NONE: no destination is armed.
	ActionNone int8 = -1
	// ActionOperate is ACTION_OPERATE: operate the object named by destParam1.
	ActionOperate int8 = 13
	// ActionPickupItem is ACTION_PICKUPITEM: put the item in hand
	// (player.cpp:1274-1283).
	ActionPickupItem int8 = 15
	// ActionPickupAItem is ACTION_PICKUPAITEM: put the item in the inventory
	// (player.cpp:1284-1293).
	ActionPickupAItem int8 = 16
	// ActionAttackMon is ACTION_ATTACKMON: melee a monster id
	// (player.cpp:1081-1086, :1194-1206).
	ActionAttackMon int8 = 20
)

// Player graphic ordinals (player.h:84-96): the frame-count rows SetPlrAnims
// writes and getAnimationFramesAndTicksPerFrame reads.
const (
	graphicStand uint8 = iota
	graphicWalk
	graphicAttack
	graphicHit
	graphicLightning
	graphicFire
	graphicMagic
	graphicDeath
	graphicBlock
)

// Player weapon graphics (player.h:98-110) — the low nibble of _pgfxnum.
const (
	// WeaponUnarmed is PlayerWeaponGraphic::Unarmed.
	WeaponUnarmed uint8 = iota
	// WeaponUnarmedShield is PlayerWeaponGraphic::UnarmedShield.
	WeaponUnarmedShield
	// WeaponSword is PlayerWeaponGraphic::Sword.
	WeaponSword
	// WeaponSwordShield is PlayerWeaponGraphic::SwordShield.
	WeaponSwordShield
	// WeaponBow is PlayerWeaponGraphic::Bow.
	WeaponBow
	// WeaponAxe is PlayerWeaponGraphic::Axe.
	WeaponAxe
	// WeaponMace is PlayerWeaponGraphic::Mace.
	WeaponMace
	// WeaponMaceShield is PlayerWeaponGraphic::MaceShield.
	WeaponMaceShield
	// WeaponStaff is PlayerWeaponGraphic::Staff.
	WeaponStaff
)

// AnimRow is one class's PlayerAnimData row (tables/playerdat.h): every frame
// count SetPlrAnims copies onto the entity, named after the upstream member.
type AnimRow struct {
	// IdleFrames and WalkingFrames are the dungeon stand/walk counts.
	IdleFrames, WalkingFrames int
	// TownIdleFrames and TownWalkingFrames are their town siblings
	// (player.cpp:2220-2224).
	TownIdleFrames, TownWalkingFrames int
	// RecoveryFrames, BlockingFrames and DeathFrames are the hit, block and
	// death counts.
	RecoveryFrames, BlockingFrames, DeathFrames int
	// CastingFrames and CastingActionFrame are the spell animation words.
	CastingFrames, CastingActionFrame int
	// The per-weapon attack rows: frames and the action frame the blow lands
	// on.
	UnarmedFrames, UnarmedActionFrame             int
	UnarmedShieldFrames, UnarmedShieldActionFrame int
	SwordFrames, SwordActionFrame                 int
	SwordShieldFrames, SwordShieldActionFrame     int
	BowFrames, BowActionFrame                     int
	AxeFrames, AxeActionFrame                     int
	MaceFrames, MaceActionFrame                   int
	MaceShieldFrames, MaceShieldActionFrame       int
	StaffFrames, StaffActionFrame                 int
}

// tickRecorder collects one pass's events, so a verb can announce the stance it
// changed without knowing the pass's tick (ADR-018 laws 1 and 2).
type tickRecorder struct {
	events []kernel.Event
}

// AnimSource serves the class's PlayerAnimData row: the seam the diablo layer's
// class table fills, so this package owns no content data (ADR-022).
type AnimSource interface {
	// AnimRow returns the row for a class ordinal; ok=false when the class has
	// no row.
	AnimRow(class int) (AnimRow, bool)
}

// Targets is the monster surface the destination machine reads: where a monster
// stands (its FUTURE tile — the path target, the CheckNewPath read) and whether
// it still has life.
type Targets interface {
	// MonsterAt returns the monster's future tile and whether it still has
	// life; ok=false when the id names no monster.
	MonsterAt(id int) (tile world.Tile, alive, ok bool)
}

// BlowResolver resolves one hero blow on a monster id at the action frame — the
// damage half of DoAttack (player.cpp:820-824 PlrHitMonst). It is the content
// pack's formula, injected so this package owns no combat math (ADR-022).
type BlowResolver func(streams *kernel.Streams, id int) []kernel.Event

// BlowOutcome resolves a blow and reports whether it landed.
type BlowOutcome func(streams *kernel.Streams, id int) (events []kernel.Event, hit bool)

// DamageWeaponFunc reports true when the wear broke a weapon.
type DamageWeaponFunc func(streams *kernel.Streams) bool

// AutoPickupFunc is the on-arrival neighbour collect hook qol/autopickup.cpp runs.
type AutoPickupFunc func(tile world.Tile) (kernel.Event, bool)

// PickupSink is the floor-and-inventory half of ACTION_PICKUPAITEM:
// InvGetItem's placeItem+add (inv.cpp:1685-1700). It reports where the item lies
// (the destination's reach test reads it) and whether it landed.
type PickupSink interface {
	// ItemTile reports where the floor item at index lies; ok=false when the
	// index names no live floor item.
	ItemTile(index int) (tile world.Tile, ok bool)
	// Take moves the floor item at index into the hero's inventory.
	Take(index int) bool
}

// Session is the live hero the verbs write: the world slice the grid lives in,
// the entity the destination and animation words live on, and the seams every
// content decision arrives through.
type Session struct {
	// State is the world slice: the grid, the hero tile and the occupancy.
	State *world.State
	// Hero is the hero entity: walkpath, destAction, mode, animInfo, pdir.
	Hero *entities.Player
	// Town reports leveltype == DTYPE_TOWN: the walk animation's skipped-frame
	// count and the vision/light branch on it (player.cpp:139-148, :425-435).
	Town bool
	// Anims serves the class row SetPlrAnims copies.
	Anims AnimSource
	// Targets serves the monsters ACTION_ATTACKMON paths to.
	Targets Targets
	// Blow resolves a blow at the action frame; nil resolves none.
	Blow BlowResolver
	// BlowOutcome resolves a blow and reports its hit; nil uses Blow.
	BlowOutcome BlowOutcome
	// DamageWeapon wears equipment on a landed blow; nil skips wear.
	DamageWeapon DamageWeaponFunc
	// Pickup is the inventory half of the pickup row; nil picks nothing up.
	Pickup PickupSink
	// AutoPickup is the on-arrival neighbour collect hook; nil collects nothing.
	AutoPickup AutoPickupFunc
	// MoveVision is ChangeVisionXY (lighting.cpp:427-435), called when a walk
	// step moves the hero's tile (player.cpp:427-428). nil skips the reveal
	// move, which is what a session with no vision subsystem does.
	MoveVision func(tile world.Tile)
	// Operate is the object interaction seam; nil refuses operate clicks.
	Operate OperateView
}

// OperateView is the object surface the operate click and destination read.
type OperateView interface {
	FindObject(tile world.Tile) (id int, ok bool)
	ObjectPosition(id int) (world.Tile, bool)
	ObjectSolid(id int) bool
	ObjectDoor(id int) bool
	ObjectBreakable(id int) bool
	AdjacentToObject(hero world.Tile, id int) bool
	OperateObject(id int, streams *kernel.Streams) []kernel.Event
}

// Options are the seams a session is built with: every content decision the
// destination machine cannot make itself arrives here (ADR-022).
type Options struct {
	// Town reports leveltype == DTYPE_TOWN.
	Town bool
	// Anims serves the class row SetPlrAnims copies.
	Anims AnimSource
	// Targets serves the monsters a destination paths to.
	Targets Targets
	// Blow resolves a blow at the action frame.
	Blow BlowResolver
	// BlowOutcome resolves a blow and reports its hit; nil uses Blow.
	BlowOutcome BlowOutcome
	// DamageWeapon wears equipment on a landed blow; nil skips wear.
	DamageWeapon DamageWeaponFunc
	// Pickup is the inventory half of the pickup row.
	Pickup PickupSink
	// AutoPickup is the on-arrival neighbour collect hook.
	AutoPickup AutoPickupFunc
	// MoveVision is ChangeVisionXY.
	MoveVision func(tile world.Tile)
	// Operate is the object interaction seam; nil refuses operate clicks.
	Operate OperateView
}

// New binds a live hero session: InitPlayer's path clearing (player.cpp:2503
// memsets the walkpath to WALK_NONE, which a zero-valued Go array does not), so
// a hero that has never been given a destination stands.
func New(state *world.State, hero *entities.Player, opts Options) *Session {
	s := &Session{
		State: state, Hero: hero, Town: opts.Town, Anims: opts.Anims,
		Targets: opts.Targets, Blow: opts.Blow, BlowOutcome: opts.BlowOutcome,
		DamageWeapon: opts.DamageWeapon, Pickup: opts.Pickup, AutoPickup: opts.AutoPickup,
		MoveVision: opts.MoveVision, Operate: opts.Operate,
	}

	if hero != nil {
		// InitPlayer's initial state (player.cpp:2500-2508): no path and no
		// armed destination. A zero-valued Go entity would spell both as 0,
		// which is a real WALK_NE step and a real action row.
		s.clearPath()
		hero.DestAction = ActionNone

		// The world slice is the tile authority: it holds the grid and the
		// dPlayer cell together, so the entity's position words start from where
		// the session put the hero (a pack raise or a level load).
		tile := state.Hero()
		hero.Position.Tile = pointOf(tile)
		hero.Position.Future = pointOf(tile)
		hero.Position.Old = pointOf(tile)
		state.SetHeroFuture(tile)
	}

	return s
}

// hero returns the entity every verb writes. A session with no entity has no
// hero to move, so the handlers report nothing (law 2).
func (s *Session) hero() (*entities.Player, bool) { return s.Hero, s.Hero != nil }

// note appends one event.
func (r *tickRecorder) note(kind kernel.Kind, a, b, c int32) {
	r.events = append(r.events, kernel.Event{Kind: kind, A: a, B: b, C: c})
}

// modeChanged announces one stance transition: the destination machine's own
// observable, which the trace records (ADR-018 law 2).
func (r *tickRecorder) modeChanged(mode entities.Mode) {
	r.note(kernel.KindPlayerModeChanged, int32(mode), 0, 0)
}
