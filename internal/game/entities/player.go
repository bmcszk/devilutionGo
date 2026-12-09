package entities

import (
	"github.com/bmcszk/devilutionGo/internal/engine"
	"github.com/bmcszk/devilutionGo/internal/engine/animation"
)

const (
	ModeStand Mode = iota
	ModeWalk
	ModeAttack
	ModeHitRecovery
	ModeBlock
	ModeSpell
	ModeCast
	ModeDeath
	ModeDead
)

// Player ports struct Player (player.h:211-914). Field order follows the
// upstream declaration; upstream methods and sprite pointers are behavior
// or asset surface and stay out of the data port. Upstream stores Items by
// value in fixed arrays; Go ports them as slice headers over Item values.
type Player struct {
	// _pName[PlayerNameLength] (player.h:216).
	Name [PlayerNameLength]byte
	// InvBody[NUM_INVLOC] (player.h:217).
	InvBody [NumInvLoc]Item
	// InvList[InventoryGridCells] (player.h:218).
	InvList [InventoryGridCells]Item
	// SpdList[MaxBeltItems] (player.h:219).
	SpdList [MaxBeltItems]Item
	// HoldItem (player.h:220) — cursor-held item.
	HoldItem Item

	LightID int

	NumInv       int
	Strength     int
	BaseStr      int
	Magic        int
	BaseMag      int
	Dexterity    int
	BaseDex      int
	Vitality     int
	BaseVit      int
	StatPts      int
	DamageMod    int
	HPBase       int
	MaxHPBase    int
	HitPoints    int
	MaxHP        int
	HPPer        int
	ManaBase     int
	MaxManaBase  int
	Mana         int
	MaxMana      int
	ManaPer      int
	IMinDam      int
	IMaxDam      int
	IAC          int
	IBonusDam    int
	IBonusToHit  int
	IBonusAC     int
	IBonusDamMod int
	IGetHit      int
	IEnAc        int
	IFMinDam     int
	IFMaxDam     int
	ILMinDam     int
	ILMaxDam     int
	Experience   uint32
	Mode         Mode
	// Walkpath[MaxPathLengthPlayer] (player.h:261).
	Walkpath [MaxPathLengthPlayer]int8
	Active   bool
	// DestAction (player.h:263, action_id).
	DestAction int8
	DestParam1 int
	DestParam2 int
	DestParam3 int
	DestParam4 int
	Gold       int

	// AnimInfo (player.h:262): current animation state.
	AnimInfo animation.Info
	// AnimationFrameCounts is the save block's per-animation frame table, in the
	// SAVE's record order — _pNFrames, _pWFrames, _pAFrames, _pSFrames,
	// _pHFrames, _pDFrames, _pBFrames, then the two unused slots
	// (loadsave.cpp:1430-1466; the upstream Player keeps them as seven separate
	// int8 fields, player.h:278-291). The player package's named slots map a
	// player_graphic onto its own record here.
	AnimationFrameCounts [9]int8
	// AFNum is _pAFNum (player.h:279): the attack animation frame the blow
	// lands on (DoAttack, player.cpp:792). SetPlrAnims writes it from the
	// class row's weapon action frame.
	AFNum int8
	// SFNum is _pSFNum (player.h:280): the casting action frame.
	SFNum int8
	// GFXNum is _pgfxnum (loadsave.cpp:428): the low nibble is the equipped
	// weapon graphic (player.h:98-110), the high nibble the armour graphic.
	GFXNum uint8
	// InvGrid[InventoryGridCells] (player.h:298).
	InvGrid [InventoryGridCells]int8

	// Level is _pLevel, the CHARACTER level (player.h:305,
	// getCharacterLevel). It is not the dungeon level: plrlevel is
	// (player.h:301).
	Level uint8
	// PlrLevel is plrlevel, the dungeon level the hero stands on
	// (player.h:301), not the character level. SavePlayer writes it into its
	// own slot (loadsave.cpp:1268/1270), so the two must never be confused.
	// Zero is the town, which is where a fresh boot raises the hero.
	PlrLevel   uint8
	OnSetLevel bool
	// Position (player.h:302, ActorPosition, engine/actor_position.hpp:11).
	Position ActorPosition
	// Direction faced by player (player.h:303, direction enum).
	Direction uint8
	// HeroClass (player.h:305 via tables/playerdat.hpp:19).
	Class uint8

	// ExecutedSpell (player.h:318, SpellCastInfo player.h:202).
	ExecutedSpell  SpellCastInfo
	InventorySpell int32
	SpellFrom      int8
	RSpell         int32
	RSplType       uint8
	SBkSpell       int32
	// SplLvl[64] (player.h:326).
	SplLvl [SpellLevels]uint8
	// ISpells/MemSpells/AblSpells/ScrlSpells bitmasks (player.h:328-334).
	ISpells    uint64
	MemSpells  uint64
	AblSpells  uint64
	ScrlSpells uint64
	SpellFlags uint8
	// SplHotKey[NumHotkeys] (player.h:336).
	SplHotKey [NumHotkeys]int32
	// SplTHotKey[NumHotkeys] (player.h:337).
	SplTHotKey [NumHotkeys]uint8

	BlockFlag   bool
	Invincible  bool
	LightRad    int8
	LvlChanging bool

	ArmorClass    int8
	MagResist     int8
	FireResist    int8
	LghtResist    int8
	InfraFlag     bool
	TempDirection uint8

	// LvlVisited[NUMLEVELS] (player.h:352).
	LvlVisited  [NumLevels]bool
	SLvlVisited [NumLevels]bool

	OilType           int8
	TownWarps         uint8
	DungMsgs          uint8
	LvlLoad           uint8
	ManaShield        bool
	DungMsgs2         uint8
	OriginalCathedral bool
	DiabloKillLevel   uint8
	Reflections       uint16
	// DamAcFlags (player.h:364, ItemSpecialEffectHf itemdat.h:419).
	DamAcFlags uint8
	// IFlags (player.h:272, ItemSpecialEffect itemdat.h:386).
	IFlags uint32
}

// ActorPosition ports struct ActorPosition (engine/actor_position.hpp:11-32):
// five world tile positions.
type ActorPosition struct {
	Tile   engine.Point
	Future engine.Point
	Last   engine.Point
	Old    engine.Point
	Temp   engine.Point
}

// SpellCastInfo ports struct SpellCastInfo (player.h:202-209).
type SpellCastInfo struct {
	SpellID    int32
	SpellType  uint8
	SpellFrom  int8
	SpellLevel int
}

// Mode mirrors enum PLR_MODE (player.h:109).
type Mode uint8
