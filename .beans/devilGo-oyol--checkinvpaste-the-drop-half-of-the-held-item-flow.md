---
# devilGo-oyol
title: 'CheckInvPaste: the drop half of the held-item flow'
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

Session: the goal7 drafts triage (brainer). Created as the SECOND chunk of the held-item UI
split (the parent bean "Inventory held-item UI" carries the root cause and the slot model).
Evidence re-read at master `180968c`; upstream at the pin `e1ad0c2b6c1721686928e9ef75fc0447037bd3f2`.

### Root cause

With an item in `HoldItem`, a click on the panel must PASTE it: upstream `CheckInvPaste`
(inv.cpp:562-620) resolves `FindTargetSlotUnderItemCursor(cursor, itemSize)`, maps the slot to
an `item_equip_type` (`GetItemEquipType`), refuses mismatched locations (`desiredLocation !=
location` → return; belt → `CanBePlacedOnBelt`), checks `CanUseItem` + `_pmode <=
PM_WALK_SIDEWAYS`, plays the item sound, then dispatches ONE of: `ChangeBodyEquipment` /
`ChangeEquippedItem` / `ChangeTwoHandItem` / `ChangeInvItem` / `ChangeBeltItem`, then
`CalcPlrInv(player, true)` and `NewCursor(HoldItem)`. The Go has the paste MECHANICS
(`PutInGrid` hold.go:10, `PutInBelt` :25, `pasteGold` :40, `pasteItem` :76, the equip swap in
equip.go) and no dispatch; with a held item every panel click reaches `KindInventorySwallow`.

### Local research

- `internal/diablo/inventory/hold.go:10-100` — the landed paste mechanics, slot-relative
  (panel slot minus SLOTXY_INV_FIRST / SLOTXY_BELT_FIRST per the doc comments at :8, :24).
- The two-hand rule (`ChangeTwoHandItem`: a two-handed item unequips both hands), the
  ring/amulet location match and the `CanUseItem` (strength/dexterity/level) gate have NO Go
  counterpart in the inventory package (grep `TwoHand|CanUseItem|GetItemEquipType` → none).
- `CalcPlrInv` (the derived-stat recompute after any equipment change) — grep → NOT in tree;
  the player-stat recompute belongs to the stats/combat surface and is a named deferral if the
  session has no `CalcPlrInv` equivalent at land time (the coder records it, does not port it
  here).

### Online research

None needed.

### Scope — ONE worker chunk (3h), blocked-by the lift chunk

Port `CheckInvPaste`'s dispatch over the landed mechanics: the target-slot resolver, the
location gate, and the five `Change*` rows (body / one-hand / two-hand / inventory / belt),
ending in `CalcPlrInv` (or its recorded deferral) and the kernel event.

### Before / after (fallback path: a panel click with a held item)

| Path | Before | After |
|---|---|---|
| Held item, click its matching body slot | `KindInventorySwallow` — item stays held | equipped; the previously equipped item (if any) becomes `HoldItem` (swap) |
| Held item, click a grid cell it fits | Swallow | placed via `PutInGrid`; `HoldItem` empty |
| Held item, click a belt-eligible belt slot | Swallow | placed via `PutInBelt` |
| Held item, click a MISMATCHED location (ring on head) | Swallow | Swallow (upstream returns) — unchanged refusal |
| Held item, click a grid cell it does NOT fit | Swallow | Swallow (upstream `ChangeInvItem` false → return) |
| Held item, hero `CanUseItem` false (too weak) | Swallow | Swallow + the "I can't use this yet" speech row (recorded; the speech surface is the towner/quest bean's if absent) |

Every input that succeeded before still succeeds: every refusal row stays a refusal.

### Acceptance criteria

- [ ] TDD first: PoW carries the RED — a held sword + a click on HAND_LEFT emits Swallow today.
      Check: `go test -count=1 -run TestInventoryPasteEquipsTheHeldItem ./cmd/devilutionGo/`
      RED before, GREEN after.
- [ ] `FindTargetSlotUnderItemCursor` + `GetItemEquipType` are 1:1 (inv.cpp:562-580,
      inv.h): the table test covers one row per `item_equip_type`. Check:
      `go test -count=1 -run TestGetItemEquipType ./internal/diablo/inventory/`.
- [ ] Body paste: the held item equips, the old occupant becomes `HoldItem`, `InvBody` updated.
      Check: `-run TestInventoryPasteEquipsTheHeldItem` + `TestInventoryPasteSwapsTheOldItemToHand`.
- [ ] Grid paste: `PutInGrid` places; `HoldItem` empty; `NumInv` grows. Check:
      `-run TestInventoryPastePlacesIntoTheGrid`.
- [ ] Belt paste: `PutInBelt`. Check: `-run TestInventoryPastePlacesIntoTheBelt`.
- [ ] Two-hand rule: a two-handed held item clears BOTH hand slots' occupants into `HoldItem`
      per `ChangeTwoHandItem`. Check: `-run TestInventoryPasteTwoHandedItem`.
- [ ] Refusal rows keep the Swallow (mismatch, no fit, `_pmode` guard). Check:
      `-run TestInventoryPasteRefusesMismatch|TestInventoryPasteRefusesNoFit`.
- [ ] `CalcPlrInv` after every successful paste — landed, or recorded as a named deferral with
      its home if no session recompute exists. Check: the PoW names which, with the grep that
      proved it (`grep -rn CalcPlrInv internal/`).
- [ ] Trace-hash protocol: Swallow → paste event moves the tape hashes if the tape pastes;
      record OLD→NEW with "inventory paste wired". Check: the integration oracle subset → ok.
- [ ] Sim-pure; `gofmt -l` empty; `go vet` rc 0; `golangci-lint` 0 issues;
      `go test -count=1 ./internal/...` all ok.
- [ ] `Estimate: 3h human dev`.

## Skills for coder

- `/home/blaze/.agents/skills/coding-rules/SKILL.md` — dispatch reads as intent; the slot
  resolver is a mechanism.
- `/home/blaze/.agents/skills/ponytail/SKILL.md` — reuse `PutInGrid`/`PutInBelt`/equip swap;
  add the dispatch only.
- `/home/blaze/.agents/skills/go-dev/SKILL.md` — no new interface; the handler registers on the
  kernel.
- `/home/blaze/.agents/skills/go-tests/SKILL.md` — blackbox over the lane kernel; table test
  for the location gate.
- `/home/blaze/.agents/skills/port-parity-testing/SKILL.md` — the refusal ORDER (location →
  CanUseItem → mode) is the parity fact; cite per branch.

## Libraries

Go stdlib only. ebiten untouched (no render change; the held-item cursor sprite is the widget
kit bean's).

## Acceptance criteria

- [ ] CheckInvPaste drops the held item per upstream (the cursor-held item lands on the grid/belt per the upstream paste rules) with a RED
- [ ] Every input that succeeded before still succeeds (the before/after table)
- [ ] gofmt + vet + the touched packages' slice tests green (ulimit-wrapped)


## AUDIT (ledger-audit-campaign, 2027-01-01, HEAD 9ce1c39): STILL-LIVE

paste mechanics landed (hold.go PutInGrid/PutInBelt/pasteGold/pasteItem) but CheckInvPaste dispatch absent: panel press falls through to KindInventorySwallow (action.go:76)
