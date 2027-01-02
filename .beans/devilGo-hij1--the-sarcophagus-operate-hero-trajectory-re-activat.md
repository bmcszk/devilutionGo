---
# devilGo-hij1
title: the sarcophagus operate + hero trajectory re-activate the dormant ghost monster id4 the reference leaves dormant
status: completed
type: bug
priority: high
created_at: 2027-01-02T13:49:20Z
updated_at: 2027-01-02T14:36:45Z
parent: devilGo-ok51
---

---
# devilGo-hij1
title: the sarcophagus operate + hero trajectory re-activate the dormant ghost monster id4 the reference leaves dormant
status: todo
type: bug
priority: high
created_at: 2027-01-02T13:49:20Z
updated_at: 2027-01-02T14:04:53Z
parent: devilGo-ok51
---

# The sarcophagus operate + hero trajectory re-activate the dormant ghost monster id4 the reference leaves dormant

## Problem (measured)

Every combat-fidelity piece the two goal7 waves measured gained overkill survivor seed 1893935951
(monster id 4) and failed the u3sm guard subset leg, so every piece was REVERTED. Measured matrix:
the monster-attack HeroView wiring (kills 24, exp 1805), the weapon type injection (kills 20, gold
113), both together (kills 22, exp 1609), the combat object arm + HeroView (kills 23) all gained
the id (pickup-result.md:55-72); the combat wave's faithful units repeated it (the HeroView unit
kills 21, the weapon unit kills 20 and gold 113, both gained the id, combat-result.md:74-94,
:144-159). Measured activation: the HeroView unit runs the sarcophagus operate at tick 3314 (hero
at {47,71} beside the sarcophagus at {47,72}) and id 4 dies at tick 3746; the weapon unit runs it
at tick 3438 and id 4 dies at tick 4027 (combat-result.md:100-108, :161-169). On the reaim baseline
(kills 22, exp 1689, gold 100, end {48,55}, overkilled [987078610]) id 4 stays dormant for all 4853
ticks: alive at {0,0}, hp 128, mode Stand, ActiveForTicks 0, never visible (combat-result.md:22-27).
The reference save carries the same monster record (seed 1893935951 at {0,0}, hp 128, mode 0, alive
at end), so the subset leg holds only while id 4 never activates. The baseline's only object-area
operate evidence is the t3355 object-spawn gold at {47,74} (pickup-result.md:29); which object
produced it is unmeasured.

## Root cause (triaged 2027-01-02, read-only research at upstream pin e1ad0c2b6c)

The filed premise is refuted: the sarcophagus operate and the object Var2 -> monster-slot coupling
carry NO defect; both sides are 1:1 end to end. The id 4 re-activation is upstream-faithful
behavior applied on a diverged trajectory.

Upstream, at the pin:
- Load: AddSarcophagus (objects.cpp:1201-1216) rolls Var1 = GenerateRnd(10) (:1205), stores the
  object RndSeed (:1206), and when Var1 >= 8 pre-spawns ONE skeleton via PreSpawnSkeleton
  (:1207-1214), writing its monster id into Var2. PreSpawnSkeleton (monster.cpp:4748-4755) calls
  AddSkeleton({0,0}, South, false) (:4749; AddSkeleton monster.cpp:1590-1599 picks a random
  skeleton type and AddMonster) plus M_StartStand (:4751). The skeleton is registered at load at
  {0,0}, never placed on the map, and stays dormant because no player ever sees {0,0}.
- Operate: the click verb row (diablo.cpp:272-274) sends CMD_OPOBJXY over the cursor object;
  OnObjectTileAction (msg.cpp:1778-1791) paths to it and arms destAction = ACTION_OPERATE
  (:1786-1787); CheckNewPath (player.cpp:1248-1261) executes once IsPlayerAdjacentToObject
  (player.cpp:3064-3072, with the north-east large-object case) holds; OperateObject dispatches
  OBJ_SARC (objects.cpp:4397, row :4435; SyncOpObject :4600, row :4640) into OperateSarcophagus
  (objects.cpp:2191-2206), which reseeds from the object seed (:2201), drops an item when
  Var1 <= 2 (:2202), and when Var1 >= 8 && Var2 >= 0 activates the pre-spawned monster:
  ActivateSkeleton(Monsters[Var2], position) (:2204-2205; monster.cpp:4712-4746: the direct
  ActivateSpawn at the sarcophagus tile, else a free neighbour via GenerateRnd(15) over the
  {4,5,6,3,7,2,1,0} direction ladder; ActivateSpawn monster.cpp:3084-3092 occupies the tile and
  StartSpecialStands, monster.cpp:777). Upstream never spawns at operate time. The guard is
  canInteractWith = selectionRegion != None (objects.h:173-175).

The port, verified on the live tree:
- The save decode maps the boot save's SaveObject records byte-exactly, Var1/Var2/RndSeed included
  (internal/diablo/gamesave/span.go:260-275, fields at :273; slot mapping source.go:86-100). Var2
  = 4 is the reference's own pointer at the pre-spawned skeleton.
- The load replay keeps the RNG stream in sync without recomputing the record: addSarcophagus
  (internal/diablo/levels/loadreplay.go:1271-1281) draws 10 (:1273), advances one seed (:1274),
  and pre-spawns for Var1 >= 8 (:1276-1278) via preSpawnSkeleton (loadreplay.go:623-637: a random
  type from the isSkel rows :605-621, addMonster(0,0,0,type,false) :640-653 so it is never placed
  on the map, initMonster :655-695 rolling hp and the two seeds). This reproduces the same slot-4
  record the save carries.
- The operate chain mirrors upstream link by link: mousepath.go:160-162 (the object verb row,
  diablo.cpp:272-274); clicks.go:151-176 (GoToObject arms DestAction ActionOperate at :169 and
  paths with the solid/door endspace rule :173, msg.cpp:1785-1787); path.go:386-453
  (runDestination clears the destination every tick :393-411, destinationOperate gates on
  AdjacentToObject :441 and executes :452, player.cpp:1248-1261); operate.go:103-118 (the dispatch
  with the selectionRegion guard :105-106 = objects.h:173-175); operateSarcophagus operate.go
  :120-131 (reseed :125, Var1 <= 2 item :126-128, Var1 >= 8 && Var2 >= 0 :129-131);
  activateSkeleton operate.go:276-302 (the direction ladder :285 equals upstream's spawnDirections
  order, GenerateRnd(15) :298); activateSpawn operate.go:304-311 (occupy, positions,
  StartSpecialStand = monster.cpp:3084-3092). AdjacentToObject (operate.go:86-101) ports
  IsPlayerAdjacentToObject 1:1; the lid cell resolves negative dObject cells
  (internal/game/objects/registry.go:49-68, internal/game/world/grid.go:239-242).
- Dormancy: {0,0} is outside the walkable level, so no UpdateEnemy ever targets slot 4 (measured
  ActiveForTicks 0 and never visible over all 4853 baseline ticks, combat-result.md:22-27, :96-99).

So the activation owner is the trajectory. The tape presses are fixed and the cursor resolves
hero-relative: the baseline hero tiles never select the {47,72} sarcophagus, and the wiring units
shift the hero so a recorded press selects it, arms ACTION_OPERATE, and the faithful operate
executes on arrival adjacency. The reference never arms an operate on that sarcophagus on its own
trajectory: its end state keeps seed 1893935951 alive at {0,0}. The draft's mechanism claims were
corrected: the reference hero tile at the operate ticks is unmeasured ({47,71} is the port unit's
own tile when its operate fired, combat-result.md:100-103); no port hero tile of {47,72} exists in
any measurement ({47,72} is the object's tile); slot 4 is the pre-spawned skeleton both saves
share, not a placeholder and not a verified "Fallen" (the probe's "(type index 5, ai=2)" is a
level-local index whose ai ordinal 2 is AISkeletonMelee, monstdat.go:15-17; the load is
byte-parity, so the record matches the reference either way).

The fix shape follows: nothing at the spawn/activation site may change; changing it would break
parity wherever the sarcophagus IS legitimately operated. The smallest upstream-faithful piece
this bean owns is the committed id4 dormancy census that doubles as the guard instrument for the
two blocker beans: GREEN on the baseline (the measured invariant), RED with the arming press tick
and the activation tick under any trajectory-moving wiring (proven against candidate 7's
integration-only hero-target wiring, pickup-result.md:55-58).

## Scope

One task, two slices, one worker run, cut from the reaim branch (every number's baseline: kills 22,
exp 1689, gold 100, end {48,55}, overkilled [987078610]; on master the numbers are wrong by one
wave). The filed bug does not exist as a code defect, so the bean re-scopes to the census and
guard instrument; it stays one chunk:
1. Census slice (committed, test-only): the integration census of AC 1 over the live-boot replay
   on the baseline tree. It asserts the dormancy invariants (the id4 guard) and logs the operate
   and arming traces. No production edit; the census file and its fixture are the whole diff.
2. Variant RED slice (test-only): the census's built-in variant switch reproduces candidate 7's
   integration-only hero-target wiring (a HeroView with a no-op DamageHero) and proves the guard
   RED: the dormancy assertions fail naming the arming press tick and the id4 activation tick.
   Both runs' counts go to the wave log.

No production code lands in this bean; the RED-first production law applies to the two blocker
beans' units, not here. Out of scope (named residuals, owners named):
- The two blocker beans' wiring pieces stay with their beans: the click-pickup gold routing (the
  pickup bean) and the hero combat wiring, the HeroView unit and the weapon unit (the combat bean).
  Each lands alone under the guard; a unit lands only when the trajectory keeps id 4 dormant, so
  both u3sm legs hold together.
- The hero death flow (ApplyPlrDamage -> SyncPlrKill/StartPlayerKill) stays the combat bean's
  recorded residual (its HeroView unit wore the hero to 0 HP without dying).
- The object-attack arm (upstream PlrHitObj player.cpp:769-777 and BreakObject objects.cpp
  :3479-3543, measured as pickup candidate 6 with kills 18) is a trajectory-moving fidelity piece
  with no owner bean yet; the parent names its home before the next combat wave.
- The sarcophagus animation stop (UpdateSarcophagus objects.cpp:1571-1574) is cosmetic, spends no
  RNG and moves no tile; not scheduled.

Estimate: 4h human dev

## Acceptance criteria

- [x] Census committed before any other change and test-only: an integration census replays the
  live-boot tape and asserts over all 4853 ticks that monster id 4 (seed 1893935951) stays at
  {0,0} with ActiveForTicks 0, mode Stand, hp 128 and alive at end; it also logs per tick every
  object operate execution (object id, otype, tile, Var1, Var2) and every ACTION_OPERATE arming on
  an OBJ_SARC/OBJ_L5SARC (the arming tick, the resolved cursor tile, the hero tile at the press).
  The census passes on the reaim baseline and its counts are appended to the wave log.
- [x] The census is a live guard, not a regression-blind pin: with its variant switch on (candidate
  7's integration-only hero-target wiring, a HeroView with a no-op DamageHero) the dormancy
  assertions fail naming the arming press tick and the activation tick; with it off they pass.
  Both runs' tails are appended to the wave log.
- [x] The census names the t3355 object-spawn identity: which object's operate produced the gold at
  {47,74} on the baseline (pickup-result.md:29, census row idx20), recorded in the wave log.
- [x] No production code changes: the branch diff vs master touches only the census test and its
  fixture; the live-boot oracle numbers re-measure unchanged on the landed tree (kills 22, exp
  1689, gold 100, end {48,55}, survivors 87/88, moves 3/721, overkilled [987078610], trace hash
  0x5f35a883cb819917 at 4853/4853 passes/ticks), each beside its measurement.
- [x] u3sm guard holds on the landed tree: liveBootKills >= 21 AND liveBootOverkilledSurvivorSeeds
  a subset of [987078610], re-measured after the census lands.
- [x] No comparator weakened: tapePinTraceHash / tapePinPasses / tapePinGameTicks stay unchanged at
  4853/4853; oracleDiffEntryOwners gains no row; a grep confirms no >= was widened and no
  wantMissing was loosened.
- [x] Every input that succeeded before still succeeds: the existing integration suite and the
  touched packages' tests stay green and unchanged on the landed tree.
- [x] The two blocker beans consume this census: both bodies cite the committed census path as
  their probe slice instead of rebuilding a throwaway harness (parent ledger pass).
- [x] Gates on the touched packages: gofmt -l empty, go vet rc 0, scripts/lint.sh 0 issues, the
  touched packages' tests green (tails in the PoW); the comment law holds (cites live in the wave
  log only).

## Skills for coder

- `~/.agents/skills/coding-rules/SKILL.md` - read fully BEFORE acting; intent functions, minimal diff, the comment law
- `~/.agents/skills/ponytail/SKILL.md` - read fully BEFORE acting; smallest change law (test-only census)
- `~/.agents/skills/go-dev/SKILL.md` - read fully BEFORE acting; Go rules for the census test
- `~/.agents/skills/go-tests/SKILL.md` - read fully BEFORE acting; the given/when/then census shape and the guard RED
- `~/.agents/skills/port-parity-testing/SKILL.md` - read fully BEFORE acting; pin from bytes, no comparator weakened
- `~/.hermes/skills/dev/devilutiongo-lane-ops/SKILL.md` - read fully BEFORE acting; the cross-wave guard directive
  (measure-first, revert-and-record) for the two blocker waves this census arms
- `~/.hermes/skills/coding-rules-notes/SKILL.md` - user amendments, read with coding-rules

## Libraries

- Go stdlib only for the census and its test (`testing`, `slices`, `maps`)
- No gamedata or diablo package code touched: the census reads the live integration surfaces only
  (ADR-022 import direction untouched)
- No new dependency; a substitution is a defect (AGENTS.md dependency authority); ebiten stays
  indirect and unused

## Triage

- 2027-01-02 triaged read-only by the id4-owner triager (a brainer pass: research only, no code).
  Verdict and cites in .hermes/lane/goal7/triage-bodies/devilGo-hij1.md. The draft's premises were
  corrected on research: the operate and Var2 wiring is 1:1 with upstream and owns no defect; slot
  4 is the load-time pre-spawned skeleton both saves share; the divergence owner is the hero
  trajectory the wiring units move. Baseline for every number: the reaim tree, kills 22 / exp 1689
  / gold 100 / end {48,55} / overkilled [987078610].

## Proof of Work

Parent verification of the census wave (2027-01-02), all at branch head 0039673b
(test/id4-dormancy-census):
- Test-only diff: `git diff --name-only 341999c0..0039673b` prints exactly
  internal/integration/liveboot_id4_census_test.go; the lane-artifact sweep
  (`git diff origin/master...HEAD --name-only | grep -E '\.log$'`) is empty.
- Census OFF run (parent's own run): PASS, hash 0x5f35a883cb819917, passes/ticks
  4853/4853, kills 22, exp 1689, gold 100, end {48,55}, survivors 87/88, moves
  3/721, overkilled [987078610]; object-spawn row: tick 3355, object 124
  (OBJ_SARC, base tile {48,75}, Var1=2, Var2=0), item 20, gold value 6, {47,74}.
- Variant ON run (parent's own run): rc 1, "id4 dormancy broken: id4 activation
  tick=3405" (tile {49,71}, ActiveForTicks 255, mode 11), hash 0xad7a471994f34a26,
  kills 24, exp 1805, overkilled [987078610 1893935951] - reproduces the pickup
  wave's candidate 7 exactly.
- OFF again after the ON run: PASS (the switch is the only delta).
- gofmt -l . empty; go vet ./internal/integration/... rc 0; scripts/lint.sh
  ./internal/integration/... 0 issues (simpurity clean, 343 sources); the
  comment-law grep prints exactly the three given/when/then phase markers.
- Mutation probes (review M1/M2), tree restored clean after each: M1 (the hp
  invariant inverted) RED at "id4 dormancy broken: id4 activation tick=0 ...
  hp=128"; M2 (the variant bound unconditionally) RED identical to the ON run
  (activation tick 3405). Both probes confirm the pin is not regression-blind.
- Full touched-package suite green (parent run + the pre-push hook's own full
  suite green at push, integration 14.413s, windowed test, beans-lint OK 278).
- Push verified: local HEAD 0039673b == ls-remote origin test/id4-dormancy-census.
- Review: APPROVE (static) by the read-only brainer
  (.hermes/lane/goal7/id4census-review-result.md), no blocking finding; R1/R2
  homed to the combat bean's probe slice, R3 fixed in the PR wording, R4 recorded
  in the blocker notes.
- u3sm guard on the landed tree: kills 22 >= 21 AND overkilled [987078610].
- The two blocker beans now cite this census as their probe slice (the parent
  ledger pass this same session).
Residual: the census logs the live hash (0x5f35a883cb819917); the committed pins
(4853/4853, liveBootKills 22, liveBootOverkilledSurvivorSeeds [987078610]) stay
asserted by the existing oracle tests (review R3's wording holds).
