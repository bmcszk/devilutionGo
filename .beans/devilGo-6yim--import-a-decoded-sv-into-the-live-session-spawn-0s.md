---
# devilGo-6yim
title: Import a decoded .sv into the live session (spawn_0.sv -> entities.Player + grids + registry); the timedemo tape starts from a LOADED hero
status: completed
type: task
priority: high
created_at: 2026-12-01T21:49:14Z
updated_at: 2027-01-01T14:45:29Z
parent: devilGo-6xu2
---

# Import a decoded .sv into the live session (spawn_0.sv -> entities.Player + grids + registry); the timedemo tape starts from a LOADED hero

## Goal
The timedemo oracle needs the tape to run FROM the reference save's initial state: decode spawn_0.sv through the project's readers and hydrate a live session (entities.Player, world grids, the monster registry, items). Root cause: the upstream timedemo sets gbLoadGame = true and boots from the reference save (timedemo_test.cpp:69-76 -> diablo.cpp:2712-2715); every Go session boots a fresh warrior, and the compared game stream's 21680-byte player block has NO decoder — so the hero's load state (gold 226, level 2, nine items, visited levels) cannot reach a session at all. Upstream pin e1ad0c2b6; the goal6 triage (.hermes/lane/goal6/triage.md) filed this as the prerequisite the goal5 triage named but never landed (the ledger defect).

## Acceptance criteria

Root cause (recorded in the bean): the upstream timedemo sets `gbLoadGame = true` and boots from
the reference save (timedemo_test.cpp:69-76 → diablo.cpp:2712-2715); every Go session boots a fresh
warrior, and the compared `game` stream's 21680-byte player block has NO decoder — so the hero's
load state (gold 226, level 2, nine items, visited levels) cannot reach a session at all.

- [x] TDD first: PoW carries the RED run for every RED in 1a–1d (compile RED only for the new
      decoder surface, always paired with a behavioural RED).
- [x] `persist.DecodePlayerBlock` is the exact inverse of `ComposePlayerBlock`: `decode(encode(p))`
      reproduces every field `entities.Player` carries and every `PlayerBlockWords` word; the
      writer's `_pAFNum` placeholder (`out.i32(0)`, playerblock.go:286) is GONE — the block reads
      the entity's `_pAFNum`. Pinned by a round-trip test AND by the census: decoding the reference
      block yields `_pGold 226`, `Level 2`, `_pExperience 2299`, `_pNumInv 2`, the verbatim
      `InvGrid`, nine items — every value READ from `demo_0.reference_items.tsv` at runtime, never
      a literal.
- [x] `persist.DecodeMonsterSave` round-trips the monster record; 88 records decode, each with a
      non-zero `rndItemSeed` (the goal6 triage's finding — a fresh spawn writes zero).
- [x] `KindHydrateSession` writes the loaded grids (dFlags incl. Lit/Visible/Explored, the four
      occupancy maps, Trans), the hero (`world.State.RestoreHero` — the hero tile equals the
      header's `view (49,63)`), the 88 monsters (`Registry.Restore`, consuming NO vanilla draw —
      a scripted-stream test proves the stream state is unchanged), the 17 floor items, the kill
      counts and the level seeds; it emits `KindSessionHydrated{level, heroTile, 88}`.
- [x] The gate refuses a second hydrate (`RuleAlreadyLoaded`, ADR-018 law 6) and a hydrate over a
      session that raised a hero via `CreatePack` — the two boot paths are exclusive.
- [x] **THE PIN (import equals export):** `internal/integration/import_export_parity_test.go` —
      reference `game` entry → hydrate → export with ZERO ticks → `DetailDiffEntry` → the
      differing-key set is exactly `committed − load-state keys`. By name, ABSENT from the diff
      after this wave: `game.player._pGold`, `_pLevel`, `_pNextExper`, `_pExperience`, `_pNumInv`,
      `InvGrid`, every `game.player.item.*` row, the eight HP/mana words, `_pIMinDam/_pIMaxDam/_pIAC`,
      `_pStrength/_pDexterity/_pBaseStr/_pBaseDex/_pBaseVit`, `_pLvlVisited 3`, `pDungMsgs`,
      `pOriginalCathedral`, `_pName`, `_pInvincible`, `_pAblSpells/_pRSpell/_pSBkSpell/_pSpell/_pSplHotKey`,
      and every `game.PremiumItems.*`, `game.AvailableItems`, `game.ItemCount`,
      `game.UniqueItemFlags`, `game.AutoMapScale`, `game.AutomapActive` row. STILL present, by
      name: every `game.monsters.*`, `game.levelSeeds.*`, `dObject`, `dCorpse`, object-count and
      `view*` row (their owners above) and the play-state `game.player.*` rows (wave 2). The test
      reads `demo_0.parity_diff_keys.tsv` at runtime and a vanished row FAILS it until the list is
      updated deliberately with this wave's name in the commit.
- [x] Determinism: two hydrates from the same bytes produce equal `TraceHash` and equal exported
      entries; no `time.Now`, no `os.Getenv`, no map iteration reaches the hydrate path (`go vet`
      + the sim-purity gate).
- [x] The demo replay path boots from the save: `DemoReplay` with a hydrate source emits
      `KindSessionHydrated` before the first input event; `cmd/devilutionGo --headless` can run the
      tape from the committed reference (the `gbLoadGame` path).
- [x] **Recorded deviation:** `CreatePlayer`'s `SetRndSeed(SDL_GetTicks())` (player.cpp:2285) is a
      wall-clock seed the loaded path never runs — this wave does NOT port it; written in the bean
      and in the package doc with the fresh-game boot as its home.
- [x] Sim-pure; `go list -f '{{.ImportPath}}: {{join .Imports " "}}' ./internal/game/... | grep
      internal/diablo` → empty (the codecs stay in `internal/persist`, which already imports
      `entities` + `diablo/inventory`); `gofmt -l` empty; `go vet` rc0; `golangci-lint` 0 issues;
      `go test -count=1 ./internal/...` all ok; `just parity` ok.
- [x] **Trace-hash protocol:** this wave adds commands and events and moves NO existing oracle's
      literal (the landed session tests boot fresh and never hydrate). The PoW states that
      explicitly with the unchanged hashes of `TestLevelUpChain*`, `TestDropsParityDiff…`,
      `TestPlacePackTraceHashIsDeterministic` pasted; if any moves, OLD→NEW with the reason.
- [x] `Estimate: 7.5h human dev` (1a 2 + 1b 2.5 + 1c 2 + 1d 0.5 + slice 0 0.5).
- [x] **STAYS OPEN after this wave (named):** the play-state `game.player.*` rows (wave 2); the
      light/vision grids (wave 3); every level-gen/RNG-residual row ("World level init").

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
Filed by the parent 2026-12-01 per the goal6 triage (task-g6-triage-brainer): needs its own research pass before todo. Parent: Persistence feature.



## Findings 2026-12-03 (goal7 triage)

The 98 game.player.* keys split three ways: ~62 are LOAD state (this wave's), the middle third is play state (wave 2: hero destination actions), the rest is frames/anim (also wave 2). This wave owns: gold 226, level 2, experience 2299, the nine items + InvGrid, the eight HP/mana words, the base-stat words, _pLvlVisited 3, pDungMsgs, pOriginalCathedral, _pName, the spell/hotkey words, and every PremiumItems/AvailableItems/ItemCount/UniqueItemFlags/AutoMapScale/AutomapActive row. Named-deferred: the play-state rows (wave 2), the light/vision grids (wave 3), every level-gen/RNG-residual row (World level init).

## Estimate

7.5h human dev (1a 2 + 1b 2.5 + 1c 2 + 1d 0.5 + slice 0 0.5).


## Triage

Delegated read-only brainer triage 2026-12-03 (task-g7-triage-brainer, model _brainer, sentinel TASK-G7-TRIAGE-DONE), full verdict .hermes/lane/goal7/triage.md: three waves ruled (import 7.5h -> vision 4h -> actions 9h), this bean's sections above are the triage's verbatim.


## Libraries

- stdlib only (the codecs are the repo's own persist/diablo readers)



## Proof of Work (wave 1, parent-verified 2026-12-04)
- 5 wave commits + 5 fix commits on feat/timedemo-loaded-session (HEAD 7859fbb, PUSHED, remote == head). DecodePlayerBlock inverts ComposePlayerBlock (the _pAFNum placeholder gone); DecodeMonsterSave round-trips 88 records with non-zero rndItemSeed; KindHydrateSession writes the grids + the hero (view 49,63) + 88 monsters consuming NO vanilla draw + 17 floor items + kill counts + level seeds, gated by RuleAlreadyLoaded; the tape boots from the save (KindSessionHydrated before the first input).
- THE PIN: import equals export with ZERO ticks; the differing set is exactly committed - load-state keys, read from demo_0.import_export_diff_keys.tsv at runtime (a vanished row FAILS the test); gold 226 / level 2 / the nine items / the premium stock rows all ABSENT after the fix round.
- The REAL end-to-end proof (post-fix): ticks=14560 commands=9589 hydrated=true hash=0x5f76fe9936c27d6f, monsters=88 floor=17 level=1 hero_gold=226 — the wave's first "proof" was an empty-session artifact (FNV offset basis) and is marked CORRECTED in the wave log.
- The plrlevel fix: PlrLevel on the entity (the review's option 1), RED-when-reverted shown, the entities size pin unchanged (20608).
- Determinism: two hydrates -> equal TraceHash; sim purity + the import greps clean; the trace-hash protocol: the B1 fix moved the tape's hash (recorded OLD->NEW with the reason); the oracle literals (LevelUpChain/DropsParity/PlacePack) unchanged — parent re-ran, green.
- Review: round 1 REQUEST-CHANGES (B1 empty-session tape, B2 plrlevel, claim 6), fix round landed all, round 2 re-review verdict APPROVE (each finding confirmed on disk).
- Residual: the play-state player rows (wave 2: hero destination actions), the light/vision grids (wave 3), the level-gen/RNG-residual rows (World level init) — all named.


## CLOSE-AUDIT (closure-audit-campaign, 2027-01-01, HEAD 1d42a22): VERIFIED

Wave batch re-verified the PoW claims against the live tree: named symbols/files present, cited tests exist, targeted package tests green.
