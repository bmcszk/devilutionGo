---
# devilGo-vwvy
title: 'Hero destination actions: MakePlrPath, walkpath stepping, DoAttack and PickupItem at the action frame (CMD_ATTACKID / ACTION_PICKUP are not instant)'
status: todo
type: task
priority: high
created_at: 2026-12-01T21:49:30Z
updated_at: 2026-12-03T23:04:53Z
parent: devilGo-nxxo
blocked_by:
    - devilGo-6yim
    - devilGo-33ku
---

## Goal
Upstream hero actions are DESTINATION-based: MakePlrPath builds the walk path, walkpath steps per tick, DoAttack/PickupItem fire at the ACTION FRAME (CMD_ATTACKID / ACTION_PICKUP are not instant). Root cause: a tape click beyond one tile is dropped by the gate (StepReach = 1, gate.go:20/:119-122); the attack is instant (attack.go:44-50) with no StartAttack/action frame (player.cpp:779-857); Player.Walkpath/DestAction/AnimInfo are unwritten fields; ProcessPlayers() is empty. Blocked by wave 1 (the trajectory oracle starts from the loaded hero) and by the pass-order correction.; this bean lands the hero-side destination semantics the tape needs. Upstream pin e1ad0c2b6 (player.cpp/controls.cpp), triage .hermes/lane/goal6/triage.md. Needs its own research pass before todo.

## Acceptance criteria

Root cause: a tape click beyond one tile is dropped by the gate (`StepReach = 1`, gate.go:20,
:119-122); the attack is instant (attack.go:44-50) with no `StartAttack`/action frame
(player.cpp:779-857); `Player.Walkpath/DestAction/AnimInfo` are unwritten fields; `ProcessPlayers()`
is `{}`. Blocked by wave 1 (the trajectory oracle starts from the loaded hero) and by the pass-order
correction (ruling in §wave shape).

- [ ] TDD first: RED per slice 2a–2c in the PoW; every literal hand-derived from the class row
      (`SwordShieldFrames 16`, `SwordShieldActionFrame 9`, `IdleFrames 10 × 4`, `WalkingFrames 8 × 1`)
      and the upstream frame rules (player.cpp:1791-1824, :792, :851) — never from Go output.
- [ ] **Pass-order correction landed:** `runGameTick` submits `KindProcessPlayers` and
      `KindProcessMonsters` BEFORE `runKernelPass` (the `ProcessInput` position, diablo.cpp:1526-
      1531); one pass per tick is preserved (ADR-018 law 3 — a probe that calls `Pass` twice for
      one tick returns nil the second time, kernel.go:52-55). Every landed oracle the move shifts
      is recorded OLD→NEW with the reason "per-tick verbs now precede the pass".
- [ ] `MakePlrPath` is 1:1 (player.cpp:3114-3130) over the golden-pinned `engine.FindPath`: an open
      corridor 5 east yields `walkpath == [E×5, -1…]`; `!endspace` (an attack approach) stops one
      short; a same-tile target writes nothing (`position.future == target` return, :3116).
- [ ] Walk stepping: a step's TILE moves on the animation's LAST frame (player.cpp:417-423) — 8
      ticks per step at `WalkingFrames 8 × ticksPerFrame 1`; the RED pins `tileX` at ticks
      0/8/16/24/32/40 for the 5-step path, `_pmode` walking then standing, `future == tile` after
      each `DoWalk`, `KindPlayerStep` per completed step and `KindPlayerModeChanged` per stance.
- [ ] `PlrDirOK`/`HandleWalkMode` (player.cpp:107-148): a blocked destination step leaves the
      hero standing (`SetPlayerOld`, no `future` move) and emits nothing (law 2).
- [ ] `SetPlrAnims` over the committed class row sets `_pAFrames 16 / _pAFNum 9 / _pWFrames 8 /
      _pNFrames 10 / _pHFrames 6 / _pBFrames 2 / _pDFrames 20` for the sword+shield hero (the
      reference's `InvBody 4/5`); the save block's `_*Frames` and `_pAFNum` words now come from the
      entity and `game.player._pBFrames/_pDFrames/_pHFrames/_pNFrames/numberOfFrames/ticksPerFrame`
      leave the diff.
- [ ] Attack is NOT instant: a click on an adjacent live monster sets `DestAction = ACTION_ATTACKMON`
      in the click's own pass; NO roll for 8 ticks; the hit roll (`PlrHitMonst` → the existing
      `settleAttack`, unchanged in body, on the vanilla stream) lands on tick 9 (`currentFrame ==
      _pAFNum-1 == 8`, player.cpp:792); `KindMonsterDied` on tick 9; stand on tick 16 (:851).
- [ ] A click from range 3 walks 2 steps (16 ticks) THEN attacks (9 ticks to the hit — 25 total);
      `CheckNewPath` converts the destination to `StartAttack` when both deltas are `< 2`
      (player.cpp:1116-1135) and clears the path.
- [ ] `CanChangeAction` (ported, controls/movement.go:200): a second attack before frame `_pAFNum`
      is refused; from `_pAFNum` on it chains with the `RepeatedAction` distribution
      (animationinfo.go:161-168) — the chained attack's frame count differs from a cold one and the
      RED pins both numbers.
- [ ] Pickup at the frame: `ACTION_PICKUPAITEM` when `x<=1 && y<=1` (player.cpp:1274-1283) → the
      owed `KindItemPickedUp` handler → `floor.Count()` 17→16, the hero's `InvList` grows (the
      landed inventory `InvGetItem`); the `_iRequest` guard refuses a second request.
- [ ] The gate's `RuleOutOfRange` retires for walk/move; `RuleNoPath` refuses a click no path
      reaches (law 6, no event).
- [ ] **THE TAPE PIN (2c):** `demo_0.dmo.hex` through a hydrated + action-wired session, 4853
      ticks, trace hash as a committed literal (a NEW oracle — first GREEN records it); then export
      → `DetailDiffEntry` → the differing set is EXACTLY the named-deviation set (every
      `game.monsters.*`, `game.levelSeeds.*`, object/corpse rows, the stores' stock rows). By name,
      ABSENT after this wave: `game.player._pmode`, `currentFrame`, `numberOfFrames`, `ticksPerFrame`,
      `_ptargx/_ptargy`, `destAction/destParam1/destParam2`, `futureX/futureY`, `tileX/tileY`,
      `oldX/oldY`, `lastX/lastY`, `walkpath`, `_pLightRad`, the `_*Frames` rows, `plractive`,
      `pfxnum`, `game.viewX/viewY` (the final hero tile is `(49,63)`).
- [ ] **Measured, then ruled:** whether the tape's 31 hits moved `_iDurability` (InvBody 6 = 7,
      InvList 1/2 = 17/19 are LOADED values). If they moved, `DamageWeapon` (player.cpp:483-522,
      `FlipCoin(30)`) is ported in 2b and the `item._iDurability/_iMaxDur` rows leave the diff; if
      not, it is recorded as deferred to the durability bean with the measurement.
- [ ] **Recorded deviations:** `AutoPickup` on walk arrival (player.cpp:440) deferred to the
      inventory bean; `talkMsg` attack→talk deferred (shareware-unreachable); `ACTION_OPERATE/
      DISARM/SPELL*` deferred to their beans.
- [ ] Sim-pure; gates as wave 1; `just parity` ok.
- [ ] `Estimate: 9h human dev` (2a 4 + 2b 4 + 2c 1). One wave, one PR, three commits; the coder
      is ONE run per slice (the `keep-on-going` four passes per slice).
- [ ] **STAYS OPEN after this wave (named):** the RNG-residual and level-gen rows ("World level
      init"); the stores' stock rows; `AutoPickup`; durability pending the measurement.

## Skills for coder
- ~/.agents/skills/coding-rules/SKILL.md
- ~/.agents/skills/go-dev/SKILL.md
- ~/.agents/skills/go-tests/SKILL.md
- ~/.agents/skills/tdd/SKILL.md
- ~/.agents/skills/port-parity-testing/SKILL.md
- ~/.agents/skills/ponytail/SKILL.md
- ~/.hermes/skills/dev/devilutiongo-lane-ops/SKILL.md

## Triage
Filed by the parent 2026-12-01 per the goal6 triage; NOT promoted — needs its own research pass (beans triage law).



## Findings 2026-12-03 (goal7 triage)

THE pass-order correction is THIS triage's structural ruling: runGameTick submits KindProcessPlayers and KindProcessMonsters BEFORE runKernelPass (the ProcessInput position, diablo.cpp:1526-1531); one pass per tick is preserved (ADR-018 law 3) — the coder must not re-choose it. Hand-derived frame literals: SwordShieldFrames 16, SwordShieldActionFrame 9, IdleFrames 10x4, WalkingFrames 8x1 (the class row + player.cpp:1791-1824/:792/:851). Durability: MEASURE first whether the tape's 31 hits moved _iDurability; if yes, DamageWeapon (player.cpp:483-522, FlipCoin(30)) ports in 2b; if no, record deferred. Named-deferred: AutoPickup on walk arrival (inventory bean), talkMsg attack->talk (shareware-unreachable), ACTION_OPERATE/DISARM/SPELL* (their beans).

## Libraries

- stdlib only (engine.FindPath and engine/animation are the repo's own)

## Estimate

9h human dev (2a 4 + 2b 4 + 2c 1). One wave, one PR, three commits.


## Triage

Delegated read-only brainer triage 2026-12-03 (task-g7-triage-brainer, model _brainer, sentinel TASK-G7-TRIAGE-DONE), full verdict .hermes/lane/goal7/triage.md: three waves ruled (import 7.5h -> vision 4h -> actions 9h), this bean's sections above are the triage's verbatim.
