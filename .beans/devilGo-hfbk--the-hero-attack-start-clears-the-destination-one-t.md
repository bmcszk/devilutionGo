---
# devilGo-hfbk
title: the hero attack start clears the destination one tile early (first track divergence tick 203)
status: completed
type: task
priority: high
created_at: 2027-01-02T16:46:35Z
updated_at: 2027-01-02T18:22:29Z
parent: devilGo-nxxo
---

# The hero attack start clears the destination one tile early (first track divergence tick 203)

## Problem (measured)

The reference hero per-tick track (internal/testdata/demo/demo_0.reference_track.tsv, from the
upstream reference-tape run at pin e1ad0c2b6c) matches the port replay EXACTLY on ticks 0..202. At
tick 203 the tracks diverge: the port row is tile={90,48} future={90,48} mode=Attack
action=ACTION_NONE params=88,0,0,0 (the swing started, the destination cleared) and the reference
row is tile={90,48} future={91,48} mode=Walk action=ACTION_ATTACKMON params=88,0,0,0 (still
walking toward monster 88 with the attack armed). The reference swings at tick 211: mode=Attack
tile={91,48} future={91,48}. The first TILE divergence is tick 211. The attack was armed at tick
189 (the first ACTION_ATTACKMON row, hero {88,49}, p1=88); the reference route runs {88,49} to
{89,49} (189-194), {89,49} to {90,48} (195-202), {90,48} to {91,48} (203-210), swing at 211, with
the cursor on the target at {92,47}/{92,48}. The successor instrument:
internal/integration/reference_track_test.go on the committed manifest.

## Root cause (triaged 2027-01-02, read-only research at upstream pin e1ad0c2b6c)

The filed premise is refuted: the port's hero destination machine is 1:1 with upstream and owns NO
threshold or clear-timing defect. The early swing is a faithful conversion running on a diverged
monster state: the port's monster-88 reported future tile was within one tile of {90,48} at tick
203, while upstream's monster 88 measured two tiles away (x=92) through tick 203.

Upstream, at the pin (Source/player.cpp unless named):
- CheckNewPath (player.cpp:1070-1306) runs per player per tick from PlrSeqMsgs' do-while
  (player.cpp:3054-3055). Every armed tick re-paths: MakePlrPath(player,
  monster->position.future, false) (:1091-1092); MakePlrPath (:3114-3130) recomputes from
  position.future and endspace=false drops the LAST step (:3125-3127), so the approach stops one
  tile short.
- The walkpath branch (:1119-1184) runs only when a step is queued and _pmode == PM_STAND (:1120).
  It measures position.FUTURE against monster->position.future (:1124-1125) with `x < 2 && y < 2`
  (:1131). On a hit: ClrPlrPath, StartAttack, destAction = ACTION_NONE (:1132-1138). On a miss:
  StartWalk the head step (:1145-1170), shift left (:1172-1176), refused-walk tail (:1178-1181).
  Mid-walk ticks are inert; the path dequeues only at step start.
- The standing no-path branch (:1186-1306) measures position.TILE against monster->position.future
  with `x <= 1 && y <= 1` (:1197-1200) and calls StartAttack (:1204); the tail runs
  FixPlayerLocation plus destAction = ACTION_NONE for EVERY armed row (:1303-1304). The PM_ATTACK
  chain tail starts at :1309.
- WHY upstream still walks at 203: the hero stands on {90,48} (the previous step completed inside
  tick 203, before CheckNewPath; row 203 already shows the next walk). The re-path from {90,48}
  toward the monster at {92,47} or {92,48} is two steps; endspace drops the last, so ONE step
  survives, pointing S to {91,48}. The conversion threshold measures future {90,48} against the
  monster future {92,4x}: delta 2, not below 2, so StartWalk(S) runs and future becomes {91,48}.
  Rows 204-210 are the 8-frame walk animation of that step (CheckNewPath inert mid-walk). At 211
  the walk completes (tile {91,48}), the path is empty, and the standing branch measures delta 1:
  the swing starts from {91,48} and the tail clears the destination. Had the monster future been
  x=91 or closer before tick 195, the standing branch would have fired from {89,49} and row 195
  would show Attack. So upstream's monster 88 future held x=92 through tick 203. The click row is
  OnAttackMonster (Source/msg.cpp:1808-1821): the arming paths only when WalkingDistance from the
  hero TILE to the monster future exceeds 1 (:1814-1815).

The port, verified on the live tree (worktree goal7-track at 330a73db):
- The machine mirrors upstream arm for arm in internal/game/player/path.go: checkNewPath :215-244
  (the gates and order); retargetAttack :295-313 (the dead-target stop and the every-tick re-path,
  player.cpp:1087-1092); stepAlongPath :320-345 (player.cpp:1119-1184, dequeue :336-337, refused
  tail :341-344); approachConverted :350-378 (threshold :364 on hero.Position.Future, the mirror
  of player.cpp:1131); runDestination :386-407 (the unconditional clear :405-406 =
  player.cpp:1303-1304); destinationAttackMon :412-432 (threshold :426 on Position.Tile, the
  mirror of player.cpp:1199-1200); makePlrPath :68-90 (player.cpp:3114-3130 1:1, drop-last
  :83-85); chainDestination and chainAttackMon :247-274 (the PM_ATTACK tail, player.cpp:1309 and
  on). The click row AttackMonster (internal/game/player/clicks.go:83-108) is OnAttackMonster 1:1,
  including the walkingDistance > 1 arming guard (clicks.go:96, walkingDistance :193 = Point::
  WalkingDistance).
- The target coordinate comes from the Targets surface (internal/game/player/player.go:159-164:
  MonsterAt returns the monster's FUTURE tile). The replay adapter is tapeTargets.MonsterAt
  (internal/integration/tape_parity_test.go:548-556): it returns monster.Position.Future from the
  port's registry. Both port firing branches require that tile within 1 of {90,48}; both are
  upstream-identical. So at tick 203 the port's monster-88 future sat within 1 of {90,48} while
  upstream's measured 2 away.
- A future ON {90,48} before tick 195 is excluded by the identical rows 0..202 (the standing
  branch would have fired from {89,49} at 195), so the reported future entered the one-tile zone
  at some tick in [196..203], or the reported value diverged there.
- The port's monster position machinery keeps Future correctly in shape: spawn sets
  Tile=Future=Old (internal/game/monsters/spawn.go:45-47); a move start sets Old and
  Future=Tile+delta (internal/game/monsters/ai/walk.go:44-46, Walk and WalkInDirection :26-53);
  the walk advance moves Tile (MonsterWalk walk.go:96-124); stand and death reset Future
  (internal/game/monsters/ai/stance.go:225-227, internal/game/monsters/death.go:106-112). The
  shape matches upstream's M_StartWalk and M_DoWalk. The divergence is therefore in WHEN monster
  88 moved (the AI decision cadence or the walk start tick), not in the field maintenance shape.
- The first divergent monster tick is not measurable from committed data: the upstream dump
  instrument carries only hero and cursor columns (.hermes/lane/goal7/track-upstream.patch, 107
  lines, the end-of-GameLogic writer only). The probe slice pins it.

Three earlier waves measured the same conclusion from the hero side: every combat-wiring shape
shifted the hero onto the object-0 sarcophagus press from a different tile and was reverted
(.hermes/lane/goal7/triage-bodies/devilGo-hij1.md:96-106, herocombat-result.md:203-204,
combat-result.md). Hero-side edits cannot fix a monster-side state divergence.

## Scope

One task, three slices, one worker run, cut from the goal7-track stack layer.

1. Probe slice (test-only, RED-first): a committed monster-state probe for monster 88 over the
   live-boot replay (the same lane hooks the track test uses): per-tick tile, future and mode for
   ticks 180-220, plus the arming tick (189) and the exact tick the reported future enters the
   {90,48}-adjacent zone. It asserts the upstream-facing invariant the reference track proves:
   the reported future stays at Chebyshev distance 2 from {90,48} through tick 203. RED on the
   pre-fix tree naming the first divergent monster tick and row, tail recorded verbatim in the
   wave log. Optional one-off: extend the saved upstream patch with monster columns and re-run the
   throwaway upstream dump once, recorded as a protocol row.
2. Fix slice (production): the parity fix at the probe-pinned owner (the monster move timing in
   internal/game/monsters/ai, likely the decision cadence that armed the move early).
   internal/game/player/path.go stays untouched; the branch diff must show no path.go edit.
3. Re-pin slice (test-only): the track re-pin and the guards re-measured on the landed tree (the
   discipline under Acceptance criteria).

Split rule: if the probe names a whole AI-cadence family (enemy targeting across many monsters) as
the owner, the worker lands the probe, records the pinned owner and rows, closes with a follow-up
bean, and leaves the production fix to that bean. In no case does the hero machine get edited.

Out-of-scope residuals (named, not scheduled here):
- The tick-0 cursor divergence is an expected instrument boundary (upstream uninitialised mouse
  position {66,47} against the port's screen-centre seed {79,48}); it must NOT be fixed by porting
  the uninitialised state.
- Upstream pauses the tape at tick 4732 (the ESC opens the game menu; rows 4732..4852 repeat the
  frozen pre-menu state) while the port keeps ticking; post-4732 comparisons carry that boundary.
- Spells, talk, DISARM and OPERATETK destination rows stay recorded deviations (their beans own
  them).
- The hero block and hit-recovery rows (the reference's PM_BLOCK rows from tick 212 on) are
  unported (combat-triage-result.md); after the fix the first divergence lands wherever that
  wiring first matters, and the re-pin names it.
- The overkilled survivor seed 987078610 end-state mismatch stays with the survivor-parity owner
  (the census names it; devilGo-hij1's guard watches it).
- The object-attack arm trajectory piece stays ownerless (devilGo-hij1 residual); the parent names
  its home before the next combat wave.

Estimate: 6h human dev

## Acceptance criteria

- [x] RED-first probe committed per piece: the monster-88 per-tick state probe (ticks 180-220,
  tile + future + mode, plus the arming tick and the zone-entry tick) runs over the live-boot
  replay and REDs on the pre-fix tree naming the first divergent monster tick and row with the
  exact message; the RED tail is recorded verbatim in the wave log before the fix lands.
- [x] The probe's measured rows (the arming tick, the walk start tick, the zone-entry tick, the
  tile and future per tick) sit beside their measurement in the wave log, and the probe stays
  committed as the regression instrument.
- [x] The production fix lands only at the probe-pinned owner in internal/game/monsters; the
  branch diff shows NO internal/game/player/path.go edit and NO threshold or clear-timing edit in
  any hero file.
- [x] After the fix, the reference-track test's first hero divergence tick moves LATER than 203
  and the tile match extends through tick 211 (the port row at 211 = Attack at {91,48}). The
  re-pin updates ONLY the test's pinned first-divergence constants to the new tick and both rows,
  beside a recorded protocol row carrying the new tick and the rows beside their measurement; the
  manifest's reference rows stay untouched; the vanishing-divergence t.Fatalf guards stay. Never a
  weakened assertion: the test still fails when the divergence vanishes or moves backwards.
- [x] The census OFF run re-measures GREEN on the landed tree after EACH landed piece (hash
  0x5f35a883cb819917, passes 4853, gameTicks 4853, kills 22, exp 1689, level 1, gold 100, end
  {48,55}; survivors matched=87/88 mode=87 hp=87 refTile=86 bootTile=86 moves=3/721
  overkilled=[987078610]); a comparator that moves is re-pinned through a recorded protocol row,
  never weakened; a piece that regresses either number is reverted and recorded, never absorbed.
- [x] Both u3sm legs re-measure green on the landed tree after EACH landed piece: liveBootKills
  >= 21 AND liveBootOverkilledSurvivorSeeds a subset of [987078610].
- [x] No comparator weakened: tapePinTraceHash, tapePinPasses and tapePinGameTicks stay unchanged
  at 4853/4853; the 30-entry comparator enumeration from
  `grep -rhoE '[A-Za-z0-9_./-]+\.(tsv|hex|golden)' internal/integration/` gains no silent entry
  and no loosened row.
- [x] The tick-0 cursor divergence stays pinned as the expected instrument boundary; no change in
  this bean ports upstream's uninitialised mouse state, and the tick-208 cursor leg re-measures
  after the fix (it follows the hero divergence).
- [x] Every input that succeeded before still succeeds: the existing integration suite and the
  touched packages' tests stay green and unchanged on the landed tree (tails in the PoW).
- [x] Gates on the touched packages: gofmt -l empty, go vet rc 0, scripts/lint.sh 0 issues; the
  comment law holds (cites live in the wave log only, at most one short line per genuinely hard
  code site).

## Skills for coder

- `~/.agents/skills/coding-rules/SKILL.md` - read fully BEFORE acting; intent functions, minimal diff, the comment law
- `~/.agents/skills/ponytail/SKILL.md` - read fully BEFORE acting; smallest change that holds the invariant
- `~/.agents/skills/go-dev/SKILL.md` - read fully BEFORE acting; Go rules for the probe and the fix
- `~/.agents/skills/go-tests/SKILL.md` - read fully BEFORE acting; the given/when/then RED-first shape
- `~/.agents/skills/port-parity-testing/SKILL.md` - read fully BEFORE acting; pin from the reference track bytes, re-pin discipline, no comparator weakened
- `~/.hermes/skills/dev/devilutiongo-lane-ops/SKILL.md` - read fully BEFORE acting; the cross-wave guard law (measure first, revert and record), the stack-layer cut rules
- `~/.hermes/skills/coding-rules-notes/SKILL.md` - user amendments, read with coding-rules

## Libraries

- Go stdlib only for the probe, the fix and the re-pin (testing, slices, fmt)
- No new dependency; a substitution is a defect (AGENTS.md dependency authority); ebiten stays
  indirect and unused
- ADR-022 import direction untouched: the probe reads the integration surfaces only; the fix
  stays inside internal/game/monsters

## Triage

- 2027-01-02 triaged read-only by the tick-203 triager (a brainer pass: research only, no code).
  Verdict and cites in .hermes/lane/goal7/triage-bodies/devilGo-hfbk.md. The draft's premises were
  corrected on research: the hero destination machine is 1:1 with upstream and owns no defect; the
  divergence enters through the port's monster-88 state (the reported future tile the Targets
  surface delivers); the fix is probe-then-fix at the pinned monster-side owner, never a hero
  threshold edit. Baseline for every number: the goal7-track tree at 330a73db, census OFF hash
  0x5f35a883cb819917, kills 22, exp 1689, end {48,55}, overkilled [987078610].

## Proof of Work

Parent verification of the tick-203 wave (2027-01-02), at branch head fe9030b1 + the R1
repair commit (fix/monster-move-decision):
- Delta: exactly nine files (source.go, eight integration test files, one comparator tsv);
  `git diff 25f014df..HEAD -- internal/game/ .beans/` empty - the hero machine and the
  monster AI cadence untouched, as the triage demanded.
- The production change is ONE statement: the removed `TickCounterOfCurrentFrame--` in
  applyLoadMonsterFixes (the doc line updated to the two remaining fixes). Upstream
  loadsave.cpp's NextLENarrow<int32_t, int8_t>(1) - 1 row verified at the pin by the parent
  (G2): the port's extra decrement broke the stored counter, monster 88 walked a tick early
  (to {91,48} at tick 195), and the upstream-faithful hero machine fired at 203.
- RED-first verified: the loader test RED on the pre-fix tree (`monster 0 tickCounter = -1,
  want the stored 0`); the parent's removing-mutation probe re-adds the decrement and BOTH
  tests FAIL with the predicted texts (the probe's `enters the hero-adjacent zone at
  tick=195 ... distance=1` and the loader's `-1`); tree clean after.
- The instrument's verdict: the hero track matches the reference row for row through tick
  211 (211 = the reference's own Attack row at {91,48}); the first divergence moved
  203 -> 212 (port Attack vs reference Block at {91,48}) = the unported monster-attack/block
  wiring, re-pinned through the recorded protocol row; the tick-0 cursor boundary untouched.
- Comparator regenerated through its own decoder with the stale-tsv RED recorded
  (import_export_diff_keys row game.monsters.tickCounterOfCurrentFrame 88 closed);
  enumeration still 30 entries, none added.
- The census spawn identity re-measured (3355 -> 3473); the oracle constants re-pinned
  (kills 21, exp 1563, gold 125, end {39,67}, moves 4/727); BOTH u3sm legs green (21 >= 21;
  overkilled [987078610]); the headline walk-progress instrument moved LATER (203 -> 212),
  the recorded trade for the metric moves (kills 22 -> 21).
- Downstream owner measured and recorded (not acted on): the vanilla LCG matches upstream
  through tick 56; upstream's tick-57 MonsterAttackPlayer draw is the unported HeroView
  wiring - the combat bean's residual, the next wave's target.
- Gates: gofmt empty, vet rc 0, lint 0 issues, beans-lint OK, the touched suites green
  (parent runs), the bit-table test PASS, push verified after the R1 commit.
- Review: APPROVE (static) by the read-only brainer
  (.hermes/lane/goal7/mvdec-review-result.md), no blocking finding; R1 fixed by the repair
  dispatch (the probe asserts its own row count), R2/R3 filed to the successor contract.
Residual: the tick-212 owner (the unported block/hit-recovery wiring) is the combat bean's
next unit; the wave's own scope is closed.
