---
# devilGo-33ku
title: 'Vision into the kernel session: DoVision per tick, IsTileVisible/IsTileLit read the grid flags'
status: todo
type: task
priority: normal
created_at: 2026-12-01T21:49:43Z
updated_at: 2026-12-03T23:04:53Z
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

- [ ] TDD first: RED per slice 3a–3c in the PoW.
- [ ] The grid carries `TileBlockLight` from the SOL record (`solBlockLight = 1<<1`,
      dun_tile.hpp:106-114); the L1 patch pin (`l1layout_test.go:70-81`) still holds; `TileTrap`
      moves to the next free bit with its cite.
- [ ] `vision.GridVision` implements `light.VisionGrid` over `world.State`: running the committed
      `vision_trace.tsv` case through the adapter writes the same Lit/Visible set the pure port
      writes (the golden `TestVisionRaysGolden` stays green — the algorithm is untouched).
- [ ] `Register` wires `KindProcessVision`: one command runs `ProcessVisionList` THEN
      `ProcessLightList` (diablo.cpp:1544-1545 order) for the single player; `ActivateVision(tile,
      _pLightRad, 0)` at hydrate (player.cpp:2510) and `ChangeVisionXY` on every completed walk
      step (player.cpp:427-428 — the seam wave 2a calls); the handler emits ONE event when the
      lists were dirty and NOTHING otherwise (`UpdateVision`/`UpdateLighting` false — law 2).
- [ ] Session RED: hero at the L1 entry with a wall between it and a monster 6 tiles east — after
      one pass the monster's tile is NOT `FlagVisible`; `IsTileLit` is false behind the wall and
      true in the corridor; the cursor probe's PRODUCTION `TileLit` refuses the monster (the
      `IsValidMonsterForSelection && IsTileLit` gate, cursor.cpp:89).
- [ ] AI RED: with `StateWorld.Sight` bound, a monster behind a wall does NOT get `UpdateEnemy`
      (monster.cpp:4288-4303's `isMonsterVisible` gate); the nil-Sight deviation note at
      ai/world.go:84-104 is deleted, not commented out.
- [ ] The import-export pin's expected set DROPS by name: `game.dFlags`, `game.AutomapView`,
      `game.VisionCount`, `game.VisionId` (and `game.dLight`/`game.dPreLight` when the light list
      runs from the loaded static lights — recorded either way).
- [ ] Mutation probes (PoW): remove `DoUnVision` on the old tile → stray Lit tiles → the
      `dFlags` count rises → RED; drop the `BlockLight` bit from `SOLTileProperties` → the wall
      stops blocking → the session RED fails.
- [ ] Deterministic per tick (no map iteration: the ray walk is table-driven, the player list is
      one entry); the trace records the pass.
- [ ] **Recorded deviations:** the automap presenter does not read `AutomapView` yet (home: the
      automap bean); `TransList` is session-owned and unread (home: the render transparency pass).
- [ ] Sim-pure; gates as wave 1; `just parity` ok (the light goldens are untouched).
- [ ] **Trace-hash protocol:** adding the per-tick command moves EVERY landed oracle that runs
      `runGameTick` with a registered vision pass (the device-lane tests); the session tests that
      build kernels by hand do NOT register it and stay unchanged. The PoW records each moved
      hash OLD→NEW with "vision pass added" and the parent verifies the delta by a mutation probe
      (unregister the pass → the old hash returns).
- [ ] `Estimate: 4h human dev` (3a 1 + 3b 1.5 + 3c 1.5).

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
