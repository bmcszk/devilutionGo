# 022. The monster domain is generic ARPG mechanism; Diablo supplies data and overrides

Date: 2026-11-29

## Status

Accepted (2026-11-29). Narrows ADR-008's "combat stays in `internal/diablo`" for the
monster domain; extends ADR-018 (kernel vocabulary is the generic mechanism).

## Context

ADR-008 ruled "combat stays in `internal/diablo`" on 2026-10-16, when `internal/diablo/combat`
was a pure formula pipeline with no entity to bind to. The level-up-chain wave (PR #97) wired the
kill chain onto the kernel and, following that clause, placed the monster registry, the placement
verb, the attack handler and the experience flow in `internal/diablo/monsters`, with an occupancy
array named after Diablo's `dMonster` in `internal/game/world`.

The owner's directive (2026-11-28) overturns that placement: *"monsters mechanism is not only for
diablo, it is more generic, global. Diablo can have monster specific mechanics e.g. Butcher. But
every arpg will have melee and ranged monsters, with magic, prefixes, abilities etc."*

Three facts force the ruling:

1. **The kernel already lives in `internal/game`, and the kernel is the generic ARPG mechanism.**
   `game/kernel/kernel.go` states laws 1-6 with zero Diablo vocabulary; `command.go` names the
   Kinds `PlayerMove`, `MonsterDied`, `PlaceMonster`, `ExperienceGained`, `LevelUp` — every one is
   an ARPG verb. ADR-018's closing line already ruled the division: *"The ARPG framework ships
   these six laws as code. Diablo 1 ships content: monster tables, spells, items, and the event
   names the original touches."*
2. **ADR-008's combat clause was context-bound.** It sits in the same sentence as "stick math
   moves to `internal/game/input`" — a code path whose Diablo-ness was its `pcurs`/`PLR_MODE`
   INPUTS, which the wave has since made explicit (`combat.Ref`). The layer law that is binding is
   the import rule (`game ↛ diablo`); re-homing mechanism into `game` strengthens it.
3. **The entities are structurally generic.** `entities.Monster` and `entities.Player` are plain
   data — zero methods, zero Diablo imports beyond `animation.Info`, and field names that are port
   citations rather than semantics (`PlrLevel` is `level`, `IMinDam` is "damage from gear").

## Decision

**`internal/game` is the generic-ARPG home. The monster MECHANISM lives there; Diablo keeps
CONTENT and OVERRIDES.**

The seam, in one paragraph:

> `internal/game` is the generic-ARPG shell. Everything that is true of *every* ARPG — a monster
> registry with stable ids, tile occupancy, pack placement as an algorithm, hit/damage RESOLUTION
> as a pipeline over explicit inputs, experience award and level-up as a FLOW, the kernel
> verb/event vocabulary for those — belongs there as mechanism parameterised by data and injected
> RNG. `internal/diablo` keeps CONTENT + OVERRIDES: the `.tsv` corpus and its schema (`monstdat`,
> `unique_monstdat`, `Experience.tsv`, `classes/*/attributes.tsv`), Diablo's exact constants (the
> `1 + Δlevel/10` scaling, the `5..95` clamp, the single-player HP halving, `MaxMonsters = 200`,
> the 112×112 grid), the Diablo-specific behaviour records (Butcher, Gargoyle's animation
> exception, Skeleton King's pack of 30), and the adapters that bind Diablo data to generic seams.

Numbered:

1. `internal/game` owns monster mechanism: the registry (stable ids, capacity from the game), tile
   occupancy, pack placement as an algorithm over an injected world + RNG, hit/damage resolution as
   a pipeline over explicit inputs behind a `Resolver` interface, experience award and level-up as
   a flow over an injected ladder and policies, and the kernel verbs/events for all of it.
2. `internal/diablo` owns content and overrides: the `.tsv` corpus and its schema, the exact
   constants, the behaviour implementations, and the adapters that bind Diablo data to the seams.
3. The import rule is unchanged and now true-er: `game ↛ diablo`. A generic package never names an
   upstream array (`dMonster`, `dFlags`); upstream names appear only in cites.
4. ADR-008's "combat stays in `internal/diablo`" is read NARROW: the FORMULA
   (`combat.PlrHitMonstCore` and its constants) is Diablo's and stays in `diablo/combat`. The FLOW
   that calls it is generic and moves. The broad reading is superseded by this ADR.
5. Physical moves are their own waves (ADR-008's own parenthetical). PR #97 merged under the law in
   force; the moves are W1 (naming), W2b (entities), W2 (mechanism), W3 (spawn), W4 (progression).

## Rejected candidates

| Candidate | Why rejected |
|---|---|
| **(b) a new `internal/arpg` layer** | Either `arpg` sits between `game` and `diablo` — then `game/kernel` and `game/world` must move under it and `game` is left empty — or it sits beside `game` and `diablo` imports both, which is today's shape with one more root. AGENTS.md §2 defines exactly three roots, and the simpurity gate roots are `internal/game internal/diablo`; a fourth root is a program decision, not a refactor's. |
| **(c) keep the mechanism in diablo + an interface seam in `game`** | It is what #97 did by necessity, and it is the CAUSE of the leak: the seam `world.MonsterView` is defined in `game` and implemented by a diablo type, so the generic layer names things after the one implementation it knows (`DMonster`, `monsterAlive`). Every new generic verb would need a new seam plus a new diablo type — two files per concept. |

## Taxonomy — the 39 pieces and their correct homes

Legend: **GEN** = generic ARPG domain (every ARPG has it) · **DIA** = Diablo-specific · **MIX** =
generic mechanism carrying Diablo-shaped naming/constants today. "Correct home" is the ruled
target; "Wave" is the refactor wave that moves it.

<!-- taxonomy-table:start -->
| # | Piece (file:line on PR #97 unless noted) | Class | Correct home | Wave |
|---|---|---|---|---|
| 1 | `kernel.Kind` vocabulary — `PlaceMonster`, `MonsterPlaced`, `MonsterDied`, `ExperienceGained`, `LevelUp` (command.go:25,122,126,130,133) | GEN | `game/kernel` — **stays** | — |
| 2 | `kernel.Handler`, `Gate`, `Streams`, `Pass`/`dispatch` chain order (kernel.go:36-170, command.go:213-222) | GEN | stays | — |
| 3 | Monster tile occupancy: `Grid.DMonster`, `OccupyMonster`, `ReleaseMonster`, `MonsterIDAt` (grid.go:93, monsteroccupancy.go:19-64) | **GEN mechanism** | `game/world` — stays, **RENAMED** (`DMonster`→`Occupancy`/`MonsterAt`) | W1 |
| 4 | `world.MonsterView` liveness seam (monsteroccupancy.go:7-11), `State.SetMonsterView` (state.go:33) | GEN | stays — after W2 implemented by `game/monsters.Registry` directly | W2 |
| 5 | `world.PlacementView` + gate rules `RuleMonsterBudget`, `RuleTileOccupied`, `placeRule` (gate.go:37,40,241-256) | GEN | stays | — |
| 6 | `State.CanPlaceMonster` (monsteroccupancy.go:67-101) — bounds, no monster, no player, not visible, not set-piece, not occupied | GEN (the RULE); the `FlagPopulated`-as-set-piece reading is Diablo's encoding of "set piece" | stays; cite stays | — |
| 7 | `posOkPlayer` monster branch (session.go:194-210) | GEN ("a live monster blocks; a corpse does not"); `s.kind == 0 // DTYPE_TOWN` (session.go:200) is **DIA** vocabulary | stays; the `kind == 0` magic number becomes a `LevelKind` enum with a Diablo-supplied "is town" predicate | W1 |
| 8 | `monsters.Registry` — slot array, `active` ids, `Add` (budget → occupy → init), `At`, `Alive`, `Count`, `killCounts`, `died` drain (registry.go:29-170) | GEN | **`game/monsters`** | W2 |
| 9 | `entities.MaxMonsters = 200` baked into `Registry.slots`/`killCounts` (registry.go:37,41; entities.go:47) | **DIA constant** in a GEN struct | the generic registry takes `capacity` from the game's content (`world.PlacementView.MonsterBudget` already carries it — gate.go:78); `200` moves to a Diablo content constant | W2 |
| 10 | `InitMonster` / `InitMonsterMultiplayer` / `initMonsterStats` / `rollHitPoints` (init.go:39-110) | MIX: "roll HP in a range, apply a game-mode floor" is GEN; the `max(HPMin + rnd(HPMax-HPMin+1), 1<<6)` halving (init.go:43, monster.cpp:210-211) and the 1/64 fixed-point scale are **DIA** | GEN: `game/monsters` gets `Spawn(type, tile, dir, rnd)` over a generic `TypeStats`; DIA: the HP formula + fixed-point scale move to a Diablo `StatRoll` override injected into the type record | W2 |
| 11 | `TypeTable` / `TypeStats` / `LoadTypeTable` / `parseMonstdatRow` / `monstdatColumns` (inittypes.go:77-320) | **DIA** (the monstdat.tsv schema: `_monster_id`, `frames[6]`, `monsterClass`, `ai` by enum NAME) | `diablo/gamedata/monstdat` (merge with the existing `monstdat.go` loader, which already holds `AiProc`/`MissileTypeFor`) → emits the GENERIC `game/monsters.Type` | W2 |
| 12 | `TypeStats.PlacementStats()` — "smallest HP InitMonster can leave" (inittypes.go:120-131) | MIX | DIA (it re-encodes the halving rule); after W2 the generic type carries `MinHP` directly | W2 |
| 13 | `MonsterAIID` ordinals + `aiNames` (inittypes.go:17-66) **and** the duplicate `monsterAIID` + `AiProc` table in `gamedata/monstdat/monstdat.go:15-56,104-146` | **DIA — and DUPLICATED today** (two ordinal lists, two name lists, two `AIInvalid = -1`) | ONE Diablo table in `diablo/gamedata/monstdat`; the generic side sees only a `Behaviour` tag on the type record | W2 |
| 14 | `monsterspawn.PlaceGroup` + `placer` (placegroup.go:119-321) — anchor band, rewind/retry, scatter walk, leash, leader-minion transform | **GEN ALGORITHM** with **DIA constants** (`BandOrigin=16`, `BandSpan=80`, `PackRetries=10`, `ScatterIterations=100`, `LeashRadius=4`, `MinionHitPointFactor=2`, constants.go:6-31) and ONE **DIA quirk kept verbatim**: the `deltaX` on both axes vanilla bug (placegroup.go:252-260, monster.cpp:341) | `game/monsters/spawn`: the algorithm with its constants as a `Profile` value; Diablo's profile (incl. the bug flag) is content | W3 |
| 15 | `monsterspawn.IsMonsterAvailable` / `SpawnRule` / `Availability{Never,Always,Retail}` / `GameMode{Retail,Shareware}` (available.go:16-66) | MIX: "a type has a level band and an availability class" is GEN; `Shareware`/`Retail` and `ParseSpawnRule` reading monstdat by **column index** (available.go:28-33) are **DIA** and violate AGENTS.md §7's by-header-name rule | GEN rule in `game/monsters/spawn`; DIA parse in `diablo/gamedata/monstdat` by header name | W3 |
| 16 | `placeWorld` adapter, `PlacePack`, `placeMonsterHandler`, `RegisterPlacement`, `StreamPlacement` (place.go:16-98) | MIX: the handler is GEN; `placeWorld.TransAt` returning 0 (place.go:83-88, the `dTransVal` recorded deviation) is DIA state the world lacks | `game/monsters` (handler) + a generic `RegionAt` on `world.PlacementWorld`; Diablo fills it when DRLG lands | W2 |
| 17 | `attackHandler` / `attackTarget` / `settleAttack` / `applyMonsterDamage` / `tagMonster` (attack.go:63-170) | GEN FLOW: resolve target → possible-to-hit → roll pipeline → apply → tag → death if no life. `myPlayerID = 0` (attack.go:20) and `verbIDAttack = 0` (attack.go:23) are **DIA** encodings | `game/monsters` (flow); `myPlayerID` becomes the hero's id passed by the caller; the verb word stays a `diablo/inputbridge` concern | W2 |
| 18 | `combat.PlrHitMonstCore` + `Ref` (combat.go:82-124) — hit roll `rnd(100)`, clamp 5..95, damage roll, crit, class mods, `<<6`, adjacent `>>2` | **DIA** (exact Diablo formula and constants). The CONCEPT — "to-hit vs armour → damage in a range → modifiers → fixed-point" — is GEN | stays in `diablo/combat` as the Diablo `Resolver` implementation | W2 |
| 19 | `combat.MonsterClass{Undead,Demon,Animal}`, `WeaponType{None,Sword,Mace}`, `Class{Warrior,Rogue,Sorcerer}`, `applyUndeadModifier`/`applyAnimalModifier` (combat.go:21-36,203-236) | **DIA** (Diablo's weapon-vs-class triad; it is a TABLE, not a law) | stays; long-term it becomes a Diablo `classModifier[monsterClass][weapon]` table — still Diablo content | — |
| 20 | `meleePiercingToHit` (attack.go:143-146, player.h:583-590), `calculateArmorPierce` (attack.go:151-153) | **DIA** formula | `diablo/combat` (next to `Ref`) — they are the hero-side half of the same formula | W2 |
| 21 | `possibleToHit` (death.go:21-30), `hasNoLife` (registry.go:147-150, monster.h:488-491) | GEN ("alive" is a predicate on the HP word) with DIA fixed-point (`HitPoints>>6 <= 0`) | GEN: `game/monsters` with an `Alive` strategy; DIA: the 1/64 scale is a Diablo `HPScale` | W2 |
| 22 | `killMonster` / `monsterDeathState` (death.go:38-82) — HP→0, mode Death, goal None, position reset to Old | GEN flow; `monsterModeDeath = 6`, `monsterModePetrified = 15` (death.go:11-12) are **DIA** ordinals | `game/monsters` over generic `State{Alive,Dying,Dead}`; the Diablo `Mode` byte mapping is a Diablo adapter | W2 |
| 23 | `experience.AddExperience`, `SplitMonsterExperience`, `levelUpLoop`, `scaledAward` (experience.go:53-114) | MIX: the FLOW (award → scale by level delta → cap → loop levels) is GEN; the constants `1 + Δ/10`, `200 × level`, `threshold/20`, the multiplayer-only caps are **DIA** (player.cpp:2415-2426) | GEN flow in `game/progression` with an injected `Scale` policy; DIA policy in `diablo/gamedata/experience` | W4 |
| 24 | `NextPlrLevel` / `statDiff` / `ClassVitals` (levelup.go:17-61) | GEN flow ("+1 level, stat points by a rule, vitals by class, refill") with DIA rule (`CalcStatDiff` 5-point rule, player.cpp:2352-2361) | `game/progression` (flow) + Diablo `StatPointRule` | W4 |
| 25 | `RegisterExperience` / `experienceHandler` / `awardKill` / `ProgressionConfig` (progression.go:24-100) | GEN wiring over DIA config | `game/progression` registering on the kernel; the Diablo composition root supplies ladder + vitals + flags | W4 |
| 26 | `isPlayerMinion` keyed on `AI == AIGolem` (progression.go:105-107) — declared deviation from `MFLAG_GOLEM` | DIA | DIA: becomes a generic `Owner`/`Summoned` flag on the monster (every ARPG has summons); Diablo sets it from `MFLAG_GOLEM` when ability flags land | W2 |
| 27 | `StreamRnd` adapter, `Rnd func(int) int`, `RndSource` (init.go:54-72, attack.go:26-31) | GEN | `game/kernel` (it is the kernel's stream→bound adapter, belongs next to `Streams.Draw`) | W2 |
| 28 | `monsters/doc.go` deviation ledger (doc.go:9-39) | DIA content (cites monster.cpp) | splits: mechanism deviations (animation draws, slot reuse) travel with the generic code as "what this port omits"; Diablo-cited items stay in `diablo/gamedata/monstdat` | W2 |
| 29 | `entities.Monster` (monster.go:29-95), `MonsterGoal` (:14-23), `UniqueMonsterNone` (:26) | GEN-shaped data; `UniqueMonsterNone`, `TalkMsg` (TEXT_NONE), `ReducePlayer*` are DIA fields riding the struct | **`game/entities`** (W2b): generic core; DIA fields stay as named "content fields" with a cite | W2 |
| 30 | `entities.Player` (player.go:24-150), `PlrMode` (:161), `SpellCastInfo` (:157) | GEN-shaped; the 64-slot spell book, `SplHotKey[12]`, `LvlVisited[25]`, `DiabloKillLevel`, `OriginalCathedral` are DIA | as #29 | W2 |
| 31 | `entities.ActorPosition` (player.go:120-126), `animation.Info` dependency (monster.go:6, player.go:6) | GEN (`ActorPosition` = 5 tile positions; ADR-008 already ruled `AnimationInfo` → `engine/animation`, adr-008.md:18) | `game/entities` + `engine/animation` | W2b |
| 32 | `entities` donburi components `PlayerComponent`/`MonsterComponent`/… (entities.go:58-78) | GEN | `game/ecs` per AGENTS.md §2 | W2b |
| 33 | `persist.SaveRequestFromSession`, `MonsterRecordFromEntities`, `WriteHeroDemoArchive` (savebuilder.go:60-250) | **DIA** (216-byte `SaveMonster`, `PlayerPack`, `.sv` container) — correctly outside the three layers | stays; after W2b it imports `game/entities` instead of `diablo/entities` | W2b (import flip only) |
| 34 | `cmd/devilutionGo/device_lane.go:131-149` composition root | GEN wiring site | stays; after the waves it composes `game/monsters` + Diablo data | — |
| 35 | `monstdat.tsv` / `unique_monstdat.tsv` / `Experience.tsv` / `classes/*/attributes.tsv` DATA (testdata/gamedata/…) | **DIA** | stays (ADR-013: game tables are CSV) | — |
| 36 | `debug.go:10` `MaxMonsters = 200` DUPLICATE + `DebugEnv` hooks (debug.go:27-46) | DIA constant duplicated in the GEN layer | the debug router takes the capacity from `PlacementView.MonsterBudget` like the gate does | W1 |
| 37 | FUTURE: prefixes/affixes (unique/champion modifiers) | GEN CONCEPT ("a modifier stack applied to a base type"), DIA TABLE (`unique_monstdat.tsv`, `affix` names) | `game/monsters/modifier` (mechanism) + `diablo/gamedata/affix` (table) | future |
| 38 | FUTURE: behaviour classes melee/ranged/caster | GEN ("approach & swing", "keep range & shoot", "cast from range") — the 40 Diablo `MonsterAIID`s are IMPLEMENTATIONS of ~6 generic classes | `game/monsters/ai` (classes) + `diablo/monsters/ai` (Butcher, Gargoyle, Skeleton King…) | future |
| 39 | FUTURE: abilities (the `abilityFlags` column: `SEARCH`, `CAN_OPEN_DOOR`, `IMMUNE_MAGIC`…) | GEN CONCEPT (capability flags on a type), DIA vocabulary | `game/monsters` `Ability` bitset + Diablo's flag-name table | future |
<!-- taxonomy-table:end -->

## The future generic domain (ruled direction, not yet built)

- **Behaviour classes**: `Melee` (approach & swing), `Ranged` (keep range, shoot, ammo), `Caster`
  (keep range, cast, mana), plus `Scavenger`/`Pack`/`Boss` strategies. The 40 Diablo
  `MonsterAIID` values are implementations of these; the generic side dispatches on an opaque
  `Type.Behaviour` tag that the content pack registers.
- **Prefixes and affixes as generic modifiers**: a `Modifier` is a named stat/ability/colour stack
  applied over a base `Type`; `Champion`/`Unique` are N modifiers plus a display name. Diablo's
  `unique_monstdat.tsv` and affix names are one content pack of that mechanism.
- **Abilities as generic data**: capability flags on a type (`SEARCH`, `CAN_OPEN_DOOR`,
  `IMMUNE_MAGIC` …) become a generic `AbilitySet` bitset; Diablo supplies the flag names and the
  behaviour implementations.
- **Butcher is a Diablo monster record carrying ability data** — not a generic concept. The type
  row (`MT_CLEAVER`, `ai=Butcher`, `treasure=Uniq(CLEAVER)`) is content; the generic side sees a
  `Behaviour` tag, a modifier/treasure payload and the ability bits. The generic death flow hands
  those to loot as data; there is no `case AIButcher:` in the generic registry. `Gargoyle`'s
  "keeps its animation on placement" becomes a `SpawnProfile.KeepAnimation` flag set by the Diablo
  adapter, and the Skeleton King's pack of 30 becomes a `Type.SummonRule.PackSize`.

## Consequences

- A second ARPG implements `game/monsters`' `Type`, `Resolver` and `SpawnProfile` and owns no
  Diablo import. Diablo's monster tables become the first content pack.
- Generic-layer names drop upstream abbreviations (`DMonster`→`Occupancy.Monster`,
  `DFlags`→`Flags`, `MAXDUNX`→`SizeX`); kernel `Kind` strings do not change, so **no trace hash
  moves**.
- The simpurity roots stay `internal/game internal/diablo`; the windowed-tag law is untouched
  (the generic monster packages are untagged).
- The Diablo-specific fields that ride `entities.Monster`/`entities.Player` (quest talk, unique
  ids, the 64-slot spell book, `ReducePlayer*`) stay as named content fields with cites: the
  fidelity mandate is the product and the save codec ports them field by field.
- The obligation this ADR creates: the moves land BEFORE the next feature slice in the monster
  domain, otherwise the diablo mechanism package grows before it shrinks.

## References

- goal4 architecture audit triage: `.hermes/lane/goal4/triage.md`
- ADR-008 (three-layer layout; narrowed here for monsters), ADR-018 (kernel vocabulary)
- PR #97 `feat/level-up-chain` (the wave the seam was drawn against)
