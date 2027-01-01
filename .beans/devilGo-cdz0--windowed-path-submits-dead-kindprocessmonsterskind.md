---
# devilGo-cdz0
title: Windowed path submits dead KindProcessMonsters/KindProcessVision after the pass; LevelType zero value at town
status: todo
type: bug
priority: normal
created_at: 2026-12-29T13:25:30Z
updated_at: 2027-01-01T12:52:08Z
parent: devilGo-ok51
---

## Triage (2026-12-29, brainer triage wave "the 9 reconciliation drafts")

Session: the goal7 drafts triage (brainer, read-only on code; bean writes via CLI by the
parent). Evidence: `.hermes/lane/goal7/reconciliation-2026-12-29.md` finding B-17, the actions
review Caveat A (`.hermes/lane/goal7/actions-review-result.md`). Every cite re-read from disk
at master `180968c`.

### Root cause

Two coupled defects in the windowed tick path:

1. **`Game.LevelType` is never written in production.** `internal/game/game.go:283-312
   runGameTick` branches on `g.LevelType != LevelTypeTown` for `ProcessMonsters()` and for the
   dungeon-vs-town phase order; `LevelTypeTown = 0` (game.go:25). grep `\.LevelType\s*=` over
   the repo → only test files and unrelated monster/callback `LevelType` fields; NO production
   writer. `game.NewGame` leaves it at the zero value, so the windowed/headless `Game` runs the
   TOWN phase order forever. Meanwhile `world.State.Level()` (state.go:117-119) ALREADY returns
   `(level, int(s.levelKind), loaded)` and the hydrate writes `s.levelKind = LevelKind(loaded.LevelType)`
   (session.go:466).
2. **The lane bypasses `Game` for the monster/vision verbs.** `cmd/devilutionGo/device_lane.go:315-319
   perTickVerbs` submits `KindProcessPlayers`, `KindProcessMonsters`, `KindProcessVision` DIRECTLY
   to the kernel, unconditionally. So in the lane the monster and vision passes DO run (the
   actions review's "never submits" is true of `Game`'s branch, not of the lane's direct
   submits). Fixing (1) alone would make `Game.ProcessMonsters()`/`ProcessVision()` ALSO submit
   → two submissions of each kind per tick (a double pass).

So the fix is two edits with ONE source of truth: set `Game.LevelType` from the session's level
kind at load, route the monster/vision submits through `Game` (its branch now live), and delete
the lane's direct `KindProcessMonsters`/`KindProcessVision` submits. `KindProcessPlayers` stays
in the lane (Game has no town guard on it — upstream `gbProcessPlayers`, not ported).

### Local research

- `internal/game/game.go:20-65` the `Game` struct + `LevelTypeTown`; `:283-312` `runGameTick`;
  `:260-278` the `ProcessMonsters`/`ProcessVision` submitters.
- `cmd/devilutionGo/device_lane.go:315-319` `perTickVerbs`; `:479` the lane's `state.Level()` read
  (already used for the export).
- `internal/game/world/state.go:117-119` `Level()`; `session.go:466` the hydrate write;
  `levelkind.go:13-14` `IsTown`.
- The trace-hash protocol: the submission SOURCE moves (lane → Game), the submission ORDER does
  not (both precede the pass), so the per-tick event stream is expected UNCHANGED — the PoW
  proves it by the two committed tape hashes staying green. If a hash moves, OLD→NEW with the
  reason.

### Online research

None needed — the pinned upstream diablo.cpp:1526-1545 is the source.

### Scope — ONE worker chunk (3h)

Edit 1: `Game` gains its level kind at load (the lane's assembly sets `game.LevelType` from
`state.Level()`'s kind; or `Game` reads a `LevelKind func()` injected the way `MenuOpen` is).
Edit 2: delete the two direct submits from `perTickVerbs`; keep `KindProcessPlayers`. The
windowed dungeon path then runs the dungeon phase order; town stays town.

### Before / after (the change touches a fallback/branch path: the per-tick phase order by level kind)

| Session level | `Game.LevelType` before | Phase order before | After |
|---|---|---|---|
| Cathedral L1 (dungeon) | 0 (town — never set) | TOWN order from `Game` (Towners/Items/Missiles); monsters+vision ONLY via the lane's direct submits | dungeon order from `Game` (Objects/Missiles/Items/Vision); monsters+vision via `Game` (single submit) |
| Town | 0 (correct by accident) | town order; lane submits monsters+vision (dead or no-op handlers in town) | town order; NO monster/vision submit (upstream: none in town) |
| Headless tape on a dungeon save | 0 | as row 1 | as row 1 |

Every input that succeeded before still succeeds: the dungeon lane's per-tick stream is
byte-identical (same kinds, same order, same tick); the tape hashes prove it.

### Acceptance criteria

- [ ] TDD first: PoW carries the RED — a dungeon-loaded lane's `Game.LevelType` is 0 today and
      `runGameTick` takes the town branch. Check:
      `go test -count=1 -run TestGameRunsTheDungeonPhaseOrderAfterLoad ./cmd/devilutionGo/`
      RED before (town order observed), GREEN after.
- [ ] `Game.LevelType` is set from the session's level kind at load — ONE writer, cited. Check:
      `grep -rn '\.LevelType\s*=' cmd/ internal/game --include='*.go' | grep -v _test.go` →
      exactly the one new production assignment.
- [ ] The lane no longer submits `KindProcessMonsters`/`KindProcessVision` directly; `Game`
      does, through its (now live) branch. Check:
      `grep -n 'KindProcessMonsters\|KindProcessVision' cmd/devilutionGo/device_lane.go` → 0 hits;
      `go test -count=1 ./cmd/devilutionGo/` → ok.
- [ ] Exactly ONE `KindProcessMonsters` and ONE `KindProcessVision` per tick reaches the kernel
      on a dungeon lane (no double submit). Check:
      `-run TestOneMonsterAndVisionVerbPerTick` asserts the per-tick command trace counts.
- [ ] Town stays town: a town-loaded lane submits neither verb and runs the town order. Check:
      `-run TestTownLaneSubmitsNoMonsterOrVisionVerb`.
- [ ] Trace-hash protocol: both tape hashes UNCHANGED (the order did not move). Check:
      `go test -count=1 ./internal/integration -run 'TestTapeReplayFoldsToTheCommittedTraceHash|TestLiveBootOracle'`
      → ok with the committed literals; any move is OLD→NEW with the reason in the PoW.
- [ ] Mutation probe (PoW): restore the lane's direct submits → the double-submit test RED;
      remove the `LevelType` write → the phase-order test RED. Check: both tails pasted.
- [ ] Sim-pure; `gofmt -l` empty; `go vet` rc 0; `golangci-lint` 0 issues;
      `go test -count=1 ./internal/...` all ok.
- [ ] `Estimate: 3h human dev`.

## Skills for coder

- `/home/blaze/.agents/skills/coding-rules/SKILL.md` — `runGameTick` keeps reading as the phase
  sequence; the lane loses two lines.
- `/home/blaze/.agents/skills/ponytail/SKILL.md` — delete beats add: one assignment, two
  deletions.
- `/home/blaze/.agents/skills/go-dev/SKILL.md` — the `LevelKind` source is the existing
  `state.Level()`; no new field on `Game` beyond the one set.
- `/home/blaze/.agents/skills/go-tests/SKILL.md` — the pins read the PRODUCTION lane's kernel
  trace, not a test-only seam.
- `/home/blaze/.agents/skills/port-parity-testing/SKILL.md` — the phase ORDER (diablo.cpp:
  1528-1552) is the parity fact; the hash-unchanged proof is the gate.

## Libraries

Go stdlib only. ebiten untouched (tick-phase wiring; no render change).

## Acceptance criteria

- [ ] One source of truth for the per-tick verbs: the dead KindProcessMonsters/KindProcessVision branch removed or wired, the other path uses it - no double-submit (grep-verified single writer)
- [ ] Game.LevelType gets its production writer (the town zero-value dead)
- [ ] The two tape hashes unchanged (the same pass/gametick counts); RED for each edit; gofmt + vet + slice tests green


## AUDIT (ledger-audit-campaign, 2027-01-01, HEAD 9ce1c39): STILL-LIVE

device_lane.go:315-318 submits unconditionally; Game.runGameTick guards on LevelType!=0 but NO production writer of Game.LevelType exists — windowed path runs no monster/vision pass via Game
