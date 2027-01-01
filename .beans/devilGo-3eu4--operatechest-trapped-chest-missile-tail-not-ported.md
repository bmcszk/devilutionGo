---
# devilGo-3eu4
title: OperateChest trapped-chest missile tail not ported (objects.cpp:2030+)
status: todo
type: bug
priority: normal
created_at: 2026-12-29T13:25:30Z
updated_at: 2027-01-01T12:52:08Z
parent: devilGo-nxxo
---

## Triage (2026-12-29, brainer triage wave "the 9 reconciliation drafts")

Session: the goal7 drafts triage (brainer, read-only on code; bean writes via CLI by the
parent). Evidence: `.hermes/lane/goal7/reconciliation-2026-12-29.md` finding B-2 and the
draft-body cite; every line below re-read from disk at master `180968c`.

### Root cause

Upstream `OperateChest` (objects.cpp:2021-2042) runs the trap BEFORE the loot: when
`o->_oTrapFlag` is set the chest fires its trapped-chest missile via `AddMissile` from the
chest's `_oVar` toward the operating player, then the `Var1` loot loop runs. The Go
`operateChest` (`internal/diablo/inputbridge/operate.go:134-146`) ports the loot loop only:
`SelectionRegion = 0`, `AnimFrame += 2`, `MarkNonInteractive`, `reseed(obj.RndSeed)`, then
`for range obj.Var1` → `createRndItem`/`createRndUseful`. `TrapFlag` is decoded onto
`entities.Object` and never read; no `AddMissile` call exists on the path. The objTChest1/2/3
ordinals (68/69/70) ARE dispatched into `operateChest` at operate.go:127, so a trapped chest
in the session LOOTS and never fires its trap — a silent fallback, not a refusal.

### Local research

- `internal/diablo/inputbridge/operate.go:24-26` the `objTChest1/2/3` constants; `:112-132`
  `OperateObject` dispatches otype 68/69/70 into `operateChest`; `:134-146` the body with no
  trap branch.
- `internal/diablo/missiles/addmissile.go` + `process.go:85` `ProcessCallbacks.PlaySfxLoc`:
  the missile engine and its callback sink are landed; `noop_callbacks.go:59` is the silent
  default. Only the chest → missile call is absent.
- `entities.Object.TrapFlag` is carried from the save's object record (objop-review N2).
- Reachability: UNREACHABLE on demo-0 — objop-review N2: the tape's operated chests (ids 83,
  79) are `OBJ_CHEST` (otype 5/6/7), not `OBJ_TCHEST`; no trapped chest is operated.

### Online research

None needed — the pinned upstream `~/github/bmcszk/devilutionX` at `e1ad0c2b6` is the source.

### Scope — ONE worker chunk (3h)

Port the trap tail into `operateChest` (before the loot loop, upstream order): read
`obj.TrapFlag`, resolve the chest's missile from its `_oVar`-equivalent, call the landed
`AddMissile` toward the hero, then the existing loot loop. The missile id table for the three
trapped-chest ordinals is data (`ObjData`/misdat), read from the committed corpus.

**Trigger fixture (the test precondition):** the RED is a unit fixture — an `ObjectOperator`
over a `Registry` holding one `OBJ_TCHEST` with `TrapFlag` set and a scripted missile sink
(the same `ProcessCallbacks` shape `addmissile_test.go` uses). No tape or save carries an
operated trapped chest, so the bean is NOT blocked-by a fixture bean; the seed-matrix job is
the E2E home once a tape operates one.

### Before / after (the change touches a fallback path: trap flag set → today silent loot)

| Path that reaches `operateChest` | Before | After |
|---|---|---|
| `OBJ_CHEST`, `TrapFlag == false` | loot loop under `obj.RndSeed` | unchanged |
| `OBJ_TCHEST`, `TrapFlag == false` | loot loop only | unchanged (upstream skips the trap) |
| `OBJ_TCHEST`, `TrapFlag == true`, hero in line | loot loop only — **trap never fires** | trap missile added toward the hero, THEN the loot loop |
| `OBJ_TCHEST`, `TrapFlag == true`, missile sink nil | loot loop only | loot loop; trap silently skipped (nil sink = the silent default every landed oracle uses) |

Every input that succeeded before still succeeds: the two chest rows that never had a trap
byte behave identically; the trap branch is additive and gated on `TrapFlag`.

### Acceptance criteria

- [ ] TDD first: PoW carries the RED — a trapped chest operated with a recording missile sink
      records ZERO `AddMissile` calls today. Check:
      `go test -count=1 -run TestOperateChestFiresTheTrapBeforeTheLoot ./internal/diablo/inputbridge/`
      RED before, GREEN after.
- [ ] The trap fires BEFORE the loot: the recording sink sees the missile call at index 0 and
      the floor registry's first `Put` after it. Check: the test asserts the sink's call count
      is 1 before any floor item exists, then the loot count equals `Var1`.
- [ ] The missile is the chest's own (`_oVar` → misdat row) from the chest tile toward the
      hero tile — 1:1 with objects.cpp:2021-2042. Check: the recorded `(id, src, dst)` tuple
      equals the hand-derived values for the fixture's chest row.
- [ ] The `TrapFlag == false` rows are byte-identical in behaviour: the existing
      sarcophagus/chest tests stay green. Check: `go test -count=1 ./internal/diablo/inputbridge/` → ok.
- [ ] A nil missile sink skips the trap without panicking (the silent default). Check:
      `go test -count=1 -run TestOperateChestTrapWithNoSinkIsSilent ./internal/diablo/inputbridge/`.
- [ ] Every landed oracle is unchanged (no trapped chest on the tape). Check:
      `go test -count=1 ./internal/integration -run 'TestTapeReplayFoldsToTheCommittedTraceHash|TestLiveBootOracle'` → ok.
- [ ] Sim-pure; `gofmt -l` empty; `go vet` rc 0; `golangci-lint` 0 issues;
      `go test -count=1 ./internal/...` all ok.
- [ ] `Estimate: 3h human dev`.

## Skills for coder

- `/home/blaze/.agents/skills/coding-rules/SKILL.md` — `operateChest` reads as intent: trap,
  then loot; the missile resolution is a private helper.
- `/home/blaze/.agents/skills/ponytail/SKILL.md` — reuse the landed `AddMissile` + callback
  sink; no new seam.
- `/home/blaze/.agents/skills/go-dev/SKILL.md` — nil-callback default per the missiles package
  pattern; errors wrapped.
- `/home/blaze/.agents/skills/go-tests/SKILL.md` — blackbox, given/when/then, the real
  `ObjectOperator` (no mocks beyond the existing callback seam).
- `/home/blaze/.agents/skills/port-parity-testing/SKILL.md` — the trap-before-loot ORDER is the
  parity-bearing fact; cite objects.cpp per branch.

## Libraries

Go stdlib only. ebiten untouched — the trap's sound rides the existing `ProcessCallbacks.PlaySfxLoc`
seam; no new ebiten/audio surface.

## Acceptance criteria

- [ ] IsTrappedChest -> AddMissile wired behind the decoded TrapFlag with a before/after table (the trap path: loot then missile; the safe path: unchanged)
- [ ] RED: a unit OBJ_TCHEST with TrapFlag set fires the missile after operate; the committed demo chests (OBJ_CHEST) stay unchanged
- [ ] The oracle unchanged on the tape; gofmt + vet + slice tests green (ulimit-wrapped)


## AUDIT (ledger-audit-campaign, 2027-01-01, HEAD 9ce1c39): STILL-LIVE

inputbridge/operate.go:126-146 loot loop only; TrapFlag decoded+persisted but never consumed, no AddMissile, no refusal comment
