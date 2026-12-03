---
# devilGo-onlm
title: 'Item generation: base/affix/unique + durability'
status: completed
type: task
priority: normal
tags:
    - plan:task
    - phase-2
    - items
created_at: 2026-10-15T16:35:17Z
updated_at: 2026-12-02T20:05:16Z
parent: devilGo-nxxo
blocked_by:
    - devilGo-r462
    - devilGo-baxb
---

---
# devilGo-onlm
title: 'Item generation: base/affix/unique + durability'
status: todo
type: task
priority: normal
tags:
    - plan:task
    - phase-2
    - items
created_at: 2026-10-15T16:35:17Z
updated_at: 2026-10-21T11:07:45Z
parent: devilGo-nxxo
blocked_by:
    - devilGo-r462
    - devilGo-baxb
---

# Itemgen

## Goal
SpawnItem/SpawnUnique/affix rolls parity.

## Research
items.cpp:1048,1138,1218-1224,1475,3195,3422; itemdat.h:628-655; T_MASK treasure decode; tests items_test.cpp.

## Scope
internal/gameplay/itemgen.go + affix application + price calc + durability/break flow (player.cpp:505-522).



## Scope (goal6 re-scope 2026-12-01)
Algorithms are DONE (affix/drop half completed; itemgen ported). THIS bean's remaining half: the kill-drop KERNEL wiring + the item byte image — the death->drop hook (KindMonsterDied -> loot), the per-kill GLOBAL LCG re-anchor (SetRndSeed(monster.rndItemSeed) BEFORE the drop roll, monster.cpp:4013-4015 — the reseed law), InitMonster's rndItemSeed = AdvanceRndSeed() (+ the 3 sibling draws, :203-204/:227-228), the item registry on the session (dItem occupancy, the 127 cap, KindItemDropped/KindItemPickedUp), SetupPlan -> entities.Item as a pure projection (diablo/items/build.go), and entities.Item <-> persist.ItemSave.

## Acceptance criteria (replaces prior boxes)
- [x] TDD REDs first: the death->drop hook RED (a kill runs the loot step), the reseed RED (the drop roll draws from the monster's re-anchored stream — a scripted seed proves the stream jump), the registry RED (occupancy + the 127 cap refusal).
- [x] Kill flow order per upstream: XP -> KillCounts -> SetRndSeed(rndItemSeed) -> SpawnLoot, one pass (monster.cpp:4005-4015).
- [x] The drop DECISION calls the ported itemgen (RndItemForMonsterLevel > 40 => none, items.cpp:3258); no new algorithm code.
- [x] Spawn binds rndItemSeed (kernel stream) at InitMonster; SaveMonster writes it non-zero (loadsave.cpp:1571).
- [x] Trace-hash protocol: the goal3/goal5 oracles (44-kills literals, TestPlacePackTraceHashIsDeterministic, the AI stance REDs' GREENs, the CompareSaves capstone) — the trace hash WILL change where the new events land: the allowed-literal-change list is recorded in the wave log BEFORE the change (the hash-change protocol), everything else stays byte-equal.
- [x] Sim purity + import law (game does-not-import diablo; the drop decision reaches game ONLY through an injected interface).
- [x] Estimate: 6.5h human dev (A 2.5 + B 2 + C item share 1 + D 1).


## Acceptance criteria (legacy boxes kept below for audit)
- [x] 10000-seed histogram parity (epic criterion) for 3 classes
- [x] Unique availability + min-level gates tested
- [x] Durability break removes equipment + CalcPlrInv call verified

## Libraries
- stdlib only (no third-party deps at this stage)

## Skills for coder
- \`~/.agents/skills/coding-rules/SKILL.md\` — read fully BEFORE acting
- \`~/.agents/skills/ponytail/SKILL.md\` — read fully BEFORE acting
- \`~/.agents/skills/go-dev/SKILL.md\` — read fully BEFORE acting
/home/blaze/.agents/skills/go-tests/SKILL.md — distribution tests

## Dependencies & blockers
devilGo-r462, devilGo-zvwd.

## Open questions
None.


## Fidelity & TDD gates (program mandate devilGo-i56j — binding)
- [x] TDD: failing test written FIRST (golden / C++-fixture parity / unit — per domain) before implementation; PoW includes the failing→passing run.
- [x] 1:1 parity evidence in PoW: state-hash vs C++ fixture, golden file, byte-compat roundtrip, or row-exact data table (pick per domain; no approximations).
- [x] Any deviation from devilutionX behavior requires a recorded decision entry in this bean + requirements doc — otherwise it is a defect.

TRIAGE 2026-10-16 (pi-as-brainer wave, 93-bean sweep): NEEDS-WORK:scope-overlap-with-devilGo-baxb (canonical = baxb; narrow or merge)


## IMPL NOTES (triage 2026-10-16)
1 root: coarse itemgen task (= devilGo-onlm) predating the phase-7 split; scope overlaps devilGo-baxb on SpawnItem/SpawnUnique/affix rolls.
2 local: beans show ✓; SpawnUnique items.cpp:3195 ✓; durability break + RemoveEquipment + CalcPlrInv player.cpp:505-510 ✓; T_MASK/T_NODROP/T_UNIQ monstdat.h:86-88 ✓; deps devilGo-r462→r462 ✓ live, devilGo-zvwd→devilGo-zvwd ✓ live.
3 online: n/a
4 solution: deconflict with baxb — narrow this bean to durability/break flow + price-calc wiring + integration (baxb owns the SpawnItem decision tree + affix algorithms, and says it blocks devilGo-onlm); add blocked_by devilGo-baxb + devilGo-2j8j; remap; S2.
5 understanding: game-layer glue consuming diablo-layer tables (2j8j) and algorithms (baxb); its unique AC overlaps baxb's sharper distribution tests.
6 repro: beans show devilGo-onlm; beans show devilGo-baxb (compare Scope sections); sed -n '505,522p' devilutionX/Source/player.cpp
7 fix: beans update devilGo-onlm --blocked-by devilGo-baxb; then body-replace Scope sentence "internal/gameplay/itemgen.go + affix application + price calc + durability/break flow" → "durability/break flow (player.cpp:505-522), price-calc wiring and integration; SpawnItem/affix algorithms owned by devilGo-baxb".
8 validation: beans show devilGo-onlm shows new edge + narrowed scope; no double-ownership with baxb.
9 related: devilGo-baxb, devilGo-2j8j, devilGo-rfrj, devilGo-0qnd
VERDICT: NEEDS-WORK:scope-overlap-with-devilGo-baxb (canonical = baxb; narrow or merge)


LAYOUT MAP (2026-10-16): Appendix E paths superseded by AGENTS.md three-layer (engine/game/diablo, cmd/devilutionGo[-headless]) — mapping table in milestone devilGo-i56j. Re-point Scope paths at claim time.

Seam resolution (triage): scope narrowed to inventory/Talker subsetting ONLY (NOT stores — stores core lives in devilGo-baxb); canonical stores core = devilGo-baxb (single-source pointer).

Fix pass 2026-10-16: NEEDS-WORK items addressed — verdict TRIAGED-OK (resolved).

## Architecture guardrails (tech-debt triage 2026-11-12, binding for this bean's lane)

Source: the ok51 tech-debt triage (task-techdeptTriage-brainer) — these are the
lessons from the mistakes already made, applied BEFORE this bean starts. The
contract for this bean restates whichever apply; violating one is a review
REQUEST-CHANGES, not a debate.

1. Event sourcing (ADR-018): state changes this bean introduces go through
   kernel Commands with Gate rules and emitted Events — never direct mutations
   or a private callback bus. New Kind names live in the kernel package
   (law 5), defined per-domain WITH this wiring (no wholesale definition wave,
   no side-channel kinds). Presentation reads events only; it never writes sim
   state.
2. Layering (ADR-008): this bean's package imports only from its own layer and
   below (engine < game < diablo). Check the import direction BEFORE writing
   code; a generic mechanism never lands under internal/diablo, and diablo
   semantics (pcurs ordinals, PLR_MODE, panel flags) never leak into
   internal/game or internal/engine.



## Findings 2026-12-01 (goal6 triage)
Reseed law: monster.cpp:4013-4015 (SetRndSeed BEFORE SpawnLoot — every later AI roll draws from the re-anchored stream). InitMonster draws: :203-204, :227-228. Census: dropped_items 17, 31 kills across 7 types, active_monsters 88 (each SaveMonster carries a 4-byte rndItemSeed). The compared surface table + trace-hash literal-change protocol in .hermes/lane/goal6/triage.md. Skills added: port-parity-testing, tdd.



## Proof of Work (goal6 wave, parent-verified at HEAD 44c76d9)
- REDs observed first at every seam (the death->drop hook, the reseed jump, the registry cap, the hero-block image, the quest projection); GREENs per commit: 5414534, 24de2fe, 7e61ce8, 44c76d9 on feat/content-parity-drops-quests-items.
- Kill-flow order proven by device_lane_drops_test.go:38-73: a production-lane kill yields a KindItemDropped whose Roll == the monster's RndItemSeed; the export carries the floor (:78-110).
- The negative-space pin: internal/integration/drops_parity_test.go runs 31 census-typed kills through the production attack handler, exports via SaveRequestFromSession, and diffs against the committed reference (demo_0.parity_diff_keys.tsv, 215 keys; game.quests. sections asserted equal).
- Full gate battery (parent run): gofmt clean; build+vet both tags green; scripts/lint.sh executable-surface PASS; untagged suite 0 FAIL; windowed pair 144 passed; just parity ok; just data-audit residual unchanged; beans-lint 8 non-blocking warnings.
- Review: round 2 static re-review verdict APPROVE (production reach measured on the tree; device_lane.go:117-128/:241-244, lane_content.go:108-113, lane_export.go:44-79, session.go:98-139 -> drop.go:98-127).
- PR: https://github.com/bmcszk/devilutionGo/pull/99 (ci, parity, bench all pass).
- Residual: none for the re-scoped/narrowed scope; grid packing, belt hotkeys, gold stacks, and the stock premium CONTENT stay deferred with named homes (the stores + inventory features).
