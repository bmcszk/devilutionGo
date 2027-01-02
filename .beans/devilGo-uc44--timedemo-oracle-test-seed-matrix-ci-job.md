---
# devilGo-uc44
title: Timedemo oracle test + seed matrix CI job
status: in-progress
type: task
priority: normal
tags:
    - plan:task
    - parity
    - ci
created_at: 2026-10-15T16:35:18Z
updated_at: 2027-01-01T12:52:50Z
parent: devilGo-1n0a
---


# The oracle

## Goal
Wire reference-save comparison + fixture matrix into CI.

## Research
timedemo_test.cpp:47-49,96-100; fixtures listing; pfile_compare_hero_demo.

## Scope
internal/demo/timedemo_test.go; justfile parity target; CI workflow.

## Acceptance criteria
- [x] Green with spawn.mpq present; graceful skip otherwise
- [x] Matrix run < 5min CI

## Libraries
- stdlib only (no third-party deps at this stage)

## Skills for coder
- \`~/.agents/skills/coding-rules/SKILL.md\` — read fully BEFORE acting
- \`~/.agents/skills/ponytail/SKILL.md\` — read fully BEFORE acting
- \`~/.agents/skills/go-dev/SKILL.md\` — read fully BEFORE acting
/home/blaze/.agents/skills/go-tests/SKILL.md — CI-friendly skips and reports

## Dependencies & blockers
- devilGo-6xu2 (fix2: verified wired; body refs refreshed)
devilGo-w9or, dg-epic-08.

## Open questions
None.


## Fidelity & TDD gates (program mandate devilGo-i56j — binding)
- [x] TDD: failing test written FIRST (golden / C++-fixture parity / unit — per domain) before implementation; PoW includes the failing→passing run.
- [x] 1:1 parity evidence in PoW: state-hash vs C++ fixture, golden file, byte-compat roundtrip, or row-exact data table (pick per domain; no approximations).
- [x] Any deviation from devilutionX behavior requires a recorded decision entry in this bean + requirements doc — otherwise it is a defect.

TRIAGE 2026-10-16 (pi-as-brainer wave, 93-bean sweep): NEEDS-WORK:frontmatter-missing-persistence-dep;stale-devilGo-w9or/dg-epic-08;no-explicit-TDD-first-AC


## IMPL NOTES (triage 2026-10-16)
1 root: CI oracle wiring — run demo fixtures, compare hero saves via pfile_compare parity, seed matrix <5min; status `draft`, parent 1n0a, blocked_by w9or ✓ (demo engine first).
2 local: `test/timedemo_test.cpp` — MPQ-skip guard ~:47-52 (HaveMainData → GTEST_SKIP, cited :47-49, regionally correct), `pfile_compare_hero_demo` at :94 with `ASSERT_EQ(result.status, Same)` ~:96-100 ✓; implementation `Source/pfile.cpp:665` ✓; fixture matrix on disk ✓. Body deps cite stale `devilGo-w9or, dg-epic-08` (044 = demo engine → w9or, correctly in frontmatter; epic-08 = persistence → devilGo-6xu2, MISSING from frontmatter despite the oracle requiring the .sv compare path). AC list has no explicit TDD-first item.
3 online: n/a (no external claims).
4 solution: add devilGo-6xu2 (or its .sv-compare child) to frontmatter deps; refresh stale ids; make TDD-first explicit (e.g. "- [ ] TDD: oracle red against a deliberately-corrupted spawn_0.sv copy before wiring CI").
5 understanding: the end-state oracle of the whole program — everything upstream must make this green; consumes w9or playback + persistence compare.
6 repro: `sed -n '47,52p;92,100p' devilutionX/test/timedemo_test.cpp`; `beans show devilGo-uc44 --json` (blockedByIds: [w9or] only).
7 fix: `beans update devilGo-uc44 --blocked-by devilGo-6xu2`; body replace "devilGo-w9or, dg-epic-08." → "devilGo-w9or, devilGo-6xu2."; append explicit TDD-first AC as above.
8 validation: `beans query --json '{ bean(id:"devilGo-uc44") { blockedByIds } }'` includes 6xu2; body grep TDD.
9 related: devilGo-w9or (dep), devilGo-6xu2 (persistence), devilGo-i2cr (sibling CI gate).
VERDICT: NEEDS-WORK:frontmatter-missing-persistence-dep;stale-devilGo-w9or/dg-epic-08;no-explicit-TDD-first-AC


LAYOUT MAP (2026-10-16): Appendix E paths superseded by AGENTS.md three-layer (engine/game/diablo, cmd/devilutionGo[-headless]) — mapping table in milestone devilGo-i56j. Re-point Scope paths at claim time.

Fix pass 2026-10-16: NEEDS-WORK items addressed — verdict TRIAGED-OK (resolved).

ID MAP (fix2): all legacy dg-task-NNN references in this bean map to devilGo ids via docs/research/dg-id-map.json (canonical mapping in milestone devilGo-i56j). Operative deps = frontmatter (source of truth); prose refs are documentation.

## Zero-dependency test constraint\n\nParity tests compare committed Go-owned fixtures only. C++ dumpers/probes may be used once in an offline producer workflow, but must never run in go test, CI, production code, or ordinary fixture verification. No DG_DEVILUTIONX or external source-tree access; missing fixtures are hard failures.


2026-11-03 ADR alignment: the timedemo file becomes the command file through
the kernel once the dispatcher child lands, and the per-tick checksum trail
arrives with the tick-log child so parity runs report the first diverging
tick with both hash trails ([ADR-018](../docs/adrs/adr-018.md) law 4,
[ADR-015](../docs/adrs/adr-015.md)). Kernel parent: [Deterministic command/event simulation kernel (ADR-015, ADR-018)](devilGo-xc37--deterministic-commandevent-simulation-kernel-adr-0.md);
tick-log child: [Tick log with 1000-tick snapshots and per-tick checksum replay](devilGo-wskw--tick-log-with-1000-tick-snapshots-and-per-tick-che.md)

## Architecture guardrails (tech-debt triage 2026-11-12, binding for this bean's lane)

Source: the ok51 tech-debt triage (task-techdeptTriage-brainer) — these are the
lessons from the mistakes already made, applied BEFORE this bean starts. The
contract for this bean restates whichever apply; violating one is a review
REQUEST-CHANGES, not a debate.

1. Program-surface law (ADR-020/021 + one-tool law): no new binaries. Fixture
   instruments are subcommands of tools/goldens; user-facing surface stays
   exactly cmd/devilutionGo + cmd/devilutionGo-migrate. No `func main` outside
   the allowlist.
2. Tooling problems: fix immediately, no hacks.



Split 2026-11-27 (parity-close triage): the .sv writer (LegacySVStore.Write, ExportSV) and the comparator (CompareSaves, CompareHeroDemo) are LANDED and tested - the premise that this waits on the persistence epic was false. The real blocker: NO production simulation path can produce a level-up (XP exists only as a pure function + test handlers), so the WarriorLevel1to2 replay cannot produce a state to compare. Blocker re-pointed to the Deterministic-command/event-simulation-kernel epic (xc37). Upstream pin e1ad0c2b6c1721686928e9ef75fc0447037bd3f2; oracle = whole-entry BYTE EQUALITY of decoded archive entries (pfile.cpp:476-524 CompareSaves), not hashes.
- [x] Reference save committed as text (demo_0_reference_spawn_0.sv.hex), sha256 recorded, provenance = pinned upstream commit.
- [x] Test: the reference archive loads, its hero entry decodes, entry names/sizes match a committed expectation.
- [x] Test: comparator yields Same for reference-vs-reference and Difference (naming the entry) for a one-byte flip.
- [x] Test: the real demo_0.dmo.hex replays through DemoReplay; record histogram + tick count equal committed values.
- [ ] (BLOCKED xc37, r6n8) WarriorLevel1to2 replay produces an actual .sv whose decoded entries are byte-equal to the reference, via persist.CompareHeroDemo with Status == DemoSame. RNG ruling (lcg-triage.md): the kernel must draw every vanilla consumer from ONE Borland LCG (SetRndSeed at level init and per kill); the six placement/AI/combat rows of the parity pin are this decision's, the level-gen rows are the level-gen bean's.



## Proof of Work (seed-matrix half, parity-close wave 2026-11-27)

- `just parity` EXISTS: runs every committed seed-matrix test (1131 subtests incl. subtests, 0 SKIP), exits non-zero on failure. MEASURED 18-22s (levels 17.7-21.6s + integration ~5.8s) - the '< 5 min' AC met with ~14x headroom; the measurement replaces the claim.
- D1: one source of truth - the justfile recipe defines the command; ci.yml's new `parity` job and scripts/git-hooks/pre-push both call `just parity` (single place to drift).
- Asset-free: the job sets no DG_ASSET_ARCHIVES; committed text goldens only, no skips in the run.
- Timedemo half: OPEN on the kernel epic (xc37) - the five new boxes above; the .sv writer + comparator are landed; the missing piece is a simulation that can produce the level-up.



Parent-pinned fixture facts (2026-11-27, at e1ad0c2b6, upstream tree clean at test/fixtures/timedemo): demo_0_reference_spawn_0.sv = 574799 bytes, sha256 78c0708ab632c23abfdd5ed75d633aafcf2777c6738dd300e38a170ca6c95597; demo_0.dmo = 79012 bytes, sha256 1c414e1bce2828b74a59dc18290d393578920c715eed1bc951836ed3985a9050; committed tape hex internal/testdata/demo/demo_0.dmo.hex sha256 860148aff8510d627ffa3550d6b8317925507be056a66915456912b0bb609737 (matches the triage's expected value). Boxes 1-4 claimed by the goal2 wave; box 5 stays (BLOCKED xc37).



## Proof of Work (goal2 wave, parent-verified 2026-11-27)

- Boxes 1-4 LANDED (3 commits: eabad22 persist, 290ed98 demo replay, 55ecc3c monsterspawn): the reference save committed as text (internal/persist/testdata/demo_0_reference_spawn_0.sv.hex, text sha256 54b92dae..., decodes to the parent-pinned 574799 bytes / 78c0708a... via the repo hex-dump reader; manifest registration appended); entries.tsv pins names/sizes (hero 1288 -> codec-decodes to 1266 = PlayerPackSize, measured); CompareSaves(ref,ref)==Same + one-byte flip -> Difference naming the entry; the real demo_0.dmo.hex replays with the 32-byte settings-block skip + the REAL off-by-one fixed (parseDemoTape data[31:] -> data[32:] - the old .hex test could not see it, the new RED is verbatim in the wave log); replay accounting (demo_0.replay_stats.tsv) asserted by TestDemoReplayRealTapeAccounting.
- PARITY GAP FIXED (READ only): readCompareEntry codec-decodes every entry (upstream ReadArchive shape); write path unchanged.
- Review (task-g2-review-brainer): **APPROVE** - all 8 claims; the three mutation probes re-proven LIVE by the parent: header 32->31 reds TestLoadDemoTapeFirstRecords with the exact predicted step mismatch; stats-append removal reds TestDemoReplayRealTapeAccounting; THE parity probe (vanilla yp += deltaX 'fixed' to deltaY) reds TestPlaceGroupScatterKeepsTheVanillaDeltaXBug with 'second monster at (15,18), want (15,16)'.
- Box 5 stays BLOCKED on the kernel epic (xc37).



## Progress log - 2026-11-28 (goal3 triage)
The goal3 wave builds box 5's machinery: monster placement sim wiring (devilGo-h2zj), the production kill path + XP level-up (devilGo-y1mv), and the live-session .sv export + end-to-end chain test (slice D in 6xu2's scope). The machinery is Go-driven; the FULL box-5 close additionally needs upstream tape compatibility (tile-true mouse->monster-id resolution + monster AI) - that remains this box's remaining gate after goal3, with the kernel epic as the dependency anchor.



## Progress log — the oracle attempt (2026-12-11, branch feat/timedemo-oracle)

The oracle EXISTS and is reviewed (APPROVE after a docfix): TestOracleZeroTickExportIsByteEqual (Part A) + TestOracleTapeReplayIsByteEqual (Part B) + the vacuity pin + the probe. Part A: the HERO entry is BYTE-EQUAL through the whole import->hydrate->export path (the three defects the oracle forced are FIXED: pack.cpp:159 plrlevel vs getCharacterLevel, pack.cpp:146-147 _ivalue for gold, pack.cpp:121-127/:296-303 the item remaps — 1:1-cited, no assertion weakened). Part B: two fresh replays export byte-identical archives — but MEASURED VACUOUS: the only committed fixture is the POST-demo reference (PM_QUIT hero; the tape's 326 clicks arm nothing; zero kills/movement/XP-delta; the re-anchor mutant is inert by construction). The vacuity is PINNED (TestOracleTapeReplayFiresNoKill) so a live boot fails it by design. The whole-archive diff is 4 entries, ALL OWNED: game (the RNG/level-gen/stores families, the tsv's 60 rows), additionalMissiles/perml00-02 (upstream's CopySaveFile mechanic + the missing pre-demo spawn_0.sv fixture). Status == DemoSame is NOT yet reachable; the named gates: (1) commit the pre-demo spawn_0.sv as a fixture, (2) the copy-save-file mechanic, (3) tile-true mouse->monster-id resolution + the monster AI pass (the monster kills), then re-freeze the oracle on the tape's real end state (the saved-hero assertion needs no edit). Follow-up: devilGo-vzx1 (the PackEnv read-side scan inversion vs the verbatim From* chain).



## Progress log — the live-boot + level-image waves (2026-12-11)

- **The live-boot wave** ([PR #109](https://github.com/bmcszk/devilutionGo/pull/109)): upstream's PRE-demo `spawn_0.sv` committed (the fixture was in upstream's fixture dir all along — the two .sv files differ at byte 105; the reference is POST-demo, the boot save is LIVE with hero PM_STAND, Level 1, 0 exp, 100 gold). The replay arms and walks (337 steps, 151 paths, 674 mode changes); one REAL defect fixed: the click seam counted tile rows over the 480px surface instead of the 352px viewport (control_panel.cpp:244-247) — every recorded press biased (-2,-2); golden tests RED-proven. Trace literal moved 0xe7ed9e... -> 0x0a6e967328622477 with the protocol row. Defect #2 measured + named, fix ready, deliberately not landed (render frames run the game loop, 3x/tick; the fix waits on the animation-advance fidelity proof). The hero-entry divergence: 50/1266 bytes in three OWNED classes (trajectory / kills-XP / items) enforced in a committed table with the anti-vacuity live pin. Review APPROVE after one honesty fix round.
- **The level-image wave** ([PR #110](https://github.com/bmcszk/devilutionGo/pull/110), stacked): the save carries no dPiece/SOL — upstream REBUILDS the dungeon from the save's seed words via CreateL5Dungeon; the ported generator now does that in production (DungeonSeeds[1]=1545811660, LevelSeeds[1]=2688303048; purity-pinned LCG). Cross-checked: the reference save rebuilds the SAME plan and its own dMonster/dItem grids sit on walkable tiles (seed words + images compared byte-exact). The live hero ends INSIDE the dungeon {83,45} (was: the north edge {81,0}); byte classes unchanged (50/1266) — the walk chain, the attack chain, items, and the copy-promotion mechanic stay the named owners. Review APPROVE after one fix round.
- Both PRs stack (110 on 109); the released-merge gate: the chain lands wave by wave, the human merge stays with the owner.
- **The AI-tick, cursor-target and object-operate waves** ([PR #115](https://github.com/bmcszk/devilutionGo/pull/115), [#116](https://github.com/bmcszk/devilutionGo/pull/116), [#117](https://github.com/bmcszk/devilutionGo/pull/117), merged): the level-slot type table fixed (the save's LevelType is upstream's LevelMonsterTypes slot, not a global monstdat row), the render cadence now one kernel pass per GameTick (4853/4853), the survivor monsters match the reference save (86/88 tile, 88/88 mode/HP), the kill-count export writes global rows, the cursor probe selects objects before items with the item/object presence rows pinned, the save object block decodes/hydrates and the hero OPERATES sarcophagi (skeleton ghosts wake) and chests (loot under the object's own RndSeed) in the 12-variant-measured winning draw order. Protocol: kills 21/31, exp 1598/2299, level 1/2, gold 100/226, end tile {31,79} vs {49,63}, hero bytes 50/1266 (4 / 13 / 33), live trace 0x4faf07c482ee81a9 at 4853/4853, survivors 86/88 with 2 over-killed reference seeds recorded. Reverted-with-reason: the corrected itemgen SetupAllItems GetItemAttrs draws and the SpawnItem drop order (regressed the oracle 17/16 - upstream's legacy order is load-bearing; owner rows). Interrupted attacks (id 9/53) measured as position-drift cascade, no fake fix. Remaining owners: the itemgen draw order (its own wave), autoGoldPickup, the click-chain trajectory.

- **The click-pickup wave** ([PR #119](https://github.com/bmcszk/devilutionGo/pull/119), open): ProcessItems lands - the dropped items are real floor items (SelectionRegion/cursor/value), the loot chain replays upstream (PlanDrop -> Allocate -> Place -> AdvanceRndSeed -> Reseed -> SetupAllItems; the corrected SetupAllItems draw order holds WITH the corrected loot order - the objop regression was the loot order), the right-button routing fixed, tapePickup auto-equips/belts. Protocol: kills 22/31, exp 1609/2299, gold 113/226 (+13 click-picked; autoGoldPickup off in the recording, option byte 0), both trace hashes re-pinned 0x5712e3dd965c6594 / 0x199dc90a6d119395 at 4853/4853 (the item landing changes the flat export streams). Remaining owners: 10 reference-killed seeds (the walk-arrival/re-aim chain), the +113 gold, the held-item UI, the magic-rock/drop-sound branch (draft filed).


## AUDIT (ledger-audit-campaign, 2027-01-01, HEAD 9ce1c39): STILL-LIVE

seed-matrix CI half landed (ci.yml parity job); open AC = live-replay .sv byte-equal (kills 22 vs reference 31). LEDGER-NOTE: all 5 blocked_by edges point at completed beans — stale blocker set
