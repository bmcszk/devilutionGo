---
# devilGo-kqjc
title: 'automaticMove: the auto-move item placement pass'
status: todo
type: task
priority: normal
created_at: 2026-12-29T14:07:52Z
updated_at: 2027-01-01T12:52:08Z
parent: devilGo-nxxo
blocked_by:
    - devilGo-gtir
---

## Triage (2026-12-29, brainer triage wave "the 9 reconciliation drafts" — split child of the held-item UI bean)

Session: the goal7 drafts triage (brainer). Created as the THIRD chunk of the held-item UI
split (the parent bean "Inventory held-item UI" carries the root cause and the slot model).
Evidence re-read at master `180968c`; upstream at the pin `e1ad0c2b6c1721686928e9ef75fc0447037bd3f2`.

### Root cause

Upstream `CheckInvCut(player, cursor, automaticMove, dropItem)` (inv.cpp:750+) has an
`automaticMove` shape — the shift/ctrl-click (inv.cpp:1647-1660 `CheckInvItem`/`CheckInvScrn`
pass the modifier): instead of lifting into `HoldItem`, the item under the cursor MOVES on its
own: a body slot → `AutoPlaceItemInInventory` (then `RemoveEquipment`); a grid cell → belt if
`CanBePlacedOnBelt` (`AutoPlaceItemInBelt`, then `RemoveInvItem`), else `AutoEquip` if
`CanEquip` (with `AutoEquipEnabled`); a belt slot → inventory. Each row has a success sound and
a failure speech (`IHaveNoRoom`). The Go has every TARGET mechanic landed (`Place` grid.go:142,
`PlaceInBelt` belt.go:44, `AutoEquip` equip.go:178) and no automatic-move dispatch.

### Local research

- `internal/diablo/inventory/equip.go:165-190` `AutoEquipAt`/`AutoEquip` — the body-slot sweep.
- `internal/diablo/inventory/grid.go:142` `Place` — AutoPlaceItemInInventory.
- `internal/diablo/inventory/belt.go:44` `PlaceInBelt` — AutoPlaceItemInBelt (no persistItem flag).
- The modifier source: the kernel command's shift/ctrl state reaches the handler with the
  click (the input bridge already carries modifier flags for the belt/stash rows — the coder
  reads the existing shape).
- Speech/sound rows: the `HeroSpeech` and `ItemInvSnds` tables — grep → the SFX catalog is
  landed (`internal/diablo/.../snd`); the speech table's home is the towner surface. Record
  as a deferral if absent; do not port speech here.

### Online research

None needed.

### Scope — ONE worker chunk (2h), blocked-by the lift chunk

Port the `automaticMove = true` rows of `CheckInvCut` over the landed mechanics. No new
mechanic; the speech rows are recorded deferrals unless the speech surface already exists.

### Before / after (fallback path: a shift/ctrl-click on the panel)

| Path | Before | After |
|---|---|---|
| Shift+click an occupied body slot, inventory has room | Swallow | item moves to the grid (`Place`), `InvBody` cleared |
| Shift+click an occupied body slot, inventory FULL | Swallow | Swallow (upstream: not moved, `IHaveNoRoom`) — unchanged refusal |
| Shift+click an occupied grid cell, belt-eligible with a free belt slot | Swallow | item moves to the belt, `RemoveInvItem` |
| Shift+click an occupied grid cell, equip-able and `AutoEquipEnabled` | Swallow | `AutoEquip`; the old occupant (if any) goes to the grid per upstream |
| Shift+click an occupied belt slot | Swallow | item moves to the inventory |
| Shift+click an EMPTY cell | Swallow | Swallow — unchanged |

Every input that succeeded before still succeeds.

### Acceptance criteria

- [ ] TDD first: PoW carries the RED — shift+click on an occupied body slot emits Swallow today.
      Check: `go test -count=1 -run TestInventoryAutomaticMoveUnequipsToTheGrid ./cmd/devilutionGo/`
      RED before, GREEN after.
- [ ] Body → grid: `Place` succeeds, `InvBody` empty, `NumInv` grows. Check: the RED test.
- [ ] Grid → belt: `PlaceInBelt` succeeds, `Remove` runs, belt slot occupied. Check:
      `-run TestInventoryAutomaticMoveGridToBelt`.
- [ ] Grid → AutoEquip: `AutoEquip` succeeds when `CanEquip && AutoEquipEnabled`. Check:
      `-run TestInventoryAutomaticMoveGridToBody`.
- [ ] Belt → grid. Check: `-run TestInventoryAutomaticMoveBeltToGrid`.
- [ ] Full inventory / no belt slot / not equip-able → Swallow (refusals preserved). Check:
      `-run TestInventoryAutomaticMoveRefusesWhenNoRoom`.
- [ ] `AutoEquipEnabled` (inv.cpp:1368) is read from the recorded demo option byte the lane
      already carries (`option 8 autoEquipWeapons`, clickpick-result slice 3) — not hard-coded.
      Check: the test flips the option and the row changes.
- [ ] Speech/sound rows: landed, or recorded as named deferrals with homes in the PoW. Check:
      the PoW names which with the proving grep.
- [ ] Trace-hash protocol: Swallow → move moves the tape hashes if the tape shift-clicks;
      OLD→NEW recorded. Check: the integration oracle subset → ok.
- [ ] Sim-pure; `gofmt -l` empty; `go vet` rc 0; `golangci-lint` 0 issues;
      `go test -count=1 ./internal/...` all ok.
- [ ] `Estimate: 2h human dev`.

## Skills for coder

- `/home/blaze/.agents/skills/coding-rules/SKILL.md` — three rows read as intent; reuse the
  landed mechanics.
- `/home/blaze/.agents/skills/ponytail/SKILL.md` — no new mechanic; dispatch only.
- `/home/blaze/.agents/skills/go-dev/SKILL.md` — the modifier flag is read from the existing
  command payload; no new field.
- `/home/blaze/.agents/skills/go-tests/SKILL.md` — blackbox over the lane kernel; one test per
  outcome.
- `/home/blaze/.agents/skills/port-parity-testing/SKILL.md` — the ROW ORDER (belt before
  AutoEquip) is the parity fact.

## Libraries

Go stdlib only. ebiten untouched.

## Acceptance criteria

- [ ] automaticMove places the cursor-held item automatically per upstream's rules with a RED (no free slot: the move, not a silent drop)
- [ ] Every input that succeeded before still succeeds (the before/after table)
- [ ] gofmt + vet + the touched packages' slice tests green (ulimit-wrapped)


## AUDIT (ledger-audit-campaign, 2027-01-01, HEAD 9ce1c39): STILL-LIVE

targets landed (AutoEquip/AutoPlace/Belt/GoldAutoPlace) but no modifier-driven automaticMove dispatch; inputbridge commands carry no modifier fields
