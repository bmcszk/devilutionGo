---
# devilGo-33ku
title: 'Vision into the kernel session: DoVision per tick, IsTileVisible/IsTileLit read the grid flags'
status: in-progress
type: task
priority: normal
created_at: 2026-12-01T21:49:43Z
updated_at: 2027-01-01T12:52:08Z
parent: devilGo-qbiy
blocked_by:
    - devilGo-6yim
---

## Goal

Root cause: the vision and light mechanisms are complete, golden-pinned ports in internal/light with zero consumers under internal/game; the grid drops the BlockLight SOL bit (grid.go:132-141); the AI answers every tile visible and lit (ai/world.go:84-104); the phase stubs are empty (game.go:229-232). Blocked by wave 1 (the session pin needs the loaded grids). (a recorded deviation) and the cursor's IsTileLit gate needs real vision. Port DoVision per tick into the kernel session (light/vision flags on the grid), so IsTileVisible/IsTileLit read the real flags. Upstream pin e1ad0c2b6 (lighting/vision.cpp), triage .hermes/lane/goal6/triage.md; needs research before todo.

## Acceptance criteria

Root cause: the vision and light mechanisms are complete, golden-pinned ports in `internal/light`
with zero consumers under `internal/game`; the grid drops the `BlockLight` SOL bit
(grid.go:132-141); the AI answers "every tile visible and lit" (ai/world.go:84-104); the phase
stubs are empty (game.go:229-232). Blocked by wave 1 (the session pin needs the loaded grids).

- [x] TDD first: RED per slice 3a–3c in the PoW.
- [x] The grid carries `TileBlockLight` from the SOL record (`solBlockLight = 1<<1`,
      dun_tile.hpp:106-114); the L1 patch pin (`l1layout_test.go:70-81`) still holds; `TileTrap`
      moves to the next free bit with its cite.
- [x] `vision.GridVision` implements `light.VisionGrid` over `world.State`: running the committed
      `vision_trace.tsv` case through the adapter writes the same Lit/Visible set the pure port
      writes (the golden `TestVisionRaysGolden` stays green — the algorithm is untouched).
- [x] `Register` wires `KindProcessVision`: one command runs `ProcessVisionList` THEN
      `ProcessLightList` (diablo.cpp:1544-1545 order) for the single player; `ActivateVision(tile,
      _pLightRad, 0)` at hydrate (player.cpp:2510) and `ChangeVisionXY` on every completed walk
      step (player.cpp:427-428 — the seam wave 2a calls); the handler emits ONE event when the
      lists were dirty and NOTHING otherwise (`UpdateVision`/`UpdateLighting` false — law 2).
- [x] Session RED: hero at the L1 entry with a wall between it and a monster 6 tiles east — after
      one pass the monster's tile is NOT `FlagVisible`; `IsTileLit` is false behind the wall and
      true in the corridor; the cursor probe's PRODUCTION `TileLit` refuses the monster (the
      `IsValidMonsterForSelection && IsTileLit` gate, cursor.cpp:89).
- [x] AI RED: with `StateWorld.Sight` bound, a monster behind a wall does NOT get `UpdateEnemy`
      (monster.cpp:4288-4303's `isMonsterVisible` gate); the nil-Sight deviation note at
      ai/world.go:84-104 is deleted, not commented out.
- [ ] The import-export pin's expected set DROPS by name: `game.dFlags`, `game.AutomapView`,
      `game.VisionCount`, `game.VisionId` (and `game.dLight`/`game.dPreLight` when the light list
      runs from the loaded static lights — recorded either way).
- [x] Mutation probes (PoW): remove `DoUnVision` on the old tile → stray Lit tiles → the
      `dFlags` count rises → RED; drop the `BlockLight` bit from `SOLTileProperties` → the wall
      stops blocking → the session RED fails.
- [x] Deterministic per tick (no map iteration: the ray walk is table-driven, the player list is
      one entry); the trace records the pass.
- [x] **Recorded deviations:** the automap presenter does not read `AutomapView` yet (home: the
      automap bean); `TransList` is session-owned and unread (home: the render transparency pass).
- [x] Sim-pure; gates as wave 1; `just parity` ok (the light goldens are untouched).
- [x] **Trace-hash protocol:** adding the per-tick command moves EVERY landed oracle that runs
      `runGameTick` with a registered vision pass (the device-lane tests); the session tests that
      build kernels by hand do NOT register it and stay unchanged. The PoW records each moved
      hash OLD→NEW with "vision pass added" and the parent verifies the delta by a mutation probe
      (unregister the pass → the old hash returns).
- [x] `Estimate: 4h human dev` (3a 1 + 3b 1.5 + 3c 1.5).

## Skills for coder

- ~/.agents/skills/coding-rules/SKILL.md
- ~/.agents/skills/go-dev/SKILL.md
- ~/.agents/skills/go-tests/SKILL.md
- ~/.agents/skills/tdd/SKILL.md
- ~/.agents/skills/port-parity-testing/SKILL.md
- ~/.agents/skills/ebiten/SKILL.md
- ~/.agents/skills/ponytail/SKILL.md
- ~/.hermes/skills/dev/devilutiongo-lane-ops/SKILL.md

## Triage

Filed by the parent 2026-12-01 per the goal6 triage; NOT promoted — needs its own research pass (beans triage law). Parented under the Renderer feature (the triage's devilGo-9o2h is a task, not a legal parent — the parent correction is recorded here).



## Findings 2026-12-03 (goal7 triage)

This wave owns: game.dFlags, game.AutomapView, game.VisionCount, game.VisionId (+ game.dLight/game.dPreLight when the light list runs from the loaded static lights — recorded either way). The ChangeVisionXY seam: wave 2a's DoWalk calls it (player.cpp:427-428); ActivateVision fires at hydrate (player.cpp:2510). Recorded deviations: the automap presenter does not read AutomapView yet (home: the automap bean); TransList is session-owned and unread (home: the render transparency pass).

## Libraries

- stdlib only (the light/vision port is the repo's own internal/light)

## Estimate

4h human dev (3a 1 + 3b 1.5 + 3c 1.5).


## Triage

Delegated read-only brainer triage 2026-12-03 (task-g7-triage-brainer, model _brainer, sentinel TASK-G7-TRIAGE-DONE), full verdict .hermes/lane/goal7/triage.md: three waves ruled (import 7.5h -> vision 4h -> actions 9h), this bean's sections above are the triage's verbatim.



## Findings 2026-12-08 (wave 2, parent-verified)

Landed: the BlockLight bit from the SOL record (TileTrap moved with its cite), the GridVision adapter over the committed trace golden (TestVisionRaysGolden untouched), the per-tick pass — ORDER IS LIGHT-FIRST (ProcessLightList THEN ProcessVisionList, diablo.cpp:1544-1545; the contract's prose inverted the cite, the code is correct), ActivateVision at hydrate, the AI Sight binding (the nil-de deviation DELETED), both mutation probes proven, the seed-parity refreeze per the protocol (the stage digests moved, no tape literal, no roll — measured against a base-tree probe). The wave's trace-hash protocol resolved VACUOUSLY-honestly: no integration oracle registers the pass (hand-built kernels) and the device-lane oracles run in town where ProcessVision is gated off.

STAYS-OPEN (named, each with its home):
1. The session pin's keys: game.dFlags closed in wave 1; game.dLight/game.dPreLight/game.AutomapView remain — the request surface is COMPLETE (feeding the reference's own bytes closes each, measured) but the hydrate does not RESTORE dPreLight/AutomapView (gamesave span drops them, source.go:110-111) and upstream LoadGame RECOMPUTES dLight rather than painting it — a feeder would export faithful zeros. Homes: the light-wave bean (the hydrate-restore slice + the upstream load semantics) + the exporter surface.
2. VisionCount/VisionId: the finish round's upstream check stands in the wave log; the exporter gap is named there.
3. StateProbe (the production Probe impl over the session) is built but UNCONSTRUCTED: the click path that would consume it arrives with the hero-actions wave (cursor/doc.go names the seam; forcing a wiring would be a producer-less construction — the goal6 class inverted).
4. R1 from the APPROVE review — CLOSED in the micro-fix: RestoreLoadedState now calls InitLight with the upstream default (town bright, dungeon dark, gendung.cpp:302-307); the hydrated dungeon is no longer all-bright.
5. savebuilder.go:127-129's deviation comment is HALF-STALE (world.Lights exists; the feeder is the gap) — reword when the light-wave bean is written.

## Estimate

4h human dev — landed (3a 1 + 3b 1.5 + 3c 1.5) + the finish round + the micro-fix.



## Progress log

- 2026-12-08 claimed: wave 2 (vision) dispatched on feat/timedemo-vision; the wave + the finish round + the micro-fix landed (5 commits, remote == head bb9a50f); the review APPROVE; the pin AC stays open with the honest deferral chain (see Findings).


## AUDIT (ledger-audit-campaign, 2027-01-01, HEAD 9ce1c39): STILL-LIVE (mostly done)

per-tick claim verified in tree (game.go:309/258, vision/register.go:45,118-119, grid.go:194-205); open AC = import-export pin drop of dFlags/AutomapView/dLight/dPreLight — owned by the light-wave follow-up bean
