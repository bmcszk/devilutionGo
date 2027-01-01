---
# devilGo-fi9u
title: gamesave.readHead MaxMonsters*8 assumes MonstersData.size()==200 (a Hellfire stream would mis-slice)
status: todo
type: bug
priority: normal
created_at: 2026-12-29T13:25:30Z
updated_at: 2027-01-01T12:52:43Z
parent: devilGo-6xu2
---

## Triage (2026-12-29, brainer triage wave "the 9 reconciliation drafts")

Session: the goal7 drafts triage (brainer, read-only on code; bean writes via CLI by the
parent). Evidence: `.hermes/lane/goal7/reconciliation-2026-12-29.md` finding B-4 and the objop
review N1 (`.hermes/lane/goal7/objop-review-result.md:48-53`), which names the bytes. Every
cite re-read from disk at master `180968c`; upstream at the pin `e1ad0c2b`.

### Root cause

`internal/diablo/gamesave/span.go:182` reads `spanBlock(entry, off, persist.MaxMonsters*8)` =
1600 bytes, and `readKillCounts` (:288-296) takes the FIRST 800 (200 × BE32) as the kill
counts; `readMonsterRecords` then starts at `countsEnd` = off+1600.

Upstream's layout there (loadsave.cpp:2549-2558) is TWO data-dependent terms followed by the
id table:
1. `for (i < MonstersData.size()) MonsterKillCounts[i] = NextBE<int32>` → `4 ×
   MonstersData.size()` bytes (200 rows = 800 for Diablo);
2. `file.Skip(4 * (MaxMonsters - MonstersData.size()))` → the vanilla-compat PADDING (0 for
   Diablo);
3. then the **ActiveMonsters id table, 200 × BE32 = 800 bytes** (objop review N1; the compose
   side agrees — persist/compose_test.go:193 "ActiveMonsters is ALWAYS 200 BE uint32", the
   save WRITES it and the Go reader skips it);
4. then `LoadMonsters` reads `ActiveMonsterCount` records (216 B each).

The Go's flat `MaxMonsters*8` equals `4·200 + 0 + 4·200` ONLY when `MonstersData.size() == 200`.
It is a measured constant that happens to be right for Diablo and is LATENT-WRONG for Hellfire
(or any shrunken `MonstersData`): the padding term becomes non-zero and the id table shifts,
so the kill rows and the first monster record both mis-slice. The bug is pre-existing
(objop review N1), holds for both committed Diablo saves, and has no committed Hellfire
stream to expose it.

### Local research

- `internal/diablo/gamesave/span.go:166-189` `readHead`; `:288-296` `readKillCounts`;
  `:193-209` `readMonsterRecords`.
- `internal/persist/walkrecords.go:21-23` `MaxMonsters = 200`; `monster_save.go:9`
  `MonsterSaveSize = 216`.
- `internal/diablo/gamesave/span_test.go:166` (`len(span.MonsterRecords) == ActiveMonsters`)
  and `:176` (`sumKills(span.KillCounts) == census["total_kills"]`) — GREEN on both committed
  Diablo saves; they pin the current layout and must stay green.
- `internal/persist/compose_test.go:193,233` — the compose side's id-table invariant.
- Upstream `MonstersData.size()` for the mode: the Diablo data pack has 200 rows; Hellfire's
  differs — the Go reads the mode's monster-data count from the committed txtdata corpus
  (`internal/diablo/gamedata/monstdat`), never a literal.

### Online research

None needed — the pinned upstream loadsave.cpp is the source.

### Scope — ONE worker chunk (2h)

Replace the flat `MaxMonsters*8` with upstream's three terms computed from the mode's
`MonstersData` count `n`: kill rows `4·n`, padding `4·(MaxMonsters−n)`, id table `4·MaxMonsters`.
`readKillCounts` reads `n` rows. Add a synthetic Hellfire-shape fixture test (a hand-built
byte stream whose `n != 200`) that pins both the kill counts AND the first monster record's
tile landing. Both committed Diablo saves keep their exact decode.

### Before / after (the change touches a decode path with a silent-wrong fallback)

| Stream | `MonstersData.size()` | Before | After |
|---|---|---|---|
| Diablo reference (committed) | 200 | kill rows [0:800], id table skipped, monsters from off+1600 — CORRECT | identical (800 + 0 + 800) — correct |
| Diablo boot (committed) | 200 | correct | identical |
| Hellfire / shrunken data | n ≠ 200 | padding absorbed into the id-table span → kill rows read from the right offset but the monster records start 4·(200−n) bytes EARLY → garbage monsters, `spanBlock` may pass silently | kill rows `4·n`, padding skipped, id table `4·200`, monsters from the true offset — correct |
| Short stream | any | `ErrShortRecord` wrapped | `ErrShortRecord` wrapped (unchanged error path) |

Every input that succeeded before still succeeds: the two committed Diablo saves decode
byte-identically (their existing pins prove it).

### Acceptance criteria

- [ ] TDD first: PoW carries the RED — a synthetic stream with `n = 210` (Hellfire-shape)
      decodes garbage monsters today. Check:
      `go test -count=1 -run TestReadHeadHellfireShapeStreamLands ./internal/diablo/gamesave/`
      RED before (the first monster record's tile ≠ the fixture's hand-written tile), GREEN after.
- [ ] `readHead` computes the three terms from the mode's `MonstersData` count (no literal
      200 beyond `persist.MaxMonsters` as the cap), each cited to loadsave.cpp:2549-2558 and the
      id table to the compose side. Check: `grep -n 'MaxMonsters\*8' internal/diablo/gamesave/span.go`
      → 0 hits; the three terms each carry their cite.
- [ ] The committed Diablo saves decode byte-identically. Check:
      `go test -count=1 ./internal/diablo/gamesave/` → ok (span_test.go:166 and :176 pins green,
      unchanged).
- [ ] The short-stream error path is unchanged. Check:
      `-run TestReadHeadShortStreamErrors` (existing or added) asserts `errors.Is(err, persist.ErrShortRecord)`.
- [ ] The mode's `n` is read from the committed corpus, never a checked-in literal. Check: the
      test reads `n` from the same loader the production code uses.
- [ ] Sim-pure; `gofmt -l` empty; `go vet` rc 0; `golangci-lint` 0 issues;
      `go test -count=1 ./internal/...` all ok; `just parity` ok.
- [ ] `Estimate: 2h human dev`.

## Skills for coder

- `/home/blaze/.agents/skills/coding-rules/SKILL.md` — three named offset terms in `readHead`;
  a private helper for the mode's data count.
- `/home/blaze/.agents/skills/ponytail/SKILL.md` — the smallest diff: one expression replaced
  by three; no new type.
- `/home/blaze/.agents/skills/go-dev/SKILL.md` — errors wrapped with `%w`; `errors.Is` on the
  short path.
- `/home/blaze/.agents/skills/go-tests/SKILL.md` — the synthetic fixture is a hand-built byte
  slice with hand-derived expectations, never Go output.
- `/home/blaze/.agents/skills/port-parity-testing/SKILL.md` — the layout is transplanted with
  cites; the Hellfire fixture is a text-described synthetic stream, not a raw binary.

## Libraries

Go stdlib only (`encoding/binary` already in use). ebiten untouched.

## Acceptance criteria

- [ ] The readHead arithmetic derives from MonstersData.size() (no flat MaxMonsters*8 constant); a synthetic Hellfire-shape fixture (size != 200) reads without mis-slicing (RED on the old code)
- [ ] Both committed saves byte-identical after the change (the zero-tick pin holds)
- [ ] gofmt + vet + slice tests green (ulimit-wrapped)


## AUDIT (ledger-audit-campaign, 2027-01-01, HEAD 9ce1c39): STILL-LIVE

span.go:182 flat 1600, no mode-dependent count; compose side already writes upstream padding (walkrecords.go:345) so write/read disagree for n!=200
