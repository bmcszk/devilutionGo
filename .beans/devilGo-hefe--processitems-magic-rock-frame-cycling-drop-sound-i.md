---
# devilGo-hefe
title: 'ProcessItems: magic-rock frame cycling + drop sound (items.cpp:3787-3797) not ported'
status: todo
type: task
priority: normal
created_at: 2026-12-29T13:25:30Z
updated_at: 2027-01-01T12:52:08Z
parent: devilGo-nxxo
---

## Triage (2026-12-29, brainer triage wave "the 9 reconciliation drafts")

Session: the goal7 drafts triage (brainer, read-only on code; bean writes via CLI by the
parent). Evidence: `.hermes/lane/goal7/reconciliation-2026-12-29.md` finding B-1 (ownerless
work sweep) and `.hermes/lane/goal7/triage-drafts-evidence.md` (every cite below re-read from
disk at master `180968c` / PR #119 `67e9d72`).

### Root cause

Upstream `ProcessItems` (items.cpp:3787-3797) carries two branches the Go port omits:
the `ICURS_MAGIC_ROCK` frame-cycling case (the rock keeps cycling its frames instead of
landing on its last frame) and the drop sound (`PlaySfxLoc(IS_CAST)`, items.cpp:3795).
`setNewAnimation`'s magic-rock frame-count case is likewise absent from the drop-animation
setup. Source: clickpick-review-result.md:150-155 (R1).

### Local research

- MASTER `180968c`: `internal/game/items/process.go` does not exist (the directory holds
  `drop.go`, `place.go`, `registry.go` + tests). `ProcessItems` is OPEN-PR only.
- OPEN-PR `67e9d72` `.worktrees/goal7-clickpick/internal/game/items/process.go`:
  `ProcessItems()` advances each active item's `AnimInfo`, and on `IsLastFrame` pins
  `CurrentFrame = NumberOfFrames-1`, clears `AnimFlag`, sets `SelectionRegion =
  SelectionBottom`. No cursor-sprite branch, no sound. `Register` wires `KindProcessItems`.
- OPEN-PR grep `MAGIC_ROCK|MagicRock` over `*.go` → only `internal/diablo/items/ordinals.go:100`
  (`"MAGIC_ROCK": 76`, the cursor ordinal). Grep `PlaySfxLoc` under `internal/game` → none;
  the seam exists at `cmd/devilutionGo/audio.go:199` and `internal/diablo/missiles`
  (`ProcessCallbacks.PlaySfxLoc`, process.go:85).
- Reachability: UNREACHABLE on the demo-0 tape (itemgen-result.md slice 2 lists every reference
  item row: ShortBow, Scroll of Identify, gold, Buckler — no rock; L1 chest/sarcophagus loot
  cannot roll the quest item).

### Online research

None needed — in-repo evidence (the pinned upstream at `e1ad0c2b6c1721686928e9ef75fc0447037bd3f2`)
is sufficient.

### Scope — ONE worker chunk (2h)

Port both branches into `internal/game/items/process.go` + the drop-animation setup
(`internal/diablo/items/itemanim.go`), on the PR #119 base. The sound goes through the
existing injected `PlaySfxLoc` seam — no new audio surface. No new kernel Kind.

**Trigger fixture (the test precondition):** no committed save or tape carries a magic rock.
The bean is NOT blocked-by a bean that does not exist; it carries this note instead: the RED
needs a scripted floor item with the rock's cursor ordinal (`ICURS_MAGIC_ROCK`) driven through
`ProcessItems` — a unit fixture the coder builds (a `Registry` with one rock item), not a new
tape. The seed-matrix job (the oracle bean) is the E2E home once a quest tape exists; it is
NOT a precondition for this unit-level port.

**Merge precondition:** PR #119 (lands `process.go`). Land on its base or after it merges.

### Acceptance criteria

- [ ] TDD first: the PoW carries the RED run — a rock item in a `Registry` whose `AnimFlag`
      is set cycles past its last frame and stays `AnimFlag == true` with `SelectionRegion == 0`
      (today it lands). Check: `go test -count=1 -run TestProcessItemsMagicRockCycles ./internal/game/items/`
      RED before, GREEN after.
- [ ] `ProcessItems` ports the `ICURS_MAGIC_ROCK` branch 1:1 (items.cpp:3787-3797): the rock's
      `CurrentFrame` wraps per the item-anim delay table and never lands. Check: the test
      above asserts frame N, N+1, … then wrap, and `SelectionRegion` stays 0 across 3 passes.
- [ ] The drop sound fires once per item on the frame upstream plays it, through the injected
      `PlaySfxLoc` callback (the registry gains the same callback shape `internal/diablo/missiles`
      uses; nil = silent, keeping every landed oracle's hash unchanged). Check:
      `go test -count=1 -run TestProcessItemsPlaysTheDropSound ./internal/game/items/` asserts
      exactly one call with the rock's tile.
- [ ] `applyDropAnimation` (or the Go equivalent in `internal/diablo/items/itemanim.go`) carries
      the magic-rock frame-count case of `setNewAnimation`. Check:
      `grep -n 'MAGIC_ROCK\|MagicRock' internal/diablo/items/itemanim.go` → ≥1 hit citing the
      upstream line.
- [ ] Every landed oracle is unchanged: no tape hash moves (the tape drops no rock).
      Check: `go test -count=1 ./internal/integration -run 'TestTapeReplayFoldsToTheCommittedTraceHash|TestLiveBootOracle'` → ok.
- [ ] Sim-pure (`internal/game` imports no `internal/diablo`); `gofmt -l` empty; `go vet` rc 0;
      `golangci-lint` 0 issues; `go test -count=1 ./internal/...` all ok.
- [ ] `Estimate: 2h human dev`.

## Skills for coder

- `/home/blaze/.agents/skills/coding-rules/SKILL.md` — intent/mechanism split for the two new
  branches; no narration comments, upstream cites only.
- `/home/blaze/.agents/skills/ponytail/SKILL.md` — the smallest diff: two branches in an existing
  loop, no new abstraction.
- `/home/blaze/.agents/skills/go-dev/SKILL.md` — repo patterns for the injected callback seam.
- `/home/blaze/.agents/skills/go-tests/SKILL.md` — blackbox `package items_test`, given/when/then.
- `/home/blaze/.agents/skills/port-parity-testing/SKILL.md` — 1:1 cite discipline for the two
  ported branches.

## Libraries

Go stdlib only. ebiten untouched — the drop sound goes through the existing
`audio.PlaySfxLoc` / `ProcessCallbacks.PlaySfxLoc` seam; no new ebiten/audio surface.

## Acceptance criteria

- [ ] The ICURS_MAGIC_ROCK frame-cycling branch ported with a RED that drives a scripted magic-rock drop (a unit fixture, not the demo-0 tape)
- [ ] The PlaySfxLoc drop sound wired with the same RED run (both in one fixture pass)
- [ ] The demo-0 oracle unchanged (kills/exp/gold/hashes) - the branch is unreachable on the tape and must not move it
- [ ] gofmt + vet + the touched packages' slice tests green (ulimit-wrapped)


## AUDIT (ledger-audit-campaign, 2027-01-01, HEAD 9ce1c39): STILL-LIVE

items/process.go landed (PR #119) but no ICURS_MAGIC_ROCK cycling branch, no sound; grep MAGIC_ROCK = ordinals only
