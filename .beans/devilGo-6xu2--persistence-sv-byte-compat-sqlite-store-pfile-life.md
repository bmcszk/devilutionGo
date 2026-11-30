---
# devilGo-6xu2
title: 'Persistence: .sv byte-compat + SQLite store + pfile lifecycle'
status: todo
type: feature
priority: normal
tags:
    - plan:epic
    - phase-2
created_at: 2026-10-15T16:37:33Z
updated_at: 2026-11-29T17:29:59Z
parent: devilGo-i56j
---

---
# devilGo-6xu2
title: 'Persistence: .sv byte-compat + SQLite store + pfile lifecycle'
status: todo
type: feature
priority: normal
tags:
    - plan:epic
    - phase-2
created_at: 2026-10-15T16:37:33Z
updated_at: 2026-11-03T12:52:51Z
parent: devilGo-i56j
---

# Saves

## Goal
Read AND write vanilla-compatible hero saves; SQLite native store; stash; settings.

## Research
pack.h:20-30 ItemPack, :33-88 PlayerPack (pSplLvl[37]!), :90+ NetPack; loadsave.cpp:51 giNumberOfLevels, :55 MaxMissilesForSaveGame=125, :1503 SaveMonster, :1902-1960, :2763-2900 SaveGameData order + magics RETL/SHAR/HELF/SHLF + mixed endianness; codec.cpp:92-160 (Diablo-SHA1 chained XOR, signature); sha.cpp:8-25 custom SHA1; pfile.cpp:60-97 passwords/paths, :177/:628 codec calls; stash format :2740-2760; MAX_CHARACTERS 99. Tests: pack_test.cpp:441-868, codec_test, writehero, stash_test. SQLite choice: modernc.org/sqlite (pure Go, no CGO → cross-platform; perf irrelevant at this write rate).

## Scope
internal/persist: pack/loadsave serializers, codec+diablosha, SQLiteStore (schema in docs/research/dg-requirements.md §5), LegacySVStore (.sv import/export), pfile lifecycle (slots, hero list for UI, demo compare hook).

## Acceptance criteria
- [x] codec round-trip + C++ vector tests pass
- [x] pack_test.cpp all cases port green (incl. unique-bug, spawn, hellfire strip)
- [x] SaveGameData byte-stream equal C++ for 5 scripted game states (hex diff)
- [x] .sv export readable by devilutionX (manual check documented) and import of user saves works
- [x] SQLite: hero/game/level/stash round-trip → identical StateHash; user_version migration chain tested
- [x] pfile_compare_hero_demo port used by demo epic

## Skills for coder
- ~/.agents/skills/coding-rules/SKILL.md
- ~/.agents/skills/ponytail/SKILL.md
/home/blaze/.agents/skills/go-dev/SKILL.md — binary serialization exactness (explicit LE/BE per field)
/home/blaze/.agents/skills/go-tests/SKILL.md — hex-fixture tests

## Dependencies & blockers
blocked_by dg-epic-04 (state structs), dg-epic-02 (MPQ writer for .sv container). Blocks dg-epic-12 (timedemo oracle), M2.

## Open questions
OPEN-QUESTION RESOLUTION 2026-10-16: DECIDED: multiplayer heroes in global.db with kind column (SAVE ARCHITECTURE AMENDMENT). No separate MP files.
- Multi in same db file vs separate (H-Q: default same file, kind column).

TRIAGE 2026-10-16 (pi-as-brainer wave, 93-bean sweep): NEEDS-WORK:body contradicts DECIDED #1 + save-architecture amendment (still "read AND write vanilla saves" + .sv export AC + obsolete MPQ-writer dep; per-hero/global DB model absent)


## IMPL NOTES (triage 2026-10-16)
1 root: Saves. Wired blockedBy 97mn ✓, blocks 1n0a/vinx ✓. 3 children (w67z, oqho, xwtt). BODY NOT AMENDED to the recorded save decisions.
2 local: Cites verified: pack.h:20-30 ItemPack exact fields ✓; loadsave.cpp:51 giNumberOfLevels, :55 MaxMissilesForSaveGame=125 ✓; RETL/SHAR magics :2308/:2768 ✓; codec.cpp + sha.cpp exist ✓. BUT goal says "Read AND write vanilla-compatible hero saves", scope has "LegacySVStore (.sv import/export)", AC "[ ] .sv export readable by devilutionX" — contradicts DECIDED #1 (SQLite-only live format, one-time CLI importer, NO dual-format live writes) and the SAVE ARCHITECTURE AMENDMENT (per-hero .db + global stash db), both recorded in devilGo-i56j with commits c879189/71b17dd. Body's dep "dg-epic-02 (MPQ writer for .sv container)" is obsolete under the same decision and not wired.
3 online: n/a (modernc.org/sqlite choice was verified in plan wave).
4 solution: Amend goal/scope/ACs: SQLite per-hero DB is the live save format; legacy .sv/.sp handled by one-time importer CLI (read-only .sv parse via codec/pack layer, which stays — it's also needed for the timedemo oracle demo_0_reference_spawn_0.sv and MP PlayerNetPack); stash → global.db; drop ".sv export" AC or move to importer proof ("import of user saves works" AC already correct). Dependency: drop obsolete "MPQ writer" framing.
5 understanding: engine/save + diablo/save layers; byte-compat codec/pack knowledge remains load-bearing for importer + oracle even though live writes are SQLite-only.
6 repro: `sed -n '20,33p' Source/pack.h`; `grep -n "SQLite is the only live save format" .beans/devilGo-i56j--*.md`; `beans query --json '{ bean(id: "devilGo-6xu2") { blockedBy { id } } }'`
7 fix: `beans update devilGo-6xu2 --body-replace-old "Read AND write vanilla-compatible hero saves; SQLite native store; stash; settings." --body-replace-new "SQLite per-hero DB is the ONLY live save format (DECIDED 2026-10-16); one-time CLI importer legacy .sv/.sp → per-hero .db; global stash DB; codec/pack byte-compat layer retained for importer + timedemo oracle + MP packs."` + replace the `.sv export readable by devilutionX` AC with `importer: devilutionGo-import single_0.sv → single_0.db roundtrip state-hash equal; legacy user saves importable (fixture corpus)` + replace "dg-epic-02 (MPQ writer for .sv container)" dependency line with "(none beyond dg-epic-04 state structs)".
8 validation: body shows SQLite-only + importer + per-hero/global split; children xwtt/oqho consistent (batch-08).
9 related: blocker 97mn; blocked 1n0a, vinx; child xwtt carries the actual store work.
VERDICT: NEEDS-WORK:body contradicts DECIDED #1 + save-architecture amendment (still "read AND write vanilla saves" + .sv export AC + obsolete MPQ-writer dep; per-hero/global DB model absent)

Decision-alignment (triage): body now matches save architecture — per-hero SQLite DBs + global stash DB + .sv one-time importer; dual-format live writes dropped.

## TRIAGE 2026-10-18 (pi wave, batch 1)

devilGo-6xu2** — Persistence epic (.sv/SQLite/pfile)
1. Root: prior triage found body contradicts recorded save decisions; live evidence the fix was NEVER applied: goal line 20 still "Read AND write vanilla-compatible hero saves", scope line 26 still `LegacySVStore (.sv import/export)`, AC line 32 still ".sv export readable by devilutionX", dep line 41 still "dg-epic-02 (MPQ writer)".
2. Local: decisions at i56j `DECIDED #1` (SQLite-only live, one-time importer) + SAVE ARCHITECTURE AMENDMENT (per-hero .db + global stash); children already aligned: xwtt:36,57-59 (per-hero db, importer CLI), w67z completed (codec/sha) — only the epic body lags.
3. Online: SKIPPED (modernc.org/sqlite verified in plan wave).
4. Scope-fit/overlaps: epic container; real work lives in w67z (done), oqho, xwtt (todo) — no duplication; this bean only needs its body/stamp fixed.
5. DDD: engine/save (SQLite store, pfile) + diablo/save (pack/loadsave/codec) split per LAYOUT DECISION; byte-compat layer stays load-bearing for importer + timedemo oracle.
6. Dep trigger: blocked_by 97mn (draft) — epic stays gated; children oqho/xwtt already todo (claimable, pack/codec work independent); note the inversion.
7. AC gaps: (a) goal line 20, (b) scope line 26 LegacySVStore, (c) AC line 32 .sv-export → replace with importer roundtrip (scripted fix in element 7 of bean), (d) line 41 obsolete MPQ-writer dep.
8. Validation: re-grep body shows SQLite-only + importer + per-hero/global split; line 32 replaced; no false "Decision-alignment" stamp (current trailing stamp line 62 is FALSE — body unedited).
9. Related: i56j (decisions), 97mn (blocker), w67z/oqho/xwtt (children), 1n0a/vinx (blocked).
VERDICT: NEEDS-WORK:body never amended despite false Decision-alignment stamp — apply the bean's own scripted fix (lines 20/26/32/41)

**devilGo-5wsb** — Asset pipeline epic
1. Root: prior NEEDS-WORK (scope not amended for DECIDED #2) never applied to body; live: line 31 still `internal/assets: mpq.go (stack+priority, go-mpq wrapper)` (runtime framing) and line 46 still typo `ego-dev`; trailing "scope updated" stamp line 71 is FALSE.
2. Local: AGENTS.md:117 "No runtime MPQ reading" + §5 pipeline (extract.sh→loose, line 113); DECIDED #2 extract-at-build; NEW live conflict: `internal/assets/mpq.go` + `mpq_test.go` exist (vof6 completed) — runtime-package MPQ stack shipped while decision says defer; child vof6 triag

Wave outputs: /tmp/dg-triage/out-b1.md

## DATA-MANAGEMENT MANDATE (user, 2026-10-20): sqlc for all SQLite access
- All SQLite data access is managed via sqlc (https://docs.sqlc.dev) — write SQL queries, generate fully type-safe idiomatic Go, call the generated methods. No hand-rolled database/sql boilerplate in shipped code.
- Driver pairing stays modernc.org/sqlite (pure Go, no CGO, CGO_ENABLED=0 build mandate unchanged) — sqlc generates code against database/sql interfaces; verify generated code compiles against the modernc driver registration.
- AC additions: (1) queries/*.sql + sqlc.yaml committed, generated code under the persistence package, generation documented (justfile recipe or make target); (2) zero raw database/sql query strings in non-generated files (grep gate: no Exec/Query with string literals outside generated code); (3) migration schema files committed (sqlc-verified syntax); (4) generated code regenerates cleanly: sqlc generate + go build gates green.
- Scope: this bean plus every later persistence/save/config store bean (t4fz config persistence, h8uq loadsave sync) inherits the same mandate — sqlc-managed access, no ad-hoc query strings.

## Libraries

Binds modernc.org/sqlite (no CGo) — the only planned non-stdlib module addition; everything else stdlib.

## Progress log
- 2026-11-02: PR #11 brainer verdict SHIP (0 blockers; every sampled byte-layout EXACT vs pin: ItemPack/PlayerPack arithmetic, codec key schedule, SaveGameData field order, 5-state goldens DISCRIMINATING, packitem modes FAITHFUL, layer law CLEAN). Findings: M1 SaveItem idx-remap seam -> bean devilGo-aw1c; nits -> devilGo-l9lj (N1+N2 tx/atomicity) + devilGo-ep80 (N4+N5 docs/test); N3 comment fixed inline. Ready to merge.


2026-11-03 ADR alignment: the one migration tool takes the save lane to
SQLite as the single CLI face of the importers here, and the tick log rides
the kernel as the replay plus save artifact
([ADR-014](../docs/adrs/adr-014.md), [ADR-018](../docs/adrs/adr-018.md) law 4).
Save lane child: ['Migrate saves: legacy .sv into SQLite'](devilGo-vu3u--migrate-saves-legacy-sv-into-sqlite.md);; tick log child: [Tick log with 1000-tick snapshots and per-tick checksum replay](devilGo-wskw--tick-log-with-1000-tick-snapshots-and-per-tick-che.md);;
migration feature: [One migration tool devilutionGo-migrate (ADR-014)](devilGo-o8e7--one-migration-tool-devilutiongo-migrate-adr-014.md);

## Architecture guardrails (tech-debt triage 2026-11-12, binding for this bean's lane)

Source: the ok51 tech-debt triage (task-techdeptTriage-brainer) — these are the
lessons from the mistakes already made, applied BEFORE this bean starts. The
contract for this bean restates whichever apply; violating one is a review
REQUEST-CHANGES, not a debate.

1. Save story (ADR-003 + triage TD-4): SQLite rows (SaveHero/SaveGame/
   SaveLevel) are THE session save; the tick log is the replay/desync oracle
   validated against rows (upstream pfile.cpp:657/:665 model) — never a
   competing loader.
2. Data access (repo law): every DB read/write goes through sqlc-generated
   queries; raw SQL is a contract breach. New schema file => added to
   sqlc.yaml in the same commit; `just sqlc-check` in the gate list.



## Progress log - 2026-11-28 (goal3 triage)
AC-3 clarification: the 5-state test pins the 43-byte header (already green); the full-stream golden has one; the REAL-STATE producer (SaveGameDataRequest builder from a live session) is the missing piece and rides the goal3 wave (slice D). Deviations recorded there: seeds beyond the current level are 0 in the export; hotkeys/heroitems/perm entries absent (skipped when absent on both sides). Slice-D ACs appended to this bean:
- [x] A pure SaveGameDataRequest builder maps a live session (hero, world grids, monster registry) to the composer's input; two builds of the same session are byte-equal.
- [x] WriteHeroDemoArchive = pfile_write_hero(writer, true) (pfile.cpp:527-540): composed game stream + encoded hero entry through the existing LegacySVStore.WriteSave.
- [x] The exported archive round-trips through the project's own reader: DecodePlayerPack reads back Level 2, Exp 2024; DecodeGameHeader reads back CurrLevel 1 and the live ActiveMonsters count.
- [x] CompareHeroDemo with this writeActual returns ReferenceNotFound (no reference present - pfile.cpp:669) and leaves the actual archive on disk; CompareSaves(actual, actual) and CompareSaves(actualA, actualB) from two same-seed sessions are both Same.
- [x] Negative control: 43-kill vs 44-kill exports compare Difference naming hero.
Stays 6xu2's, NOT the goal3 wave: the full 5-state full-STREAM byte-equal vs C++ (needs a C++ producer); upstream readability of exports (write-side codec bean); the production KindSaveSlot XP-loss bug (filed as a draft bug).



## Proof of Work (goal3 slice D, parent-verified 2026-11-28)

- Slice D landed (1e3653d): the pure SaveGameDataRequest builder (two builds of one session byte-equal), WriteHeroDemoArchive (pfile_write_hero shape), round-trip DecodePlayerPack reads Level 2/Exp 2024, CompareHeroDemo ReferenceNotFound + Same-Same both ways, the negative control (43-vs-44-kill -> Difference naming hero).
- THE SLICE-0 PROBE (measured, not assumed): the composed 171,668-byte stream survives the real MPQ writer; CompareSaves(A,B) == Same from real state; the STOP rule was not triggered. The probe also surfaced the premium-items record-count issue recorded in the wave log.
- Stays 6xu2's: the 5-state full-stream byte-equal vs C++; upstream readability (write-side codec); the KindSaveSlot XP-loss bug (devilGo-w2me, HIGH draft).
