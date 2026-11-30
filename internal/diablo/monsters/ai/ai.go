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
//   - The corpse STATE is the hosts': ScavengerFindCorpse is ported whole (its
//     FlipCoin, its 9x9 row-major scan, its IsLineNotSolid gate,
//     monster.cpp:2185-2204), but the corpse query comes from the injected
//     ai.CorpseView — the entities.Corpses package owns dCorpse, and this package
//     never reaches into it (ADR-008).
//   - The single-player retarget upstream does inside M_StartHit(monster, player, dam)
//     (enemy, enemyPosition, MFLAG_TARGETS_MONSTER clear, direction) is left to
//     UpdateEnemy, which re-acquires the hero every visible tick. Identical while the
//     game has one player; home: the multiplayer wave.
//   - MT_BLINK's hard-hit Teleport (monster.cpp:3972-3974) is not ported: it needs
//     GetTeleportTile's walkable-cell search, and MT_BLINK's band is 3..5, so no L1
//     monster reaches it. Home: the abilities slice.
//
// Every constant below cites its upstream line at pin e1ad0c2b6.
package ai
