package ai

import (
	"github.com/bmcszk/devilutionGo/internal/engine"
	"github.com/bmcszk/devilutionGo/internal/game/entities"
	"github.com/bmcszk/devilutionGo/internal/game/kernel"
	"github.com/bmcszk/devilutionGo/internal/game/world"
)

// Mode ordinals, in upstream's MonsterMode declaration order (monster.h:77-99).
// They are content-neutral: the Diablo adapter maps its own ordinals onto these,
// and a second ARPG maps its own.
const (
	ModeStand uint8 = iota
	// ModeMoveNorthwards, ModeMoveSouthwards and ModeMoveSideways split the
	// eight directions into the three walking stances upstream distinguishes
	// (MonsterMode::MoveNorthwards = N/NW/NE, MoveSideways = W/E,
	// MoveSouthwards = S/SW/SE).
	ModeMoveNorthwards
	ModeMoveSouthwards
	ModeMoveSideways
	ModeMeleeAttack
	ModeHitRecovery
	ModeDeath
	ModeSpecialMeleeAttack
	ModeFadeIn
	ModeFadeOut
	ModeRangedAttack
	ModeSpecialStand
	ModeSpecialRangedAttack
	ModeDelay
	ModeCharge
	ModePetrified
	ModeHeal
	ModeTalk
)

// ModeCount is how many Mode ordinals exist (MonsterMode's 18 members,
// monster.h:77-99). It is exported so a stance-coverage test can assert the whole
// space rather than a list.
const ModeCount = 18

// modeCount is the same count for the internal tables.
const modeCount = ModeCount

// LeaderRelation ordinals (monster.h:145-158): whether a monster belongs to a
// pack and whether it is still with it.
const (
	LeaderNone uint8 = iota
	LeaderLeashed
	LeaderSeparated
)

// NoLeader is the sentinel a monster with no pack leader carries (Monster::NoLeader,
// monster.h:294: uint8 -1).
const NoLeader uint8 = 255

// Graphic ordinals, in upstream's MonsterGraphic declaration order
// (monster.h:113-120). A type's Animation table is indexed by these.
const (
	GraphicStand uint8 = iota
	GraphicWalk
	GraphicAttack
	GraphicGotHit
	GraphicDeath
	GraphicSpecial
)

// Goal ordinals mirroring upstream's MonsterGoal (monster.h:121-134). A content
// pack's goal values travel through the entity as raw bytes; the pack names them
// for its own readers, and these are the two the generic driver's helpers write.
const (
	GoalNone uint8 = iota
	GoalNormal
	GoalRetreat
	GoalHealing
	GoalMove
	GoalAttack
	GoalInquiring
	GoalShout
	GoalGolem
)

// Direction ordinals (engine/direction.hpp:11-21): eight compass directions plus
// NoDirection.
const (
	DirSouth int8 = iota
	DirSouthWest
	DirWest
	DirNorthWest
	DirNorth
	DirNorthEast
	DirEast
	DirSouthEast
	DirNone
)

// directionCount is the size of the eight-direction compass: every direction roll
// is GenerateRnd(8) (monster.cpp:304, :323, :341).
const directionCount = 8

// Monster flag bits the kernel reads, in upstream's monster_flag order
// (monster.h:42-57). They are the generic mechanism's own words: the Diablo pack's
// ability-flag packing writes them, and a second ARPG maps its own flags onto the
// same bits.
const (
	// FlagLockAnimation is MFLAG_LOCK_ANIMATION (monster.h:45): the animation does
	// not advance this tick.
	FlagLockAnimation = 1 << 1
	// FlagTargetsMonster is MFLAG_TARGETS_MONSTER (monster.h:47): the enemy word
	// indexes the MONSTER list rather than the player list.
	FlagTargetsMonster = 1 << 4
	// FlagGolem is MFLAG_GOLEM (monster.h:48): a player's summoned minion.
	FlagGolem = 1 << 5
	// FlagNoEnemy is MFLAG_NO_ENEMY (monster.h:53): the last enemy search found
	// nothing, so the attack path resolves nothing.
	FlagNoEnemy = 1 << 10
	// FlagBerserk is MFLAG_BERSERK (monster.h:54): the monster attacks monsters
	// too, which is what reaches UpdateEnemy's monster branch at close range.
	FlagBerserk = 1 << 11
)

// maxInt16 is std::numeric_limits<int16_t>::max(), the cap MonsterIdle puts on
// its standing counter (monster.cpp:1077-1079).
const maxInt16 = 32767

// Point is a tile coordinate in the engine's own point type, so the kernel shares
// one representation with the entity.
type Point = engine.Point

// Target is one candidate the enemy search weighs: a target's tile, the position
// its own movement will leave it on, and whether it is a monster (upstream keeps
// players and monsters in two lists and marks the chosen one with
// MFLAG_TARGETS_MONSTER, monster.cpp:726-728).
type Target struct {
	// ID is the target's index in its own list (a player id or a monster id).
	ID int
	// Tile is where the target stands now.
	Tile Point
	// Future is the target's own future position (position.future).
	Future Point
	// Monster reports that this target is a monster rather than a player.
	Monster bool
}

// World is the dungeon surface the AI reads. It is a consumer-defined seam over
// the grid and the entity set, so this package owns no tile arrays and the sim
// stays testable with a hand-built grid (ADR-008).
type World interface {
	// MonsterStep reports whether a tile can host a monster's next step:
	// IsTileAvailable's occupied-half (no player, no monster) plus the tile's
	// solidity (monster.cpp:1794-1803, :3125-3155).
	MonsterStep(tile world.Tile) bool
	// Solid reports the raw tile classification IsRelativeMoveOK's corner
	// checks read (IsTileSolid, monster.cpp:3131-3149).
	Solid(tile world.Tile) bool
	// LineNotSolid reports LineClear(IsTileNotSolid, …, …) — upstream's
	// IsLineNotSolid, which GroupUnity's cohesion test runs (monster.cpp:1673-1676).
	LineNotSolid(from, to Point) bool
	// Region is dTransVal at a tile: two tiles are one room when the ids agree
	// (monster.cpp:700, :745).
	Region(tile Point) int8
	// Visible is IsTileVisible: whether the player can see the tile, which gates
	// the idle enemy search and the activeForTicks countdown
	// (monster.cpp:4288-4326).
	Visible(tile Point) bool
	// TileLit is IsTileLit: whether the tile is drawn lit, which the cursor probe
	// and upstream's own light-driven rules read.
	TileLit(tile Point) bool
	// Targets is the enemy candidate list: the players and the other monsters.
	// Upstream walks two arrays; one list with a Monster flag says the same.
	Targets() []Target
	// Occupant resolves the monster id standing on a tile (dMonster's positive
	// cell), ok=false for an empty tile and for a tile whose cell is negative (a
	// monster in flight).
	Occupant(tile world.Tile) (id int, ok bool)
	// Hero is the hero a monster attacks, ok=false when the game has no hero
	// wired (a test kernel with no player). The damage formula's inputs are the
	// content pack's to fill from its own player entity.
	Hero() (HeroTarget, bool)
	// DamageHero applies a damage word to the hero, in the game's hit-point
	// scale. It is the one write the AI makes outside the monster set.
	DamageHero(damage int)
}

// CorpseView is the corpse surface a scavenging behaviour reads: whether a tile
// holds a corpse. It is ONE predicate on purpose — the search belongs to the
// behaviour, not to the view: upstream's ScavengerFindCorpse decides which corpse to
// walk to from a coin and a fixed scan order, so a "nearest corpse" query here would
// answer a different question and spend no roll. A world that hosts no corpses answers
// false for every tile, which is what a barebones ARPG needs.
type CorpseView interface {
	// CorpseAt reports whether a corpse lies on the tile.
	CorpseAt(tile world.Tile) bool
}

// HeroTarget is the hero-side input the attack reads: the words a monster's damage
// formula needs. The Diablo layer fills them from the live hero; this package never
// reaches into the entity set.
type HeroTarget struct {
	// Tile is the hero's current tile.
	Tile Point
	// Armour is the armour class the formula subtracts (upstream's
	// `player.GetArmor()`).
	Armour int
	// Level is the hero's character level (player.getCharacterLevel()).
	Level int
	// MinHit is GetMinHit (monster.cpp:1158-1170): the floor of the hit chance.
	MinHit int
	// GetHit is the hero's _pIGetHit damage modifier.
	GetHit int
	// Invincible is _pInvincible.
	Invincible bool
	// Dead is player.hasNoLife().
	Dead bool
}

// Profile is the content pack's AI tuning: every constant upstream hard-codes that
// only one game's monsters obey.
type Profile struct {
	// LeashRadius is the DirOK leash: a leashed minion may not step further than
	// this from its leader's future position on each axis
	// (monster.cpp:4372-4376: WalkingDistance(...) < 4).
	LeashRadius int
	// HardHit decides whether a blow interrupts a monster
	// (IsHardHit, monster.cpp:986-998 in Diablo). A nil policy is "never".
	HardHit func(m *entities.Monster, damage int) bool
	// Regen is the per-tick hit-point regeneration (monster.cpp:4278-4286). A
	// nil policy regenerates nothing.
	Regen func(m *entities.Monster)
	// OnDeathArea runs when a monster dies on a tile: the death-flow area hook a
	// behaviour uses to react to a pack mate's death (Diablo: M_FallenFear,
	// monster.cpp:4459-4476). A nil hook reacts to nothing.
	OnDeathArea func(w World, registry *Monsters, tile world.Tile)
}

// Strategy is one monster behaviour: the AiProc row (monster.cpp:3095-3160's
// table) for one behaviour tag. It runs at most once per monster per tick, and
// its job is to write a MODE; the kernel then advances that mode.
//
// A strategy never moves a monster by itself: it calls the kernel's Walk / Attack
// / Delay helpers, so the mode machine stays the only writer of the stance.
type Strategy func(s *State, m *entities.Monster)

// Rnd is the bound random source an AI draws from (kernel.Rnd, upstream's
// GenerateRnd). Every roll goes through it in program order.
type Rnd = kernel.Rnd
