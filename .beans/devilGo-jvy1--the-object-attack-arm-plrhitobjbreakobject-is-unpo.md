---
# devilGo-jvy1
title: the object-attack arm PlrHitObj/BreakObject is unported
status: draft
type: task
priority: normal
created_at: 2027-01-02T14:47:41Z
updated_at: 2027-01-02T14:47:41Z
parent: devilGo-nxxo
---

# The object-attack arm PlrHitObj/BreakObject is unported

## Problem (measured)

Upstream arms an object-attack: when the hero's blow targets a breakable object, player.cpp
PlrHitObj (player.cpp:769-777 at pin e1ad0c2b6c) applies the hit and objects.cpp BreakObject
(objects.cpp:3479-3543) resolves the break (the item drop, the break sound, the occupied-cell
update). The port resolves hero-vs-object clicks without the attack arm: the measured pickup
candidate 6 (combat object arm + HeroView combination, .hermes/lane/goal7/pickup-result.md)
came out at kills 18 and was reverted for the u3sm floor leg, and the id4 census
(internal/integration/liveboot_id4_census_test.go) shows the baseline arms ACTION_OPERATE on
sarcophagi (ticks 3346/3054) while the object-attack path never fires. Upstream's StartPlrHit
family and the object HP/break rows are unported alongside.

## Expected vs actual

Expected: a hero blow that resolves onto a breakable object runs the upstream PlrHitObj ->
BreakObject chain (draw order included). Actual: the port's object interactions arm operate or
walk only; no object takes damage from the hero.

## Why this bean exists (the triage residual named it)

The id4-owner triage (.hermes/lane/goal7/triage-bodies/devilGo-hij1.md) named this piece "a
trajectory-moving fidelity piece with no owner bean yet; the parent names its home before the
next combat wave" - this draft is that home, filed under the gameplay feature. It is
trajectory-moving, so any landing here is measured under the u3sm guard with the committed
id4 census (TestLiveBootID4DormancyCensus) still green, one piece at a time, revert-and-record.

## Evidence

- .hermes/lane/goal7/pickup-result.md (candidate 6, kills 18, reverted)
- .hermes/lane/goal7/combat-result.md (the close-out; the operate/attack resolution split)
- internal/integration/liveboot_id4_census_test.go (the committed census; its operate/arm rows)
- Upstream pin: e1ad0c2b6c1721686928e9ef75fc0447037bd3f2 (objects.cpp, player.cpp)

## Open questions for triage

- The exact upstream verb row: when does a hero click resolve to object-attack instead of
  operate/walk (the cursor priority pass, the bShift branch, pcursobj)?
- Which objects on the live-boot level are breakable and does the tape's press set reach any?
- Whether the arm lands as one chunk or splits (the PlrHitObj damage draw vs the BreakObject
  drop/sound/occupancy rows).
