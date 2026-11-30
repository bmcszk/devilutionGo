package world

// LevelKind is the dungeon_type word a level reports (dungeontype.h). Zero is
// the town, the one kind the generic layer reasons about today; the Diablo
// composition root supplies its own kinds.
type LevelKind int

// LevelKindTown is DTYPE_TOWN (dungeontype.h), the zero value.
//
//nolint:decorder // a typed constant must follow the type it names
const LevelKindTown LevelKind = 0

// IsTown reports whether the level is a town level (DTYPE_TOWN).
func (k LevelKind) IsTown() bool { return k == LevelKindTown }
