// Package ai is Diablo's monster behaviour pack for the generic AI kernel in
// internal/game/monsters/ai (ADR-022). It supplies the four L1 strategies, the
// death-flow area hook and the profile policies; the kernel supplies the driver,
// the stance machine and the walk/enemy/group primitives.
//
// The L1 roster is asserted from the committed corpus in
// internal/diablo/monsters' roster test: under spawn and currlevel 1 the spawn gate
// admits exactly {MT_NZOMBIE, MT_RFALLSP, MT_WSKELAX, MT_RFALLSD, MT_NSCAV,
// MT_WSKELSD}, whose four behaviours are Zombie, Fallen, SkeletonMelee and
// Scavenger. Every one has a strategy here.
//
// Recorded deviations, each with its home:
//
//   - BatAi (the Fiend) is deferred: MT_FIEND's band is 2..3, so it is not an L1
//     monster, and its ranged stance family lands with the ranged slice.
//   - The Scavenger family's corpse lookup is a helper function (ScavengerFindCorpse)
//     upstream that scans a 15x15 window; this port takes the corpse from the
//     injected corpse view, because the corpses package owns that state.
//
// Every constant below cites its upstream line at pin e1ad0c2b6.
package ai
