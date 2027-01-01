---
# devilGo-noii
title: Gate plus first gameplay handlers as commands
status: completed
type: task
priority: normal
created_at: 2026-11-03T12:49:56Z
updated_at: 2027-01-01T14:45:31Z
parent: devilGo-xc37
---

# Gate plus first gameplay handlers as commands

## Goal

ADR-018 laws 1, 3 and 6 for the first systems: input and UI paths become
command producers and stop mutating state directly. The gate drops impossible
commands (dead target, out of range, cooldown) before any dispatch.
Gameplay handlers register with the kernel for slices they own; wider change
goes out as commands, and events announce what actually changed. First slice
kept narrow and honest: the debug router plus one gameplay store path.

## Research

- Input surface today: internal/game/debug.go with DebugRouterFromFlag wired
  in cmd/devilutionGo/main.go; there is no click router in the game layer yet,
  so the command mapping for clicks is produced in this child against the
  demo record surface (internal/engine/demo).
- State slices live in internal/game/world (grid.go + tileprops) and
  internal/gameplay (inventory.go, itemgen.go, quests.go, stores/); the
  kernel landed in internal/game/kernel (PR #23). The first handler slice
  targets the world grid state; inventory-to-commands conversion is the
  next handler slice.
- [ADR-018](../docs/adrs/adr-018.md) role table; [ADR-015](../docs/adrs/adr-015.md)
  ordered pass.

## Scope

- Command mapping for debug inputs + first click commands; gate
  implementation; handler registration for one store path; event
  vocabulary for that path.
- Tests: given/when/then for each gate rule; no side effects after a
  rejected command; handler order proof.

## Acceptance criteria

- [x] Given a dead target click, when it enters the gate, the command is dropped and no handler runs.
- [x] Given valid commands, state changes only through handlers registered with the kernel.
- [x] Whole go test ./... green, gofmt clean.

## Libraries

- None new.

## Skills for coder

- /home/blaze/.agents/skills/coding-rules/SKILL.md
- /home/blaze/.agents/skills/ponytail/SKILL.md
- /home/blaze/.agents/skills/go-dev/SKILL.md
- /home/blaze/.agents/skills/go-tests/SKILL.md
## Dependencies & blockers

- Kernel core child settled first.

## Open questions

- Resolved 2026-11-03, corrected same day: internal/gameplay
  (inventory/itemgen/quests/stores) has existed since grouped waves 1-2
  (PRs #9, #10) - an earlier 'phantom' note was parent error and is
  retracted. First slice is still the world grid state path
  (internal/game/world) per smallest blast radius, chosen deliberately;
  inventory-to-commands conversion stays open for a follow-up bean.

## Triage

TRIAGE brainer evidence 2026-11-03: brainer REQUEST-CHANGES on the architecture
PR produced findings; this text was rewritten against the recorded law and the
verified tree (real file seams, no invented files), lint-clean.

Claim evidence 2026-11-03: lane dispatched on branch dg-noii, base 4b902f8 (PR #23 merge). Deliverable per contract /home/blaze/github/bmcszk/dg-lane-noii; parallel lane file-ownership law active.

Claimed 2026-11-03: lane dispatched per contract /home/blaze/github/dg-lane-noii.contract.md, worktree /home/blaze/github/bmcszk/dg-lane-noii, base 4b902f8 (PR #23 merge).

## Proof of Work

Commit: `d3a361c` devilGo-noii: gameplay gate + world-grid handlers as commands
(pushed to `origin dg-gate-handlers`; previous lane commits `3dc5294`, `23d13fa`).

### Files (all inside internal/game/**, the owned lane)

- `internal/game/world/gate.go` — `Gate` (implements `kernel.Gate`) + `View`,
  `GateRule`, `StepReach`; rules run in order out-of-range → dead-target →
  cooldown, `Reject` names the rule, `Allow` is the kernel call.
- `internal/game/world/state.go` — `Tile`, `State` (grid + player tile),
  `StepTo` as the only write path, `Range`, `TargetAt`.
- `internal/game/world/movement.go` — `RegisterMovement`: the `PlayerMove`
  handler walks and emits `PlayerMoved`; a refused step changes nothing.
- `internal/game/click.go` — `ClickRouter`/`TileAt`: recorded left press →
  `PlayerMove`, or `PlayerAttack` over a live target.
- `internal/game/debug_command.go` — `DebugCommand`: `jump-level <n>` →
  `KindDebugJumpLevel`.
- `internal/game/kernel/command.go` — one vocabulary line added
  (`KindDebugJumpLevel`), names still live in one package (law 5).
- Tests: `world/gate_test.go`, `world/movement_test.go`, `click_test.go`,
  `debug_command_test.go` — given/when/then, table-driven where the cases share
  an outcome.

### Gates (repo root, this commit)

- `go build ./...` → rc 0
- `go test ./... -count=1` → 38 packages ok, 0 failures
- `gofmt -l .` → empty
- `./scripts/lint.sh ./...` → `0 issues.` (vanilla golangci-lint v2.15.0 +
  whenthen vet, canary passed)

### RED proof (genuine runs, reverted after)

1. API absent (`git stash` of the five new sources):
   `internal/game/click_test.go:19:20: undefined: world.Tile ... FAIL build failed`.
2. Gate accepts everything / `StepTo` skips walkability:
   `TestGate_RejectsClickBeyondReach: click past reach rejected with "", want
   "out-of-range"`; `TestGate_DropsDeadTargetClickBeforeAnyHandler: gate
   accepted a click on a dead target`; `TestGate_DropsClicksInsideTheCooldownWindow:
   click at tick 13 judged "", want "cooldown"`; `TestRegisterMovement_BlockedStepChangesNothing:
   blocked step moved the player`.

### Decisions and honest limits (contract deviations named, not hidden)

- No rejection event added to the vocabulary: `kernel.Submit` returns false and
  `Gate.Reject` names the rule, so a dropped command emits nothing at all.
- Out-of-range = farther than one adjacent tile (`StepReach = 1`). The slice
  executes one grid step per command; `CanStep` is only defined for adjacent
  steps (it indexes `pathDirections` by the step delta), so a farther tile is
  dropped by the gate instead of panicking. The path-following bean replaces the
  clamp with a real path.
- No attack handler: there is no monster/target state in this layer, so
  `State.TargetAt` answers "no target" honestly and nothing produces
  `PlayerAttack` in production yet. The click router produces it only when the
  producer sees a live target, and the gate re-checks at dispatch — that is the
  dead-target window the acceptance test covers (target died before the tick
  boundary).
- `DebugCommand` maps only the numeric level warp. `spawn-monster`/`spawn-item`
  carry names and this layer may not import the Diablo id tables, so those lines
  stay on the `DebugRouter` text path.
- No production caller is wired for `ClickRouter`/`DebugCommand`: the call sites
  are `cmd/**`, outside this lane's ownership. Noted here instead of edited.
- ADR-015 integer law held: no float64, no clock, no goroutine, no map-iteration
  order anywhere in the new code.

Review round 2026-11-03: brainer verdict APPROVE, ten claims verified
with file:line citations, zero code findings (log
/home/blaze/github/dg-noii.prreview.log). Two PR-body critiques applied:
no-rejection-event decision stated explicitly; missing PlayerAttack handler
added to known limits. PR opened targeting master.

CORRECTION 2026-11-03 (later): internal/gameplay (inventory.go, itemgen.go, quests.go, stores/) exists since PRs #9/#10. The phantom claim came from a brainer verdict the parent verified twice against the wrong census - lesson: verify even verdicts against the tree. World-grid first slice stands (smallest blast radius); inventory-to-commands remains open.


## CLOSE-AUDIT (closure-audit-campaign, 2027-01-01, HEAD 1d42a22): VERIFIED

Wave batch re-verified the PoW claims against the live tree: named symbols/files present, cited tests exist, targeted package tests green.
