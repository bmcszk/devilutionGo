---
# devilGo-r6n8
title: 'Program decision: one global LCG re-anchored per kill (SetRndSeed rndItemSeed) vs kernel named streams, for tape equality'
status: completed
type: task
priority: normal
created_at: 2026-12-01T21:49:30Z
updated_at: 2027-01-01T14:45:31Z
parent: devilGo-xc37
---

## Goal
A PROGRAM-LEVEL decision the goal6 triage surfaced: upstream re-anchors the ONE global LCG to the dying monster's rndItemSeed before every drop roll (monster.cpp:4013) — our kernel uses named streams (ADR-015). For tape equality the decision must be ruled: emulate the global-LCG re-anchor semantics inside the kernel stream model (how?), or accept the deviation with a documented translation. Blocks the byte-equal attempt. Triage .hermes/lane/goal6/triage.md; needs research before todo.

## Acceptance criteria
- [x] The decision recorded as an ADR (or an epic-body DECIDED note) with the mechanics: how the kernel reproduces the upstream stream state at every kill.
- [x] A proof: two same-seed runs with a kill in between draw identical subsequent AI/drop rolls, matching upstream's re-anchored stream.

## Skills for coder
- ~/.agents/skills/coding-rules/SKILL.md
- ~/.agents/skills/go-dev/SKILL.md
- ~/.agents/skills/go-tests/SKILL.md
- ~/.agents/skills/tdd/SKILL.md
- ~/.agents/skills/port-parity-testing/SKILL.md
- ~/.agents/skills/ponytail/SKILL.md
- ~/.hermes/skills/dev/devilutiongo-lane-ops/SKILL.md

## Root cause

ADR-015 modelled the RNG on upstream's per-tick AI re-anchor, which is gbIsMultiplayer-gated (monster.cpp:4273-4278 @ e1ad0c2b6) and never runs in the single-player tape. Vanilla SP has ONE Borland LCG (random.cpp:17) shared by every consumer; a kill re-anchors it to monster.rndItemSeed BEFORE SpawnLoot (monster.cpp:4013-4015) and the drop's GenerateRnd(100) (items.cpp:3258) moves it further, so every later AI/combat/durability roll is a function of that seed. The kernel's six xoshiro streams (seed+i, word % v) differ in algorithm, fold and reseed, and the stream SPLIT breaks the draw-order coupling no per-stream re-anchor can restore. Ruled (c): the kernel adopts the upstream-shaped single-stream model. Evidence: .hermes/lane/goal6/lcg-triage.md.

## Scope

One vanilla kernel stream = engine.LCG (Borland, 1xu32), upstream GenerateRnd fold (high-bits for v<=0x7FFF, abs, no-advance on v<=0), Streams.Reseed = SetRndSeed (state := seed). Every handler upstream feeds from the global draws from it in upstream's order: placement, AI, combat, loot, (later) level-gen, durability, missiles, traps, towners. Re-anchors: level init (SetRndSeed(gnLevelSeed)), every kill (rndItemSeed, before loot), the Zhar quest talk path (monster.cpp:4791-4793, shareware-unreachable; retail quest slice wires it), and the per-tick aiSeed re-anchor ONLY under the multiplayer sim flag. The save carries NO RNG word (loadsave.cpp has no sglGameSeed). Retires the three "recorded RNG deviation" notes (ai/driver.go, place.go, death.go) and the xoshiro Reseed body.

## Acceptance criteria

- [x] TDD first: R1-R8 REDs below each captured failing before GREEN; literals hand-derived from the LCG formula, never from Go output.
- [x] R1 engine.LCG golden equals TestSetRndSeedGoldenSequence's literals (2588 -> 2901319629, 2099874674, 170564251...); State() after Seed(s) is s.
- [x] R2 NewStreams(seed, names...): the vanilla stream's seed is seed regardless of name order or count.
- [x] R3 StreamRnd(vanilla)(100) after Seed(2588) = 69 (hand-derived: (abs(2901319629 as i32) >> 16) % 100); StreamRnd(vanilla)(0) returns 0 without advancing.
- [x] R4 Reseed(vanilla, S) then Draw = S*0x015A4E35+1 mod 2^32; mutation probe Reseed -> NewXoshiro128pp(seed) reds it.
- [x] R5 draw-order coupling: [AI draw, kill(Reseed K, drop draw), AI draw] on one stream -> second AI draw = fold(LCG^2(K)), hand-computed; NEGATIVE control: the same on split streams is independent of K — pinned so a future stream split reds this test.
- [x] R6 multiplayer gate: SimFlags{Multiplayer:true} reseeds to each monster's aiSeed and advances it (2N words for N monsters); SP consumes exactly the strategies' draws.
- [x] R7 Spawn on vanilla: RndItemSeed == abs(LCG^4(S)), AiSeed == abs(LCG^5(S)) for S=2588 by hand (the 2 anim draws + HP roll precede).
- [x] R8 integration: with vanilla wired, re-seeding to the reference's first census rndItemSeed makes a placed monster's seed words equal the committed TSV row (the LCG, not the level seed, is the generator); the six placement-derived rows of demo_0.parity_diff_keys.tsv fall to 0 for that monster. Full row close is the level-gen bean's, named.
- [x] Kill path: MonsterDeath reseeds vanilla to rndItemSeed BEFORE the loot hook; the ItemDropped.Roll contract is unchanged; SpawnLoot's GenerateRnd(100) is spent even when nothing drops.
- [x] Trace-hash literal-change protocol: every moved hash recorded OLD->NEW with its reason; the 44-kill XP literals and the AI stance GREENs do not move (script-fed, verified in PoW).
- [x] docs/adrs/adr-015.md carries the dated amendment; AGENTS.md section 6 carries the "RNG streams" row.
- [x] Sim purity + import guard clean; engine.SetRndSeed (package-level) has no caller outside tests.

## Skills for coder

- ~/.agents/skills/coding-rules/SKILL.md
- ~/.agents/skills/go-dev/SKILL.md
- ~/.agents/skills/go-tests/SKILL.md
- ~/.agents/skills/tdd/SKILL.md
- ~/.agents/skills/port-parity-testing/SKILL.md
- ~/.agents/skills/ponytail/SKILL.md
- ~/.hermes/skills/dev/devilutiongo-lane-ops/SKILL.md

## Libraries

stdlib only.

## Estimate

6h human dev (level-gen-dependent rows excluded; they fall when the level-gen bean draws from vanilla).


## Triage

Delegated read-only brainer triage 2026-12-02 (task-lcg-triage-brainer, model _brainer, sentinel TASK-LCG-TRIAGE-DONE), full verdict .hermes/lane/goal6/lcg-triage.md. Root cause + scope + the R1-R8 acceptance criteria above are that triage's sections verbatim; the core facts were parent-verified against the pin e1ad0c2b6 (Source/engine/random.cpp:16-17 the Borland LCG declaration; monster.cpp:4013-4015 the kill re-anchor; kernel rnd.go:28 the divergent fold).



## Proof of Work (kernel RNG re-shape, parent-verified 2026-12-03)
- The wave: 4 commits + the 4-commit fix round (refactor/kernel-rng-vanilla-lcg, HEAD 45558bb, PUSHED, remote == head). engine.LCG (Borland, state*0x015A4E35+1) is the kernel's one vanilla stream; the fold is upstream's GenerateRnd ((abs >> 16) % v for v<=0x7FFF, abs % v otherwise, 0 without advancing at v<=0); Streams.Reseed(vanilla) = SetRndSeed (state := seed); every vanilla consumer (placement, AI, combat, loot, spawn) draws from it in upstream order; the per-tick aiSeed re-anchor is SimFlags.Multiplayer-gated; the save carries no RNG word; the three deviation notes and the xoshiro Reseed body are retired.
- REDs captured per R (R1-R8); the two derivation corrections the TDD law forced (65 not 69; 47667 not 36667) are recorded in the wave log; the R4 mutation probe (Reseed -> NewXoshiro128pp) reds; the R5 negative control pins the split-stream independence; F4's binding pin test reds when reverted (tail in the wave log).
- Parent re-run on the head: gofmt clean, build+vet both tags, lint gate PASS, full untagged suite 0 FAIL, windowed pair ok, beans-lint OK, just parity + just data-audit ok; kernel->diablo import edges 0; seedparity byte-untouched; progression+AI 52/52 (the 44-kill XP literals and the AI stance GREENs hold).
- Review: round 1 REQUEST-CHANGES (5 honesty/contract findings, none in the mechanism), fix round landed all of them, round 2 re-review verdict APPROVE (each finding confirmed fixed on disk with file:line).
- Residual: the level-gen-dependent parity rows (levelSeeds, the pregen items) close when the level-gen bean draws from vanilla — named there, not here.


## CLOSE-AUDIT (closure-audit-campaign, 2027-01-01, HEAD 1d42a22): VERIFIED

Wave batch re-verified the PoW claims against the live tree: named symbols/files present, cited tests exist, targeted package tests green.
