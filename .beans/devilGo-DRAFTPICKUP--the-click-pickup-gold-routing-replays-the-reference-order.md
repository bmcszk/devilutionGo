---
# devilGo-DRAFTPICKUP
title: the click-pickup gold routing replays the reference order
status: todo
type: task
priority: high
tags:
    - plan:task
    - oracle
created_at: 2026-12-31T00:00:00Z
updated_at: 2027-01-02T14:36:45Z
parent: devilGo-nxxo
blocked_by:
    - devilGo-hij1
---

-BEGIN -->
# The click-pickup gold routing replays the reference order

## Problem (measured)

The reaim wave (commit 340c35d on feat/timedemo-reaim) moved the replayed gold DOWN: 118 -> 100 while the
reference save holds 226. The reference's +126 gold is ONE pile (seed 3636341, topped off, no new stack draw),
collected by click pickups (the recording has autoGoldPickup OFF, option byte 3 = 0). Earlier clickpick-era
probe: 293 resolved presses = 74 attack / 4 object / 215 walk / 0 pickup (pre item-landing fix); the
walkarrival probe measured 4 MousePickup after it. At the gold presses (ticks 3719-3748 in the clickpick log)
the port's clicks resolved to monster 48 (attack priority) or to a walk.

## Root cause (triaged 2026-12-31, read-only research at upstream pin e1ad0c2b6)

Upstream chain for a mouse click (all at the pin):
- `ProcessInput()` diablo.cpp:222-243 runs `CheckCursMove()` (:239) -> `plrctrls_after_check_curs_move()` -> `RepeatPlayerAction()` every frame BEFORE the event loop (:909-913) fetches the next press.
- `CheckCursMove()` cursor.cpp:902-925: panel shift (:664-672, x +- width/4 when a side panel is open and `CanPanelsCoverView()`, which is TRUE at 640x480), walking compensation (:699-723), diamond snap (:759-776), `CheckMouseHold` (:784-796), then `CheckCursorActions` (:855-897): priority monster -> `TrySelectPlayer || TrySelectObject || TrySelectItem`.
- `CheckMouseHold` cursor.cpp:784-796: a held button retains the previous target after Walk (not after None/Attack/Spell) and does NOT re-run `TrySelectItem`.
- `TrySelectItem` cursor.cpp:222-252 (the gold branch): offsets `{1,0}`/`{0,1}` Middle -> `{0,0}` Bottom -> `{1,1}` Middle, each gated by `Items[id].selectionRegion`.
- `LeftMouseCmd` diablo.cpp:266-316 (THE verb row): `pcursitem != -1 && pcurs == CURSOR_HAND && !bShift` -> `CMD_GOTOAGETITEM` beats the monster; `pcursitem == -1 && no object/monster/player` -> `LastPlayerAction = Walk; CMD_WALKXY`. Walk happens exactly when pcursitem is -1 at the press.
- Consumer: msg.cpp:1513-1523 `OnGotoAutoGetItem` paths to the ITEM tile and arms `ACTION_PICKUPAITEM`; player.cpp:1284-1292 fires `CMD_REQUESTAGITEM` only when `x <= 1 && y <= 1 && pcurs == CURSOR_HAND`. Auto gold (qol/autopickup.cpp:44-47) is option-gated and OFF on this tape.
- `plrctrls.cpp` is the gamepad path (`Interact()` :508-538, `CtrlUseInvItem` tail :2545-2570); it does not run for a mouse tape.

The port's chain is 1:1 on every routing link:
- verb row: `internal/diablo/controls/mousepath.go:152-156` (`in.Item != -1 && in.Cursor == CursorHand && !in.Shift` -> `SendPickup`), pinned by `internal/diablo/inputbridge/verbrow_test.go` row "item under the hand beats the monster";
- item probe: `internal/game/cursor/resolve.go:322-345` `selectItem`, same four offsets and regions; `state_probe.go:59-72` `ItemAt` reads `Occupancy.Item` and the item's `SelectionRegion`;
- landing: `internal/game/items/process.go:12-24` = items.cpp:3798-3802 (SelectionRegion Bottom on the last drop frame);
- hold retention: `internal/game/cursor_chain.go` `resolveFramePixel` held branch = `CheckMouseHold` (Walk/Operate retain; an item click sets action None so the cursor re-resolves);
- click ordering: `internal/game/demo.go:214-237` `MouseButton` -> `pointer.Button(down)` -> `bufferClick` -> `ClickRouter.Command` -> `tracker.Click` reads the LAST frame's resolved cursor, which matches upstream (the press reads the previous frame's CheckCursMove).

So the routing has no defect. `Item == None` at a gold press happens only because: (a) the press was panel-swallowed, (b) the button was still held after a Walk (upstream-faithful, no re-resolve), (c) the pile's SelectionRegion was 0 (the clickpick fix closed this), or (d) the hero tile or panel flag differs from the reference's at that tick, so the hero-relative probe centred one tile off (monster 48 won the priority pass; the other presses hit an empty tile). Cause (d) is live: the trajectory after P+A+B+C is closer to the reference (end-tile Chebyshev 12 -> 8, survivors 87/88, survivor moves 12 -> 3) but stands on a different tile at the gold ticks, and the item probe needs the hero ADJACENT to the pile on the press tick. The 118 -> 100 drop is the lane-ops "fidelity fix upstream of a headline metric" case: P is upstream-faithful (control_panel.cpp:84-94) and is never reverted to restore 118.

Question 2 (id79, seed 1428992627): independent. id79 is a reference survivor whose live tile is {39,77} vs ref {36,80}; its 3 move events are at ticks 3043/3086/3122 (before the gold presses) and are its own AI moves. A neighbouring monster cannot move the item probe's tile; it can only win the priority pass, which monster 48 did. id79 and the missed gold share ONE owner: the hero's tile per tick.

Question 3: measurable against the oracle only with a per-press census beside it. The oracle instruments (kills, exp, gold, end tile, survivor rows, alive reference-killed list, `KindItemPickedUp`, `commandsOf(KindMousePickup)`) move with the fix; WHY a press resolved as it did needs the clickpick Slice 1 probe harness re-run, which AC 1 requires as a committed census.

Full verdict with cites: `.hermes/lane/goal7/pickup-triage-result.md`.

## Original draft (kept for history)

<details><summary>the draft as filed</summary>

Suspected mechanism: the reference tape's clicks that land on gold piles resolve as pickup commands upstream (plrctrls.cpp the pickup branch), but the port's cursor routing walks instead (the held-target cursor or the main-panel gate eats them), or picks at the wrong tile (the tile mismatch id79).

Questions: Which upstream function decides walk vs pickup on a gold-pile click, and what does the port's equivalent lack? Does the id79 tile mismatch (seed 1428992627) cause the missed pickups, or is it independent? Is the fix measurable against the oracle alone (gold toward 226 with no comparator weakened)?

</details>

## Scope

One task, two slices, one worker run, cut from the reaim branch (the P+A+B+C chain must be the baseline; on master the baseline is kills 21 / gold 118 / end {37,67} and the numbers below are wrong):
1. Probe slice (measure-first, no production edit): the gold-press census of AC 1, reusing the clickpick Slice 1 harness shape (throwaway integration test over the live-boot replay).
2. Fix slice: the smallest upstream-faithful piece(s) the census names (the alive reference-killed ids' owner: 9,20,45,53,54,57,59,64,91; or the object-operate ghost offset named in the liveboot oracle owners), each landed ALONE, measured, kept only under the u3sm guard; a piece that regresses is REVERTED and recorded (the reaim matrix rule).

Out of scope (named residual, not this bean): the inventory held-item UI (CheckInvCut/CheckInvPaste/HoldItem/auto-equip), which owns the reference's Buckler HoldItem and is an inventory click, not a gold click.

Estimate: 6h human dev

## Acceptance criteria

- [ ] Probe census committed: an integration probe replays the live-boot tape and logs, for every left press whose compensated pixel lands on a floor-gold cell, the tick, hero tile, inventory flag, resolved cursor (tile/monster/item), raised command kind, and cause class (a panel-swallowed / b held-after-walk / c region 0 / d hero-or-panel offset); the census counts sum to the number of gold-cell presses and are appended to the wave log BEFORE any production edit.
- [ ] Cause (c) is zero on the landed tree: every dropped gold pile has `SelectionRegion != 0` once `AnimFlag` is false at the tick of each gold press, asserted from the probe.
- [ ] The pickup count is re-measured: `commandsOf(KindMousePickup)` over the live-boot replay and the `KindItemPickedUp` event count are recorded in the wave log (walkarrival measured 4 pickups; the measured number is stated, whatever it is).
- [ ] At least one gold-cell press that resolved to walk or attack on the baseline resolves to `KindMousePickup` on the landed tree, proven by the census before and after on the SAME tick ids (the tick list is in the log).
- [ ] Replayed gold moves toward 226: `liveBootReplayGold` is re-pinned to the measured value strictly greater than 100 (the exact number is in the PoW); gold is never raised by enabling the auto-gold option (`tapeAutoGoldOption` stays the tape's byte 0).
- [ ] Counts stay exact: `liveBootKills`, `liveBootReplayedExp`, `liveBootReplayLevel`, `liveBootEndTileX/Y`, `liveBootMatchedSurvivors`, `liveBootSurvivorModeMatches`, `liveBootSurvivorHPMatches`, `liveBootSurvivorTileRefMatches`, `liveBootSurvivorTileBootMatches`, `liveBootSurvivorMoveEvents`, `liveBootMonsterMoveEvents` and the kill-row comment are re-measured and re-pinned to the new measured values, each beside its measurement; `TestLiveBootOracleHeroEntryIsByteEqual` passes with every `liveBootHeroClasses` count re-measured.
- [ ] u3sm guard holds on the landed tree: `liveBootKills >= 21` AND `liveBootOverkilledSurvivorSeeds` is a subset of [987078610] (equal to or shorter than that one-element list).
- [ ] No comparator weakened: `tapePinTraceHash` / `tapePinPasses` / `tapePinGameTicks` move only through a recorded protocol row with passes and game ticks unchanged at 4853/4853; `oracleDiffEntryOwners` gains no row; the drops-parity tsv is regenerated through its test's own decoders if the item state shape moved (provenance line added, no hand edit); a grep confirms no `>=` was widened and no `wantMissing` was loosened.
- [ ] Every landed production piece has a RED-first committed test that failed on the pre-fix tree (RED tail in the log) and a live production consumer in the same wave; a probe-only surface is stated as such in the PR body.
- [ ] Trace-hash hop protocol followed: the reference-boot pin moves only with a protocol row; the live-boot hash is re-measured and recorded, not pinned.
- [ ] Gates on the touched packages: gofmt -l empty, go vet rc 0, scripts/lint.sh 0 issues, the touched packages' tests green (tails in the PoW); the comment law holds (one short line per new comment; cites in the wave log only).
- [ ] Every input that succeeded before still succeeds: the existing pins in `internal/game/cursor`, `internal/game/click_resolved_test.go`, `internal/diablo/inputbridge/verbrow_test.go` and `internal/game/player/pickup_test.go` stay green and unchanged.

## Skills for coder

- `~/.agents/skills/go-dev/SKILL.md` - read fully BEFORE acting; Go rules for the fix slice (error wrapping, no bool-flag params, table-driven tests)
- `~/.agents/skills/go-tests/SKILL.md` - read fully BEFORE acting; the RED-first shape and the census probe as a fluent given/when/then test
- `~/.agents/skills/coding-rules/SKILL.md` - read fully BEFORE acting; intent functions, minimal diff, the comment law
- `~/.agents/skills/port-parity-testing/SKILL.md` - read fully BEFORE acting; fixture discipline, pin from measured bytes, no comparator weakened
- `~/.agents/skills/ponytail/SKILL.md` - read fully BEFORE acting; smallest-change law for the fix slice (the triage's smallest upstream-faithful piece)
- `~/.hermes/skills/dev/devilutiongo-lane-ops/SKILL.md` - read fully BEFORE acting; the cross-wave guard (measure-first, revert-and-record), the trace-hash hop protocol
- `~/.hermes/skills/coding-rules-notes/SKILL.md` - user amendments, read with coding-rules

## Libraries

- `github.com/hajimehoshi/ebiten/v2` - indirect via the render surface only; no direct use expected
- Go stdlib only for the probe and tests (`testing`, `slices`, `maps`, `encoding/binary`)
- No new dependency; a substitution is a defect (AGENTS.md dependency authority)

## Triage

- 2026-12-31 triaged read-only by the research brainer (run task-g7-pickup-triage-brainer, the pick-routing triager); verdict and cites in `.hermes/lane/goal7/pickup-triage-result.md`. Promoted draft -> todo. Parent devilGo-i56j kept. Baseline for every number: the reaim tree (commit 340c35d), kills 22 / exp 1689 / gold 100 / end {48,55} / overkilled [987078610].



## Wave note (the pickup wave, 2026-12-31)

The census slices ran; the fix-slice ACs are honestly NOT met on this
tree: no owned-file piece both kept the u3sm guard and moved the gold.
Findings: the tape has exactly ONE gold-cell press (tick 3720, class d -
the pile landed in tick 3719's post-pass after the frame cursor
resolved); the reference save keeps that same pile UNPICKED at {65,77},
so that press is upstream-consistent; the reference gold +126 came from
other piles on a different trajectory. Eleven candidates measured and
reverted (two over-guard leads recorded: the weapon-type wire gave gold
113 but kills 20 + a gained overkill id; the monster-attack HeroView
gave kills 24 but a gained overkill id). Blocked on the trajectory
owner OUTSIDE this wave's file set. Owner bean filed next.

## Census probe (parent, 2027-01-02)

This bean's committed probe slice is the id4 dormancy census:
internal/integration/liveboot_id4_census_test.go (TestLiveBootID4DormancyCensus,
variant switch DG_ID4_CENSUS_VARIANT=hero-target); run it after each landed piece -
a piece lands only under the u3sm guard with the census still green. Owner
precision (review R-A): the id4 owner is object id 0, base tile {48,71}, otype 48
(OBJ_SARC), Var1=8, Var2=4; the census's arming/operate rows give the press tick,
cursor tile, hero tile, object id and Var1/Var2 for each interaction. The t3355
gold at {47,74} came from object 124 (base tile {48,75}, Var1=2, Var2=0) - a
Var1<=2 item drop, not a skeleton sarcophagus (the census's object-spawn
identity AC).
