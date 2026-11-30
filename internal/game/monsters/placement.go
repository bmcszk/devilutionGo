package monsters

import "github.com/bmcszk/devilutionGo/internal/game/entities"

// PlaceTypeWords writes the stat words a placed monster copies from its type row:
// the aggression driver, the two damage words (the melee pair and the second
// attack's) and the armour the damage formula reads.
//
// Every ARPG monster type carries these; whatever else a game's placement writes
// (its AI ordinal, its goal, its unique ids) is the content pack's own Place hook.
func PlaceTypeWords(m *entities.Monster, t Type) {
	m.Intelligence = uint8(t.Intelligence)
	m.MinDamage = uint8(t.MinDamage)
	m.MaxDamage = uint8(t.MaxDamage)
	m.MinDamageSpecial = uint8(t.MinDamageSpecial)
	m.MaxDamageSpecial = uint8(t.MaxDamageSpecial)
	m.ArmorClass = uint8(t.Armour)
}
