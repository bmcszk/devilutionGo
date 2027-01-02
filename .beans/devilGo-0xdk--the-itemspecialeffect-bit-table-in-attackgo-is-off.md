---
# devilGo-0xdk
title: the ItemSpecialEffect bit table in attack.go is off by 6
status: todo
type: bug
priority: high
created_at: 2027-01-02T15:59:39Z
updated_at: 2027-01-02T16:18:13Z
parent: devilGo-ok51
---

# The ItemSpecialEffect bit table in internal/game/player/attack.go is off by 6

## Problem (measured)

internal/game/player/attack.go:14-17 carries itemQuickAttack 1<<23, itemFastAttack 1<<24, itemFasterAttack 1<<25, itemFastestAttack 1<<26. Upstream at pin e1ad0c2b6c places those bits at 1<<17..1<<20 and continues FastHitRecovery 1<<21, FasterHitRecovery 1<<22, FastestHitRecovery 1<<23, FastBlock 1<<24 (Source/tables/itemdat.h:401-408). The port table sits six bits high and skips four rows. The table has one production reader, attackSkippedFrames (attack.go:64-90), fed by the save-decoded IFlags word (persist/playerblock_decode.go:428), so a hero whose save carries the upstream bits resolves the wrong branches: upstream Quick/Fast/Faster/Fastest heroes skip 0 frames instead of 1/2/3/4, and heroes with upstream Thorns (1<<26) resolve as FastestAttack and skip 4. The reverted slice-1 correction (wave log herocombat-result.md, slice 1) renumbered the table and was reverted with its unit, so the defect is still live.

## Root cause (triaged 2027-01-02, read-only research at upstream pin e1ad0c2b6c)

The attack.go table was transcribed against the wrong offsets: it reads the enum rows by ordinal position (QuickAttack is the 17th named row) instead of the upstream byte values. Verified facts, file:line:

- Upstream truth: `git -C devilutionX show e1ad0c2b6c1721686928e9ef75fc0447037bd3f2:Source/tables/itemdat.h` lines 386-417. QuickAttack 1<<17 (:401) through FastBlock 1<<24 (:408), LightningArrows 1<<25 (:409), Thorns 1<<26 (:410), NoMana 1<<27 (:411). Bits 7, 8, 10, 12, 29 are unnamed gaps.
- The defect: internal/game/player/attack.go:14-17, 1<<23..1<<26, and the comment at attack.go:10-12 states the same wrong values and cites the stale upstream path.
- The one consumer: attackSkippedFrames (attack.go:64-90), the skipped-frame switch of upstream StartAttack (player.cpp:174-205, switch at :186-198 with the same 4/2, 3/2, 2/1, 1/0 branch values, which the port already matches). Called by startAttack (attack.go:27-30) from path.go:270, 291, 374, 431, 449; StartAttackNow (attack.go:33) is test-only (attack_test.go:173,195; path_test.go:47).
- The data feed: hero.IFlags is written only by persist/playerblock_decode.go:428 (save decode), encoded at persist/playerblock.go:366. Upstream also recomputes the word on equip (items.cpp:2877); the port has no equip path yet.
- Already-correct sites, to stay correct and pinned: internal/diablo/gamedata/itemgen/mods.go:15-22 (full table 1<<17..1<<31 with gaps), internal/diablo/missiles/add.go:13-16 (1<<17..1<<20, read by add_bows.go:105-117), internal/diablo/monsters/levelup.go:11 (noManaEffect 1<<27).
- The tape cannot feel it: the reference hero carries _pIFlags = 0 (internal/testdata/demo/demo_0.reference_items.tsv:49). The live-boot replay runs startAttack 88 times (slice-1 census, start-attacks count=88) with a zero flags word, so the fix is oracle-neutral in isolation.

## Scope

One chunk, one worker run.

1. Commit the table fixture: transcribe the 30 enum rows verbatim from `git -C devilutionX show e1ad0c2b6c1721686928e9ef75fc0447037bd3f2:Source/tables/itemdat.h` (lines 386-417) into a committed text fixture under internal/testdata, with a provenance header naming the pin, the path, and the file sha256.
2. RED first: add the table test in internal/game/player that parses that fixture and asserts every port site (attack.go's four constants, itemgen/mods.go's flags, missiles/add.go's bits, levelup.go's noManaEffect) against the fixture-derived values. Run it on the pre-fix tree and record the failure verbatim in the wave log: it must fail on the four attack bits (found 1<<23..1<<26, want 1<<17..1<<20, rows 1<<21..1<<24 missing) while the three correct sites pass.
3. Fix the constants: renumber to 1<<17..1<<20, add FastHitRecovery 1<<21, FasterHitRecovery 1<<22, FastestHitRecovery 1<<23, FastBlock 1<<24; correct the comment at attack.go:10-12 (path and values). Keep the unexported local table; do not re-route imports.
4. Re-run the consumers and the guard: the touched packages' suites green, the live-boot oracle re-measured unchanged.

Estimate: 2h human dev

Residuals: the equip-path write (upstream CalcPlrItems, items.cpp:2877) does not exist in the port and is out of scope here; the recovery/block bits become live consumers only with the hero-view wave's StartPlrHit and StartPlrBlock; StartAttackNow has no production caller (recorded as-is, not this bean's defect).

## Acceptance criteria

- [ ] A committed fixture under internal/testdata holds the upstream ItemSpecialEffect rows transcribed verbatim from the pin (path Source/tables/itemdat.h, lines 386-417), with pin, path, and sha256 in a provenance header; the RED table test derives every expectation by parsing that fixture, never by restating literals.
- [ ] RED recorded on the pre-fix tree: the table test fails on the four attack.go constants (found 1<<23..1<<26, want 1<<17..1<<20, rows 1<<21..1<<24 missing) and passes on itemgen/mods.go, missiles/add.go, and levelup.go; the failure output is quoted verbatim in the wave log before the fix lands.
- [ ] attack.go:14-17 carries 1<<17..1<<20 plus FastHitRecovery 1<<21, FasterHitRecovery 1<<22, FastestHitRecovery 1<<23, FastBlock 1<<24; the comment at attack.go:10-12 names the right path and values; the table test is GREEN on the fixed tree.
- [ ] The consumers' tests are green: `go test ./internal/game/player/ ./internal/diablo/missiles/ ./internal/diablo/gamedata/itemgen/ ./internal/diablo/monsters/ ./cmd/devilutionGo/ -count=1`.
- [ ] The u3sm oracle guard re-measured UNCHANGED on the fixed tree (expected: the taped hero carries _pIFlags = 0, so the tape exercises none of the bits): hash 0x5f35a883cb819917, kills >= 21 with baseline 22, overkilled survivors subset [987078610]. A changed number is investigated and explained in the wave log before anything absorbs it; no pin is relaxed.
- [ ] Gates green: `gofmt -l .` empty, `go vet` clean on touched packages, `./scripts/lint.sh ./...` clean; every new comment obeys the comment law (at most one short line, why/invariant only).

## Skills for coder

- `~/.agents/skills/coding-rules/SKILL.md` - read fully BEFORE acting; repo style and size laws govern the const block edit and the new test.
- `~/.agents/skills/ponytail/SKILL.md` - read fully BEFORE acting; keep the fix at the smallest change that fully lands (one table, one test, no re-routes).
- `~/.agents/skills/go-dev/SKILL.md` - read fully BEFORE acting; Go implementation rules for the constants and the fixture loader.
- `~/.agents/skills/go-tests/SKILL.md` - read fully BEFORE acting; the RED-first table test and the consumer re-runs follow the repo's test laws.
- `~/.agents/skills/port-parity-testing/SKILL.md` - read fully BEFORE acting; parity pins behavior, tables derive expectations from committed upstream bytes, and the RED must fail on the pre-fix tree.
- `~/.hermes/skills/dev/devilutiongo-lane-ops/SKILL.md` - read fully BEFORE acting; lane lifecycle, wave-log appends, comparator-enum gate, and the u3sm guard law.
- `~/.hermes/skills/coding-rules-notes/SKILL.md` - read fully BEFORE acting; the size-cap and test-law notes that qualify coding-rules on this install.

## Libraries

Go stdlib only (testing, os for reading the committed fixture, crypto/sha256 if the test verifies the fixture's own digest). No new dependencies. ebiten untouched.

## Triage

Triaged read-only by the bit-table triager (a brainer pass: research only, no code), 2027-01-02. Verdict: CONFIRMED, one-chunk fix, at .hermes/lane/goal7/triage-bodies/devilGo-0xdk.md.
