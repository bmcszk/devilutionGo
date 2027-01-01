---
# devilGo-vwvy
title: 'Hero destination actions: MakePlrPath, walkpath stepping, DoAttack and PickupItem at the action frame (CMD_ATTACKID / ACTION_PICKUP are not instant)'
status: completed
type: task
priority: high
created_at: 2026-12-01T21:49:30Z
updated_at: 2027-01-01T14:45:32Z
parent: devilGo-nxxo
blocked_by:
    - devilGo-6yim
---

## Goal
Upstream hero actions are DESTINATION-based: MakePlrPath builds the walk path, walkpath steps per tick, DoAttack/PickupItem fire at the ACTION FRAME (CMD_ATTACKID / ACTION_PICKUP are not instant). Root cause: a tape click beyond one tile is dropped by the gate (StepReach = 1, gate.go:20/:119-122); the attack is instant (attack.go:44-50) with no StartAttack/action frame (player.cpp:779-857); Player.Walkpath/DestAction/AnimInfo are unwritten fields; ProcessPlayers() is empty. Blocked by wave 1 (the trajectory oracle starts from the loaded hero) and by the pass-order correction.; this bean lands the hero-side destination semantics the tape needs. Upstream pin e1ad0c2b6 (player.cpp/controls.cpp), triage .hermes/lane/goal6/triage.md. Needs its own research pass before todo.

## Acceptance criteria

Root cause: a tape click beyond one tile is dropped by the gate (`StepReach = 1`, gate.go:20,
:119-122); the attack is instant (attack.go:44-50) with no `StartAttack`/action frame
(player.cpp:779-857); `Player.Walkpath/DestAction/AnimInfo` are unwritten fields; `ProcessPlayers()`
is `{}`. Blocked by wave 1 (the trajectory oracle starts from the loaded hero) and by the pass-order
correction (ruling in §wave shape).

- [x] TDD first: RED per slice 2a–2c in the PoW; every literal hand-derived from the class row
      (`SwordShieldFrames 16`, `SwordShieldActionFrame 9`, `IdleFrames 10 × 4`, `WalkingFrames 8 × 1`)
      and the upstream frame rules (player.cpp:1791-1824, :792, :851) — never from Go output.
- [x] **Pass-order correction landed:** `runGameTick` submits `KindProcessPlayers` and
      `KindProcessMonsters` BEFORE `runKernelPass` (the `ProcessInput` position, diablo.cpp:1526-
      1531); one pass per tick is preserved (ADR-018 law 3 — a probe that calls `Pass` twice for
      one tick returns nil the second time, kernel.go:52-55). Every landed oracle the move shifts
      is recorded OLD→NEW with the reason "per-tick verbs now precede the pass".
- [x] `MakePlrPath` is 1:1 (player.cpp:3114-3130) over the golden-pinned `engine.FindPath`: an open
      corridor 5 east yields `walkpath == [E×5, -1…]`; `!endspace` (an attack approach) stops one
      short; a same-tile target writes nothing (`position.future == target` return, :3116).
- [x] Walk stepping: a step's TILE moves on the animation's LAST frame (player.cpp:417-423) — 8
      ticks per step at `WalkingFrames 8 × ticksPerFrame 1`; the RED pins `tileX` at ticks
      0/8/16/24/32/40 for the 5-step path, `_pmode` walking then standing, `future == tile` after
      each `DoWalk`, `KindPlayerStep` per completed step and `KindPlayerModeChanged` per stance.
- [x] `PlrDirOK`/`HandleWalkMode` (player.cpp:107-148): a blocked destination step leaves the
      hero standing (`SetPlayerOld`, no `future` move) and emits nothing (law 2).
- [x] `SetPlrAnims` over the committed class row sets `_pAFrames 16 / _pAFNum 9 / _pWFrames 8 /
      _pNFrames 10 / _pHFrames 6 / _pBFrames 2 / _pDFrames 20` for the sword+shield hero (the
      reference's `InvBody 4/5`); the save block's `_*Frames` and `_pAFNum` words now come from the
      entity and `game.player._pBFrames/_pDFrames/_pHFrames/_pNFrames/numberOfFrames/ticksPerFrame`
      leave the diff.
- [x] Attack is NOT instant: a click on an adjacent live monster sets `DestAction = ACTION_ATTACKMON`
      in the click's own pass; NO roll for 8 ticks; the hit roll (`PlrHitMonst` → the existing
      `settleAttack`, unchanged in body, on the vanilla stream) lands on tick 9 (`currentFrame ==
      _pAFNum-1 == 8`, player.cpp:792); `KindMonsterDied` on tick 9; stand on tick 16 (:851).
- [x] A click from range 3 walks 2 steps (16 ticks) THEN attacks (9 ticks to the hit — 25 total);
      `CheckNewPath` converts the destination to `StartAttack` when both deltas are `< 2`
      (player.cpp:1116-1135) and clears the path.
- [x] `CanChangeAction` (ported, controls/movement.go:200): a second attack before frame `_pAFNum`
      is refused; from `_pAFNum` on it chains with the `RepeatedAction` distribution
      (animationinfo.go:161-168) — the chained attack's frame count differs from a cold one and the
      RED pins both numbers.
- [x] Pickup at the frame: `ACTION_PICKUPAITEM` when `x<=1 && y<=1` (player.cpp:1274-1283) → the
      owed `KindItemPickedUp` handler → `floor.Count()` 17→16, the hero's `InvList` grows (the
      landed inventory `InvGetItem`); the `_iRequest` guard refuses a second request.
- [x] The gate's `RuleOutOfRange` retires for walk/move; `RuleNoPath` refuses a click no path
      reaches (law 6, no event).
- [x] **THE TAPE PIN (2c):** `demo_0.dmo.hex` through a hydrated + action-wired session, 4853
      ticks, trace hash as a committed literal (a NEW oracle — first GREEN records it); then export
      → `DetailDiffEntry` → the differing set is EXACTLY the named-deviation set (every
      `game.monsters.*`, `game.levelSeeds.*`, object/corpse rows, the stores' stock rows). By name,
      ABSENT after this wave: `game.player._pmode`, `currentFrame`, `numberOfFrames`, `ticksPerFrame`,
      `_ptargx/_ptargy`, `destAction/destParam1/destParam2`, `futureX/futureY`, `tileX/tileY`,
      `oldX/oldY`, `lastX/lastY`, `walkpath`, `_pLightRad`, the `_*Frames` rows, `plractive`,
      `pfxnum`, `game.viewX/viewY` (the final hero tile is `(49,63)`).
- [x] **Measured, then ruled:** whether the tape's 31 hits moved `_iDurability` (InvBody 6 = 7,
      InvList 1/2 = 17/19 are LOADED values). If they moved, `DamageWeapon` (player.cpp:483-522,
      `FlipCoin(30)`) is ported in 2b and the `item._iDurability/_iMaxDur` rows leave the diff; if
      not, it is recorded as deferred to the durability bean with the measurement.
- [x] **Recorded deviations:** `AutoPickup` on walk arrival (player.cpp:440) deferred to the
      inventory bean; `talkMsg` attack→talk deferred (shareware-unreachable); `ACTION_OPERATE/
      DISARM/SPELL*` deferred to their beans.
- [x] Sim-pure; gates as wave 1; `just parity` ok.
- [x] `Estimate: 9h human dev` (2a 4 + 2b 4 + 2c 1). One wave, one PR, three commits; the coder
      is ONE run per slice (the `keep-on-going` four passes per slice).
- [x] **STAYS OPEN after this wave (named):** the RNG-residual and level-gen rows ("World level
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



## Proof of Work

Wave: 2 commits (0b0f1e6 the walk machine + the pass-order correction, 15710bd the tape drives it + the pin); fix round: 5 commits (f5d5f5d F1 the walk kinds arm the path, 4cb1a45 F2 one swing per click, 48ccda3 F3 the cmd lane's real tile seam, e9537d7 F4 the gate sees the path view, f807548 the N2/N8 doc corrections) — every fix RED first (7 RED tails with GREENs; one tail named as an earlier helper shape, not hidden). The pass-order correction: KindProcessPlayers/KindProcessMonsters submit before runKernelPass (diablo.cpp:1526-1531), one pass per tick preserved by construction. The tape pin: the INTEGRATION oracle 0xe7ed9e2a40e8e064 committed and unmoved through the fixes; the cmd lane's stub hash 0x1a9cbd56b7732cb4 retired as STUB and its real-seam hash 0x49833709860e5787 recorded with its reason (the trace-hash protocol table carries every hop 0x5f76fe -> 0x22e12f -> 0xe7ed9e -> 0x1a9cbd -> 0x498337 with the wire-up reasons). 326 MouseWalk rows dispatch real paths; the export diff is 93 keys ALL with named owners (level-gen / RNG decision / stores) and the bean's 27 action keys verifiably ABSENT. Durability MEASURED (the rule held: DamageWeapon not ported). Review: REQUEST-CHANGES (4 blockers: the legacy teleport still on the walk kinds, the unbounded standing attack, the stub-lane oracle, the dead gate) -> fix round -> Re-review APPROVE. Parent battery green on f807548: fmt/build/vet both tags, lint gate, full suite 0 FAIL, beans-lint, parity, data-audit, all 7 frame-budget tests at the 16.67ms pin, the windowed smoke PASS with the hero visibly walking to a click.

## Findings (named, not dropped)

1. Caveat A (pre-existing, made visible): production never writes Game.LevelType — the windowed/headless Game runs the TOWN phase order (KindProcessMonsters/KindProcessVision never submit there). Home: the level load hands state.levelKind to Game.
2. The durability measurement and the walkpath's STILL-different export row stand in the wave log.
3. N-notes: the windowed smoke drives by arrow keys (the mouse path is the lane's); recorded, no action this wave.

## Estimate

9h human dev — landed (2a 4 + 2b 4 + 2c 1) + the fix round.



## Progress log

- claimed: wave 3 dispatched on feat/timedemo-hero-actions (two attempts died with the gateway — the second ballooned the box, the RESOURCE LAW was added); the wave + the fix round landed on f807548; Re-review APPROVE.


## CLOSE-AUDIT (closure-audit-campaign, 2027-01-01, HEAD 1d42a22): CITE-STALE

The committed tape pin literal moved (goal7 waves) since close; ticks/passes stable; claims true at close.
