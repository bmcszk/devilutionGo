---
# devilGo-0xdk
title: the ItemSpecialEffect bit table in attack.go is off by 6
status: draft
type: bug
priority: high
created_at: 2027-01-02T15:59:39Z
updated_at: 2027-01-02T15:59:40Z
parent: devilGo-ok51
---

# The ItemSpecialEffect bit table in internal/game/player/attack.go is off by 6

## Problem (measured, the defense-row wave 2027-01-02)

internal/game/player/attack.go carries Quick/Fast/Faster/FastestAttack as
1<<23..1<<26. Upstream at pin e1ad0c2b6c (tables/itemdat.h:386-414, verified
read-only during the wave) places those bits at 1<<17..1<<20 and continues
FastHitRecovery 1<<21, FasterHitRecovery 1<<22, FastestHitRecovery 1<<23,
FastBlock 1<<24. The port's table skips the recovery/block bits entirely and sits
six bits high, so any mod key check that reads those rows resolves the wrong
flags (the wave's slice-1 patch carried the correction, was measured, and was
REVERTED with the unit - the correction never landed).

## Expected vs actual

Expected: the port's mod-key constants match upstream's bit positions one to one
(cross-check against itemgen/mods.go and missiles/add.go, which already carry the
correct values). Actual: the attack-side table is six bits high and missing the
hit-recovery and FastBlock bits.

## Evidence

- .hermes/lane/goal7/herocombat-result.md, slice 1 (the FINDING and the reverted
  correction patch shape)
- Upstream pin e1ad0c2b6c1721686928e9ef75fc0447037bd3f2, tables/itemdat.h:386-414
- The correct in-repo values: internal/diablo/itemgen/mods.go, internal/diablo/missiles/add.go

## Open questions for triage

- Which live consumers read the attack-side constants today and what each would
  resolve differently after the correction (the RED-first census).
- Whether the correction is one chunk (constants + a RED table test) or splits.
