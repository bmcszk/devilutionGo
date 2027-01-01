---
# devilGo-mhw0
title: 'Tile-true input resolution: demo mouse records -> world tile -> monster-id hit test'
status: completed
type: task
priority: normal
created_at: 2026-11-30T17:01:00Z
updated_at: 2027-01-01T14:45:30Z
parent: devilGo-nxxo
---

# Tile-true input resolution: demo mouse records -> world tile -> monster-id hit test

## Goal
The timedemo tape's mouse records carry screen/tile coordinates; the kernel's KindMouseAttack needs PRODUCTION resolution: click -> world tile -> monster/occupancy hit test -> attack target id. Today the goal3 attack handler attacks by explicit id (the tests script it). This bean wires the tape path: the inputbridge/click path resolves through world.Occupancy + the monster Registry (generic homes, ADR-022), matching upstream's demo input semantics (monster.cpp M_TryM2MHit? / the click resolution in control/pcurs-era code at pin e1ad0c2b6).

## Research
Upstream: how demo records resolve to attacks (engine demo replay -> mouse -> tile -> monster). The goal2 slice B replayed the tape into kernel commands (record accounting); this bean completes the semantics. Generic home: internal/game (the click->tile->id resolution is ARPG-generic); Diablo keeps pcurs/PLR_MODE parity semantics (ADR-008).

## Acceptance criteria
- [x] TDD: REDs first (a click on an occupied tile resolves the id; an empty tile does not attack; the resolution is pure + deterministic).
- [x] The production resolution replaces any scripted id-attack in the tape path (the goal3 scripted attack stays for unit tests; the DEMO path uses tile resolution).
- [x] Trace-hash determinism proven with a resolved-attack stream.
- [x] Upstream resolution semantics cited (the click->monster rule + its corner cases as hand-derived tests).

## Libraries
stdlib only.

## Skills for coder
- ~/.agents/skills/ponytail/SKILL.md
- ~/.agents/skills/coding-rules/SKILL.md
- ~/.agents/skills/go-dev/SKILL.md
- ~/.agents/skills/go-tests/SKILL.md
- ~/.agents/skills/tdd/SKILL.md
- ~/.agents/skills/port-parity-testing/SKILL.md
- ~/.hermes/skills/dev/devilutiongo-lane-ops/SKILL.md

## Triage
Filed by the parent 2026-11-29 after the #97 drill: uc44 box 5 needs tape-true input resolution (the goal2 slice B replay stopped at command accounting).

## Acceptance criteria (goal5 triage 2026-11-29 — replaces prior ACs; VERBATIM)


- [x] TDD first: PoW carries the RED run for REDs D1-D6.
- [x] **Premise correction recorded in the bean:** the resolution is `TrySelectMonster`'s SEVEN-offset probe
      (cursor.cpp:69-92) gated by `IsTileLit` and the monster's `selectionRegion`, NOT the clicked tile alone
      and NOT `M_TryM2MHit`; `TrySelectPixelBased` is a no-op under demo playback (cursor.cpp:256-262), so no
      sprite data is on the path.
- [x] The probe visits tiles in the upstream order and `flipflag` (from `ShiftToDiamondGridAlignment`) changes
      which of each `{2,1}/{1,2}`, `{1,0}/{0,1}` pair is probed — RED D1 shows the two flags select different
      monsters.
- [x] An unlit tile's monster is not selected; a dead, hidden or player-minion monster is not selected; when
      nothing is selected the verb row is `KindMouseWalk` to `cursPosition` (REDs D2-D3).
- [x] The verb row is `LeftMouseCmd`'s dungeon branch through the EXISTING `controls.MousePathAction` bridge
      (no second decision core): monster+no-shift → `KindMouseAttack{B:0, C:id}`; shift → the tile attack;
      item under hand beats monster (RED D4). The command words are the bridge's (`inputbridge/mousepath.go`).
- [x] The camera is an injected seam (`tilemap.View` + the two `AlterMousePositionViaPlayer` adjustments); the
      sim owns no scroll offset; `TileAt`'s host-owned contract (click.go:14-16) is fulfilled for the replay by
      the harness, not by a global.
- [x] The real `demo_0.dmo.hex` replays with the resolver wired: all 329 button-downs resolve to a `Cursor`; the
      `(monster selected)` histogram is committed as `internal/testdata/demo/demo_0.cursor_stats.tsv` with a
      header stating it is a self-consistency pin of the resolver (scripted monster positions), not a parity
      claim; the trace hash is stable across two fresh kernels (RED D6).
- [x] A held button with an Attack/AttackMonsterTarget/Walk action keeps its target (`CheckMouseHold`) and the
      previously-selected-monster sticky pass (`pcurstemp`) is ported (RED D5).
- [x] The goal3 capstone's scripted `Monster: id` is REPLACED in the DEMO path by the resolver; the unit path
      (explicit id) stays for the level-up oracle (its 44-kill literal must still pass unchanged).
- [x] Deviations recorded: the hit applies on the click tick (the hero does not walk to the monster — C2's
      bean); the camera for the tape is scripted until the presenter supplies a real `View` per frame.
- [x] **STAYS OPEN (named):** C1 (load `spawn_0.sv`), C2 (hero destination actions), C3 (RNG decision), C4
      light half (vision in the session) — uc44 box 5 remains blocked on these four, in that order.


## Triage
PROMOTE-BOTH by the goal5 combined triage (task-g5-triage-brainer, 2026-11-29): one wave feat/monster-ai-and-cursor with devilGo-mhw0; premise corrections recorded above; full spec .hermes/lane/goal5/triage.md.



## Proof of Work (goal5 slice D + fix D5, parent-verified 2026-11-29)

- f3e4300: the seven-offset selection probe (cursor.cpp:69-92) in internal/game/cursor.go over an injected Lit/Region view + selectionRegion; TrySelectPixelBased no-op under demo playback (cursor.cpp:256-262 cited); demo_0.cursor_stats.tsv committed from the tape.
- Fix 2c55ba4: the verb row collapsed to ONE decision core (the review's duplicate-core defect) and the resolver ON the demo path (game.DemoReplay; the residual wording nuance recorded).
- REDs D1-D6 verbatim in the wave log; the fix's RED-when-reverted included; re-review APPROVE.


## CLOSE-AUDIT (closure-audit-campaign, 2027-01-01, HEAD 1d42a22): CITE-STALE

PoW cites internal/game/cursor.go; the code shipped and lives as internal/game/cursor/resolve.go.
