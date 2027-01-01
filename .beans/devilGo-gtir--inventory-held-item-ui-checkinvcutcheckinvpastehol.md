---
# devilGo-gtir
title: 'Inventory held-item UI: CheckInvCut/CheckInvPaste/HoldItem/auto-equip (the inventory bean''s named deferral)'
status: todo
type: task
priority: normal
created_at: 2026-12-29T13:25:30Z
updated_at: 2027-01-01T12:52:08Z
parent: devilGo-nxxo
---

## Triage (2026-12-29, brainer triage wave "the 9 reconciliation drafts")

Session: the goal7 drafts triage (brainer, read-only on code; bean writes via CLI by the
parent). Evidence: `.hermes/lane/goal7/reconciliation-2026-12-29.md` finding B-8,
`.hermes/lane/goal7/clickpick-result.md` slice 2 (the "bigger family named residual owner"
paragraph), and the completed inventory bean's own deferral sentence. Every cite re-read from
disk at master `180968c`.

### Root cause

The inventory MECHANICS are landed; the panel DISPATCH is not. `internal/diablo/inventory`
has `PutInGrid` (hold.go:10, with swap), `PutInBelt` (:25), `pasteGold` (:40), `pasteItem`
(:76), `AutoEquip`/`AutoEquipAt` (equip.go:178/:168), `Place` = AutoPlaceItemInInventory
(grid.go:142), `PlaceInBelt` (belt.go:44), `GoldAutoPlace` (gold.go:97), `Remove` = RemoveInvItem
(consume.go:79). Upstream's two panel entry points are ABSENT: `CheckInvCut`
(inv.cpp:750-~1000: `FindSlotUnderCursor` → body slot / grid cell / belt slot; with
`automaticMove` → AutoPlace/AutoEquip; else LIFT into `HoldItem` + `RemoveEquipment`/
`RemoveInvItem`; with `dropItem` → drop to floor) and `CheckInvPaste` (inv.cpp:562-620:
`FindTargetSlotUnderItemCursor` → `ChangeBodyEquipment`/`ChangeEquippedItem`/`ChangeTwoHandItem`/
`ChangeInvItem`/`ChangeBeltItem`, then `CalcPlrInv`). grep `CheckInvCut|CheckInvPaste|
FindSlotUnderCursor` over `internal/` → ZERO hits on master and PR. The kernel vocabulary
exists with no handler: `KindInventoryLift` (kernel/command.go:58, plrctrls.cpp:2323-2324) and
`KindInventorySwallow` (:76) — the tape's panel clicks reach the Swallow today.

Observable: the reference hero ends with a Buckler as `HoldItem` and a Scroll in belt[2]
(clickpick-result.md slice 1); the reference's later inventory clicks are untracked.

### Local research

- Slot model PARTIAL: `internal/game/ui/belt.go:44-56` `BeltSlots` (InvRect[SLOTXY_BELT_FIRST..]),
  `internal/game/gameplay/inventory.go:53-65` and `internal/diablo/inventory/equip.go:44-56`
  carry the seven SLOTXY_* body constants. There is NO panel-wide slot enumeration with one
  hit-test over body (7) + grid (40) + belt (8) rectangles — upstream `inv_xy_slot` +
  `FindSlotUnderCursor` (inv.cpp:622+) + the `InvRect` table (inv.cpp:122-130).
- The inventory bean ("Inventory grid + belt + gold", completed) named itself the home for
  "cursor hold" in its body and PoW; it is closed, so this bean is the live home.
- The kernel gate: `KindInventoryLift`'s A carries the resolved `controls.PanelRegion`.

### Online research

None needed — the pinned upstream `e1ad0c2b6` (inv.cpp, inv.h, plrctrls.cpp) is the source.

### Scope — SPLIT into three sibling tasks under the Gameplay feature

A task cannot parent tasks, and a feature cannot sit under a feature, so the three are
SIBLINGS under the Gameplay feature, ordered by `--blocked-by`. THIS bean is re-scoped to
chunk 1. The two new children are created by the parent in the same write-back pass:

| # | Bean | Scope | Estimate | Blocked by |
|---|---|---|---|---|
| 1 | **this bean** — the panel slot model + `CheckInvCut` (the LIFT half, no automaticMove) | `inv_xy_slot` enumeration + `InvRect` hit-test (body/grid/belt) + the lift: body slot → `RemoveEquipment` into `HoldItem`; grid cell → `RemoveInvItem` into `HoldItem`; belt slot → hold+swap; emits `KindInventoryLift` | 4h | — |
| 2 | NEW "CheckInvPaste: the drop half" | `FindTargetSlotUnderItemCursor` + the five `Change*` dispatch rows + `CalcPlrInv`; the `HoldItem` → slot paste via the landed `PutInGrid`/`PutInBelt`/equip swap | 3h | this bean |
| 3 | NEW "automaticMove: the shift/ctrl-click auto-place on a lift" | `CheckInvCut(automaticMove=true)`: body → `AutoPlaceItemInInventory`; grid → belt (`CanBePlacedOnBelt` → `AutoPlaceItemInBelt`) else `AutoEquip` (`AutoEquipEnabled`); the success/failure speech rows | 2h | this bean |

OUT of scope for all three: belt HOTKEYS (the 1-8 key use path — `ConsumeBeltSlot` is landed in
consume.go:109; the key binding is the keymapper bean's), `dropItem` (floor drop — the
click-pickup wave's drop-adjacent residual, a separate slice once chunk 2 lands), the
item-on-cursor RENDER (the cursor sprite — the widget kit bean's).

Chunk 1 detail: the slot model is Diablo panel geometry and belongs in `internal/diablo`
(the inventory package already owns the body-slot ordinals); the hit-test is a pure function
`SlotUnderCursor(panel Point) (Slot, bool)` over the `InvRect` table with a 1:1 cite per
rectangle. The lift emits `KindInventoryLift` through a registered handler on the lane.

### Before / after (the change touches a fallback path: a panel click with the inventory open)

| Path that reaches the inventory-open click | Before | After |
|---|---|---|
| Click on an empty grid cell | `KindInventorySwallow` (nothing fires) | `KindInventorySwallow` (unchanged — nothing under the cursor) |
| Click on an occupied grid cell | `KindInventorySwallow` — the item is never lifted | `KindInventoryLift`; `HoldItem` = the item, `InvList` row removed, `InvGrid` placeholders cleared |
| Click on an occupied body slot | `KindInventorySwallow` | `KindInventoryLift`; `HoldItem` = the equipped item, `InvBody[loc]` cleared |
| Click on an occupied belt slot | `KindInventorySwallow` | `KindInventoryLift`; belt slot into `HoldItem` (swap semantics per inv.cpp) |
| Click with `HoldItem` already set (a second lift) | `KindInventorySwallow` | unchanged in chunk 1 — `CheckInvCut` clears `HoldItem` first per upstream (hold.clear()); pinned as the upstream behaviour |

Every input that succeeded before still succeeds: the swallow path is preserved for every
empty slot; the lift is additive.

### Acceptance criteria

- [ ] TDD first: PoW carries the RED — a click on an occupied grid cell with the panel open
      emits `KindInventorySwallow` today. Check:
      `go test -count=1 -run TestInventoryClickLiftsTheItemUnderTheCursor ./cmd/devilutionGo/`
      RED before, GREEN after.
- [ ] The slot model is 1:1: `SlotUnderCursor` resolves the 7 body + 40 grid + 8 belt
      rectangles from the `InvRect` table (inv.cpp:122-130, inv.h:48-71). Check:
      `go test -count=1 -run TestSlotUnderCursor ./internal/diablo/inventory/` — a table test
      over one probe point per rectangle, each expected slot hand-derived from the table.
- [ ] Body-slot lift: `HoldItem` = the equipped item, `InvBody[loc]` empty, the trace carries
      `KindInventoryLift{A: loc}`. Check: the RED test above plus
      `-run TestInventoryLiftFromBodySlot`.
- [ ] Grid-cell lift: `HoldItem` = the item, `InvList` compacts (`RemoveInvItem` semantics,
      consume.go:79), `InvGrid` placeholders cleared (`-1`/`-2` rows). Check:
      `-run TestInventoryLiftFromGridCell` asserts `NumInv`, the row shift and the grid.
- [ ] Belt-slot lift: the belt item into `HoldItem` per inv.cpp's belt branch. Check:
      `-run TestInventoryLiftFromBeltSlot`.
- [ ] Empty cells and the "HoldItem already set" row keep the swallow. Check:
      `-run TestInventoryClickOnEmptyCellSwallows` asserts `KindInventorySwallow` and no lift.
- [ ] Every landed oracle is unchanged: the tape's panel clicks are few and the lift has no
      RNG draw; the trace hashes may MOVE (a Swallow becomes a Lift) — record OLD→NEW per the
      protocol with "inventory lift wired". Check: `go test -count=1 ./internal/integration -run
      'TestTapeReplayFoldsToTheCommittedTraceHash|TestLiveBootOracle'` → ok after the re-pin row.
- [ ] Sim-pure (`internal/game` imports no `internal/diablo`); `gofmt -l` empty; `go vet` rc 0;
      `golangci-lint` 0 issues; `go test -count=1 ./internal/...` all ok.
- [ ] `Estimate: 4h human dev`.

## Skills for coder

- `/home/blaze/.agents/skills/coding-rules/SKILL.md` — `CheckInvCut` reads as intent (resolve
  slot → lift); the rectangle hit-test is a mechanism.
- `/home/blaze/.agents/skills/ponytail/SKILL.md` — reuse the landed `Remove`/`PutInGrid`
  mechanics; add only the dispatch.
- `/home/blaze/.agents/skills/go-dev/SKILL.md` — the handler is registered on the kernel; the
  slot model is a value type; no new interface.
- `/home/blaze/.agents/skills/go-tests/SKILL.md` — blackbox over the lane kernel; table test
  for the slot hit-test.
- `/home/blaze/.agents/skills/port-parity-testing/SKILL.md` — the InvRect table is transplanted
  verbatim with cites; the lift order (hold.clear → lift → remove) is the parity fact.

## Libraries

Go stdlib only. ebiten untouched — the held-item CURSOR SPRITE is out of scope (the widget kit
bean's); this chunk moves data and emits a kernel event.

## Acceptance criteria

- [ ] The cursor slot model: FindSlotUnderCursor + CheckInvCut lift the held item with a RED (pick up an inventory row, the cursor holds it)
- [ ] Every input that succeeded before still succeeds (the before/after table for the inventory paths)
- [ ] gofmt + vet + the touched packages' slice tests green (ulimit-wrapped)


## AUDIT (ledger-audit-campaign, 2027-01-01, HEAD 9ce1c39): STILL-LIVE

emitter landed (action.go:102 KindInventoryLift via actionmachine) but no handler consumes it, no InvRect hit-test; siblings own paste/automaticMove — split clean
