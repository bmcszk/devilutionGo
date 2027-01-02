---
# devilGo-DRAFTCOMBAT
title: 'the hero combat wiring replays upstream: weapon type in the attack config and the monster-attack HeroView loop'
status: todo
type: task
priority: high
tags:
    - plan:task
    - oracle
created_at: 2026-12-31T00:00:00Z
updated_at: 2027-01-02T16:11:06Z
parent: devilGo-nxxo
blocked_by:
    - devilGo-8qj7
---

# The hero combat wiring replays upstream: weapon type in the attack config and the monster-attack HeroView loop

## Problem (measured)

On the reaim tree (feat/timedemo-reaim at 340c35d: kills 22, exp 1689, gold 100, end {48,55}, overkilled
[987078610]) the hero's combat is wired on ONE side only. The hero->monster blow lands through
`HitMonsterOutcome` with the weapon word at its zero value (`WeaponNone`), so the undead/animal damage rows
never fire. The monster->hero blow stops at the `Hero()` query: no live root binds a `HeroView`, so a monster
swings at the hero, the action frame resolves nothing, no hper or damage draw is spent, and the hero never
blocks, never enters hit recovery and loses no HP. Measured by the pickup wave (all reverted): the weapon
injection alone gave gold 113 but kills 20; the hero target with a no-op `DamageHero` gave kills 24 / exp
1805; both gained overkill id 1893935951 (monster id 4, which the reference leaves un-activated).

## Root cause (triaged 2026-12-31, read-only research at upstream pin e1ad0c2b6)

Upstream, all at the pin:
- Hero -> monster: `PlrHitMon` player.cpp:584-608 reads `phanditype` off `InvBody[INVLOC_HAND_LEFT/RIGHT]._itype`
  (Sword first, then Mace) and switches on `monster.data().monsterClass`: Undead -> sword halves / mace
  doubles; Animal -> mace halves / sword doubles; the rows sit after the crit roll and before `dam <<= 6`.
  The producers of the hero words are items.cpp:2792+ (`CalcPlrItemVals`) and items.cpp:2655-2672
  (`CalcPlrBlockFlag`: a held Shield, or the Monk rows).
- Monster -> hero: `UpdateEnemy` monster.cpp:679-748 makes a live player the target (same room beats
  nearer); the melee rows call `StartAttack` (:823-830) at `distanceToEnemy < 2` (`ZombieAi` :2073-2100,
  `SkeletonAi` :2128, `AiAvoidance` :1897, `OverlordAi`, `ButcherAi`); `MonsterAttack` :1273-1291 resolves
  on `animFrameNum-1` through `MonsterAttackEnemy` :1263-1271 into `MonsterAttackPlayer` :1174-1262.
- `MonsterAttackPlayer`: guards (:1176-1181), `hper = GenerateRnd(100)` (:1183), `ac = GetArmor()`
  (:1188; player.h:567-570 `_pIBonusAC + _pIAC + _pDexterity/5`), `hit += 2*dLevel + 30 - ac` floored at
  `GetMinHit` (:1193-1197), `hper >= hit -> return` (:1200). BLOCK: `blkper = 100` unless
  `(PM_STAND || PM_ATTACK) && _pBlockFlag` then `GenerateRnd(100)`; `blk = GetBlockChance() - 2*monsterLevel`
  clamped; `blkper < blk -> StartPlrBlock`, return with NO damage draw (:1201-1216). DAMAGE: ONE
  `RandomIntBetween(minDam<<6, maxDam<<6)`, `max(dam + _pIGetHit, 1)`, `ApplyPlrDamage` (:1218-1224), then
  `StartPlrHit` (:1241).
- `StartPlrBlock` player.cpp:2584-2602 (ItemSword sfx, `_pBFrames-2` on FastBlock, Block graphic,
  PM_BLOCK, FixPlayerLocation). `StartPlrHit` :2619-2657 (the `dam.whole() < level && !forcehit` early
  return, the Fast/Faster/FastestHitRecovery skips 1/2/3, Hit graphic, PM_GOTHIT, FixPlrWalkTags,
  occupyTile).

The port's counterparts (verified on the live tree):
- Landed 1:1: the damage rows `internal/diablo/combat/combat.go:204-236`; the `AttackConfig.Weapon` field
  `internal/diablo/monsters/adapter.go:152` fed into `combatRef` (:302-322); the AI driver
  `internal/game/monsters/ai/driver.go` (= monster.cpp:4266-4349); `UpdateEnemy` `ai/walk.go:187-217`;
  `StateWorld.Targets` `ai/world.go:117-127` (the hero IS the single target already); `StartAttack`
  `ai/walk.go:257-263`; `MonsterAttack` `ai/stance.go:65-83`; `AttackEnemy` and `MonsterAttackPlayer`
  `ai/attack.go:23-59` (hper, hit chance, the ONE damage draw).
- Missing (the weapon leg): the INJECTION. `tapeRegistry` (internal/integration/tape_parity_test.go:423-433),
  `tapeBlowOutcome` (tape_damage_weapon_test.go:72-79) and `bootMonsterRegistry`
  (cmd/devilutionGo/device_lane.go:460-464) build the config with no `Weapon:` line, so every blow resolves
  with `WeaponNone`. No helper maps the hero's equipped hands to a `combat.WeaponType` (the hand slots and
  the item types exist; the pickup probe's `tapeHeroWeapon` was throwaway).
- Missing (the HeroView leg): the `HeroView` seam exists (`ai/world.go:21-28`, `StateWorld.Heroes` :44) but
  NO site sets it (the tape lane `tape_parity_test.go:333`, the production root `device_lane.go:223,458`
  all build `coreai.StateWorld{State: state, Sight: ...}` with `Heroes` nil), so `attackPlayer`
  (ai/attack.go:118-131) resolves nothing and spends no draw. The block row is unported (the attack file's
  own doc comment records "the block and reflection branches ... are recorded deviations"), and no code
  under `internal/game/player` ever sets `entities.ModeBlock` or `entities.ModeHitRecovery`
  (`StartPlrBlock` / `StartPlrHit` are unported although the graphics and frame rows exist:
  player.go:86-91, anim.go:22,148-156). `GetArmor` has no port; `HeroTarget` (ai/types.go:203-219) is
  the shape to fill from `entities.Player` (`IBonusAC`, `IAC`, `Dexterity`, `IGetHit`, `Invincible`,
  `Level`, `BlockFlag`, `HitPoints`).

Why neither piece could land alone (the measured matrix, pickup wave): the HeroView half-wiring (no-op
`DamageHero`) gave kills 24 but overkilled [987078610, 1893935951]; the weapon alone gave gold 113 but
kills 20 and the same gained id; both together gave kills 22 and the gained id. The gained id 1893935951 is
monster id 4, the seed the reaim matrix saw on its A / A+B / A+C rows; the reference leaves id 4
un-activated and the reaim chain landed with id4 dormant. Every combat-wiring variant re-activates and
kills it, because the hero's stance (no GOTHIT, no block, WeaponNone) is woven into the trajectory that
currently keeps id4 dormant. So the wiring is correct to land, but only AFTER the probe names the id4
activation mechanism, and only under the guard.

Question 2 (split or one unit): the HeroView loop is ONE unit (the three rows of `MonsterAttackPlayer`
plus the two `StartPlr*` producers; a half wiring has no upstream meaning because GOTHIT and BLOCK change
the hero's trajectory and the `blkper` draw count). The weapon injection is a SECOND unit. Each lands
alone, measure-first, and is reverted and recorded if it fails the guard (the reaim matrix rule).

Question 3 (does gold come along): only with the weapon unit (100 -> 113 measured) and at the cost of 2
kills; the HeroView unit leaves gold at 100. Gold is a recorded measurement, never an AC.

Full verdict with cites: `.hermes/lane/goal7/combat-triage-result.md`.

## Original draft (kept for history)

<details><summary>the draft as filed</summary>

Suspected shape: upstream wires the weapon type into the player attack calculation (player.cpp the wId
weapon rows / damage calc) and runs monsters attacking the hero through HeroView with block/hit-recovery
(player.cpp PLRMODE_BLOCK rows). The port's AttackConfig has no weapon field and the AI has no hero-target
loop.

Questions: Which upstream functions own the weapon-type damage rows and the monster->hero attack loop at
the pin, and what does the port lack exactly? Can the wiring be split so each piece alone keeps kills >= 21
with the overkill set a subset of [987078610], or must they land as one unit (the matrix rule)? Does the
gold move come along (the weapon lead gave 113 toward 226)?

</details>

## Scope

One task, three slices, one worker run, cut from the reaim branch (the P+A+B+C chain must be the baseline;
on master the baseline is kills 21 / gold 118 / end {37,67} and the numbers below are wrong):
1. Probe slice (measure-first, no production edit): the census of AC 1, above all monster id 4's activation
   tick and the per-unit draw order at the action frame.
2. HeroView unit (one commit): a `HeroView` over the session hero + the block row + the hit-recovery row,
   bound at both live roots, under the guard.
3. Weapon unit (one commit): a Diablo hand -> `WeaponType` helper + the three root injections, under the
   guard.

Out of scope (named residuals, not this bean): `PlrHitPlr` (PvP); the reflect rows (`CheckReflect`,
`wReflections`); Thorns; `MFLAG_KNOCKBACK` on the hero; `MonsterReducePlayerAttribute`; the Monk block rows;
the inventory held-item UI (the click-pickup bean's residual).

Estimate: 8h human dev

## Acceptance criteria

- [ ] Probe census committed BEFORE any production edit: a throwaway-permitted integration probe replays the live-boot tape and logs, per tick, (a) every monster whose enemy is the hero with its mode and distance, (b) every `StartAttack` at contact and whether its action-frame blow resolved, (c) the activation tick of monster id 4 (seed 1893935951: its `ActiveForTicks` 0 -> non-zero flip and the `UpdateEnemy` that first targeted the hero), and (d) the `KindMonsterAttacked` count (expected 0 on the baseline: no `HeroView` is bound). The census counts are appended to the wave log.
- [ ] The HeroView unit lands as ONE unit with a RED-first committed test per row that failed on the pre-fix tree (RED tails in the log): (1) a `HeroView` over the session hero supplying `Tile, Armour (= IBonusAC + IAC + Dexterity/5, player.h:569), Level, MinHit (monster.cpp:1158-1170), GetHit (= IGetHit), Invincible, Dead`; (2) the block row: `blkper = rnd(100)` ONLY when `(mode is Stand or Attack) && BlockFlag`, `blk = GetBlockChance() - 2*monsterLevel` clamped 0..100, `blkper < blk` -> `StartPlrBlock` (Block graphic, the `_pBFrames-2` FastBlock skip, mode Block, FixPlayerLocation, SetPlayerOld) and NO damage draw; (3) the hit row: the ONE `rnd((maxDam-minDam)<<6+1) + (minDam<<6)` draw, `max(dam + IGetHit, 1<<6)`, the HP write, then `StartPlrHit` with its level gate (`dam.whole() < Level && !forcehit` -> no GOTHIT) and the Fast/Faster/Fastest skips (1/2/3) -> mode HitRecovery + FixPlrWalkTags + occupyTile.
- [ ] The HeroView is bound at BOTH live roots in the same wave: the tape lane (`tape_parity_test.go:333`) and the production root (`device_lane.go:223` and `:458`); a grep for `Heroes:` returns both sites.
- [ ] The weapon unit lands with a RED-first test: a Diablo helper in `internal/diablo/monsters` maps the hero's equipped hands to a `combat.WeaponType` (Sword from either hand, else Mace from either hand, player.cpp:584-590's order), and all THREE roots inject it: `tapeRegistry`, the tape's action-frame blow, and `bootMonsterRegistry`. The helper lives nowhere under `internal/game` (ADR-022 row 19: the weapon-vs-class triad is Diablo content).
- [ ] u3sm guard holds after EVERY landed piece, re-measured on the landed tree: `liveBootKills >= 21` AND `liveBootOverkilledSurvivorSeeds` is a subset of [987078610] (the id 1893935951 never enters it). A piece that breaks either leg is REVERTED and its probe output recorded under a dated note, never absorbed. If BOTH units fail the guard after the probe names the id4 owner, the wave closes with the diagnosis (the id4 activation mechanism, per tick, under each unit) and NO pin relaxed.
- [ ] The measured leads are re-tested with the exact numbers in the PoW: the weapon unit's gold (candidate 8 measured 113 toward the reference 226) and the HeroView unit's kills (candidate 7 measured 24 toward the reference 31; the faithful unit is expected to differ because candidate 7 was a no-op half wiring, and the PoW states both numbers). Each lead's landed-or-reverted status is stated with its hash, kills, exp, gold, end tile, floor and overkilled list.
- [ ] Counts stay exact: `liveBootKills`, `liveBootReplayedExp`, `liveBootReplayLevel`, `liveBootReplayGold`, `liveBootEndTileX/Y`, `liveBootMatchedSurvivors`, `liveBootSurvivorModeMatches`, `liveBootSurvivorHPMatches`, `liveBootSurvivorTileRefMatches`, `liveBootSurvivorTileBootMatches`, `liveBootSurvivorMoveEvents`, `liveBootMonsterMoveEvents` and the kill-row comment are re-measured and re-pinned to the measured values on the landed tree, each beside its measurement; `TestLiveBootOracleHeroEntryIsByteEqual` passes with every `liveBootHeroClasses` count re-measured (the hero HP word is now a live write, so the hero entry diff owners may gain the HP owner, recorded in the protocol row).
- [ ] No comparator weakened: `tapePinTraceHash` / `tapePinPasses` / `tapePinGameTicks` move only through a recorded protocol row with passes and game ticks unchanged at 4853/4853; `oracleDiffEntryOwners` gains a row only with its owner named; the enumerated comparators (`grep -rhoE '[A-Za-z0-9_./-]+\.(tsv|hex|golden)' internal/integration/`) are listed in the log and each invalidated one is regenerated through its test's own decoders with a provenance line; a grep confirms no `>=` was widened and no `wantMissing` was loosened.
- [ ] Trace-hash hop protocol followed: the reference-boot pin moves only with a protocol row; the live-boot hash is re-measured and recorded, not pinned.
- [ ] Gates on the touched packages: gofmt -l empty, go vet rc 0, scripts/lint.sh 0 issues (incl. the sim-purity and import-direction gates: `internal/game` imports no `internal/diablo`), the touched packages' tests green (tails in the PoW); the comment law holds (one short line per new comment; cites in the wave log only).
- [ ] Every input that succeeded before still succeeds: the existing pins in `internal/game/monsters/ai` (the scripted-tape roll-count tests and `TestRangedStanceArmsAreUnreachableForTheLevelOneBehaviours`), `internal/game/player` (`attack_test.go`, `walk_test.go` frame counts), `internal/diablo/combat` (`combat_test.go` weapon rows), `internal/diablo/monsters/ai/hit_flow_test.go` and `internal/integration` (`TestTapeLandedBlowDrawsOneWearCoin`) stay green and unchanged.
- [ ] Live-boot determinism holds after the unit lands: the same seed + the same tape replays to the same trace hash twice and on a fresh kernel (the HeroView adds draws, so the hash moves once and then is stable).

## Skills for coder

- `~/.agents/skills/go-dev/SKILL.md` - read fully BEFORE acting; Go rules for both units (error wrapping, no bool-flag params, table-driven tests)
- `~/.agents/skills/go-tests/SKILL.md` - read fully BEFORE acting; the RED-first shape and the census probe as a fluent given/when/then test
- `~/.agents/skills/coding-rules/SKILL.md` - read fully BEFORE acting; intent functions, minimal diff, the comment law
- `~/.agents/skills/port-parity-testing/SKILL.md` - read fully BEFORE acting; fixture discipline, pin from measured bytes, no comparator weakened
- `~/.agents/skills/ponytail/SKILL.md` - read fully BEFORE acting; the smallest change per unit
- `~/.hermes/skills/dev/devilutiongo-lane-ops/SKILL.md` - read fully BEFORE acting; the cross-wave guard (measure-first, revert-and-record), the trace-hash hop protocol, the comparator-enumeration gate

## Libraries

- `github.com/hajimehoshi/ebiten/v2` - indirect via the render surface only; no direct use expected
- Go stdlib only for the probe and tests (`testing`, `slices`, `maps`)
- No new dependency; a substitution is a defect (AGENTS.md dependency authority)

## Triage

- 2026-12-31 triaged read-only by the combat-wiring triager (a brainer pass: research only, no code); verdict and cites in `.hermes/lane/goal7/combat-triage-result.md`. Promoted draft -> todo. Parent devilGo-i56j kept. Baseline for every number: the reaim tree (feat/timedemo-reaim at 340c35d), kills 22 / exp 1689 / gold 100 / end {48,55} / overkilled [987078610]. The draft's two premises were corrected: `AttackConfig.Weapon` exists (adapter.go:152), only the injection is missing; the hero is already the AI target (`StateWorld.Targets`), only the `HeroView` binding and the block / hit-recovery rows are missing.



## Wave note (the combat wave, 2027-01-01)

Both triage units implemented RED-first, measured, both failed the u3sm
guard, both reverted (tree clean at 01cfdc2). Diagnosis: the
1893935951 overkill owner is NOT AI activation - the hero trajectory
reaching the sarcophagus at {47,72} (object Var2 = 4 -> monster slot 4)
re-activates the dormant ghost id4, which the reference leaves dormant
(hero at {47,71} at that tick). HeroView unit: kills 21 but the subset
leg fails; weapon unit: kills 20, gold 113. The owner is the
trajectory/object-activation coupling; both units wait on it. Full
matrix in .hermes/lane/goal7/combat-result.md.

## Census probe (parent, 2027-01-02)

This bean's committed probe slice is the id4 dormancy census:
internal/integration/liveboot_id4_census_test.go (TestLiveBootID4DormancyCensus,
variant switch DG_ID4_CENSUS_VARIANT=hero-target). Run it OFF (PASS expected) and ON
(RED expected, naming the arming press tick and the activation tick) after each
landed unit; a unit lands only when the OFF run still passes (kills >= 21 AND the
overkilled set a subset of [987078610]). Owner precision (review R-A): the id4 owner
is object id 0, base tile {48,71}, otype 48 (OBJ_SARC), Var1=8, Var2=4 - the one
sarcophagus record whose Var2 points at monster id 4; the wave log's {47,72} names
the same 2x2 footprint through another cell. Also recorded (R4): the baseline's
other skeleton-sarcophagus operate (tick 3056, object 126 at {42,72}, Var1=9,
Var2=5) activates monster id 5, a matched reference survivor - "a skeleton
activated" is not "id 4 activated". Residuals homed here from the census review:
R1 (the census recorder's dead before-fields) and R2 (the census lane mirrors the
suite lane by duplication; fold it onto the prepared-replay hook when this bean's
probe slice next touches the lane).

## Wave note (the defense-row wave, 2027-01-02)

The census-guard wave re-tested the full-faithful hypothesis and it is NOT borne
out: the HeroView unit (block + hit recovery + DoBlock/DoGotHit wear rows + both
live-root bindings, RED-first per row, compile + behavioral REDs dated in the
wave log) measured kills 21, gold 117, overkilled [987078610 1893935951], id4
activates t3314 (arming press t3297, object 0, cursor {48,71}, hero {45,69}) -
REVERTED. The weapon unit (the Diablo hand -> WeaponType helper at both roots;
triage premise corrected: tapeRegistry's Weapon feeds BOTH the lane kill verb and
the action-frame blow, no third site) measured kills 20, gold 113 (the candidate-8
lead re-confirmed), overkilled +1893935951, id4 activates t3438 (arming press
t3414, hero {43,70}) - REVERTED. The combined wiring already failed as the pickup
wave's candidate 9. The divergence is now measured per unit: every combat-wiring
shape moves the hero onto the object-0 press from a DIFFERENT tile, so the owner
is the hero per-tick trajectory itself, not any single wiring row. Landed for
keeps: the census extension (hero-target actor rows, StartAttacks, the
KindMonsterAttacked count), the shared-lane fold, and the tape-export test
relocation (commit fc8eeb6d, test-only, pushed; pre-push suite green). FINDING
recorded as its own bug bean: the ItemSpecialEffect bit table in
internal/game/player/attack.go was off by 6 (the correction was part of the
reverted slice-1 patch; it needs its own RED-first landing). No pin or comparator
moved. Next owner filed: the reference hero per-tick track from an upstream
reference-tape run (the trajectory bisect instrument).

## Census probe residual (the defense-row review R1, 2027-01-02)

The census extension's resolved-blow verdict column keys the
KindMonsterAttacked bucket on event.A, which carries the TARGET's id
(coreai.MyPlayerID = 0 for every hero blow), not the attacker's - under any
bound HeroView the column reads all-false even when blows land (a
regression-blind verdict column). It does not affect the baseline (count 0, hash
unchanged) or the dormancy guard. Home: the successor census wave extends
id4Attack with a per-id blow count joined on tick and the melee action frame
(the minimal shape; changing the production event's A payload would need a
protocol row). Full shape: .hermes/lane/goal7/herocombat-review-result.md.
