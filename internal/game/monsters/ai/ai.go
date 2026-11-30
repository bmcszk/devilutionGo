// Package ai is the generic monster AI kernel: the ordered per-tick driver, the
// mode machine, the walk and direction primitives, the enemy and group laws, and
// the strategy dispatch — the mechanism every ARPG's monsters share (ADR-022).
//
// What is NOT here: any game's behaviour. A content pack registers a Strategy per
// behaviour tag and supplies the Profile (the leash radius, the hard-hit policy,
// the regeneration rule) and the World (the tile predicates, the region query and
// the target list). internal/diablo/monsters/ai is the first such pack.
//
// The upstream shape this ports is ProcessMonsters (monster.cpp:4266-4349), and
// its three load-bearing laws:
//
//	One ordered loop over monster ids. Each monster runs
//	[decide -> advance stance -> group cohesion] until its stance reports that a
//	mode still holds (the `while (true)` at monster.cpp:4329-4336), then its
//	animation advances exactly once (:4337-4339).
//
//	Everything is animation-frame-driven. A mode ends on the animation's LAST
//	frame (AnimationInfo::isLastFrame, animationinfo.h:69-72), which is why the
//	spawn must have bound the row's frame count (the monsters package does).
//
//	Every roll is a GenerateRnd on the injected stream, in program order. The
//	DRAW ORDER is the parity surface, so each strategy's roll count is pinned by
//	a scripted-tape test rather than by a statistical assertion.
//
// Recorded deviations, each with its home:
//
//   - The rolls come from the kernel's named stream, not from a game-wide LCG.
//     Upstream single player draws every AI roll from the ONE global generator
//     (only multiplayer re-seeds per monster, monster.cpp:4274-4277); the kernel
//     keeps one seeded stream per name (ADR-015). Roll-for-roll equality with the
//     C++ tape therefore needs a program decision on the RNG design, which is
//     filed as a draft under the kernel epic.
//   - `IsTileVisible` reports every tile visible until the vision pass runs in the
//     session. The visibility query IS injected (World.Visible), so wiring the
//     vision engine changes no kernel code. Home: the vision-into-the-session
//     draft.
//   - `AiPlanPath` (the MFLAG_SEARCH pathing) is not ported: the L1 roster
//     carries no SEARCH flag. Home: the abilities slice.
//   - The ranged, charge and fade stance arms of UpdateModeStance are present and
//     cited, but unreachable for the L1 behaviours this wave ports.
//   - A monster's slot is never reused (the registry stays append-only), so ids
//     are stable for a session's life; upstream's ping-pong list is what makes
//     reuse observable, and that lands with it.
package ai
