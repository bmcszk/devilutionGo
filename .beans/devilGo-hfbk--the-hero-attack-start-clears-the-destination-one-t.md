---
# devilGo-hfbk
title: the hero attack start clears the destination one tile early (first track divergence tick 203)
status: draft
type: task
priority: high
created_at: 2027-01-02T16:46:35Z
updated_at: 2027-01-02T16:46:35Z
parent: devilGo-nxxo
---

# The hero attack start clears the destination one tile early (first track divergence tick 203)

## Problem (measured, the reference-track instrument 2027-01-02)

The reference hero per-tick track (internal/testdata/demo/demo_0.reference_track.tsv, from an
upstream reference-tape run at pin e1ad0c2b6c) matches the port's replay EXACTLY on ticks
0..202. At tick 203 the two tracks diverge: the port row is tile={90,48} future={90,48}
mode=Attack action=ACTION_NONE params=88,0,0,0 (the swing already started, the destination
cleared), while the reference row is tile={90,48} future={91,48} mode=Walk
action=ACTION_ATTACKMON params=88,0,0,0 (still walking toward monster 88 with the attack
armed). The reference reaches the attack at tick 211: mode=Attack tile={91,48}. The first
TILE divergence is tick 211. So the port's attack-start / destination-clear timing fires one
tile early: upstream keeps walking until the adjacency condition turns the armed
ACTION_ATTACKMON into the swing, and the port converts it at range 2 instead of range 1 (or
clears the destination at the wrong check).

## Expected vs actual

Expected: the hero walks the armed attack to the adjacency tick upstream uses, so tile 211
sees the reference's mode=Attack at {91,48}. Actual: the port swings at tick 203 from
{90,48} and never stands on {91,48} at the attack tick - the whole downstream trajectory (and
every guard-sensitive survivor row) inherits the offset.

## Why this bean is the directed target

Three waves of combat-wiring pieces were measured and REVERTED because every shape moved the
hero onto the object-0 sarcophagus press from a different tile. The track instrument now
names the FIRST divergence tick and row, so this is the first fidelity fix whose acceptance
is a directed assertion: after the fix, the port's track must match the reference through
tick 203 (and the tile through 211), measured by
internal/integration/reference_track_test.go on the committed manifest.

## Evidence

- internal/testdata/demo/demo_0.reference_track.tsv (rows 203, 211; the provenance header)
- internal/integration/reference_track_test.go (the committed track-diff test)
- .hermes/lane/goal7/track-result.md (the upstream dump, the tick mapping, the ESC pause
  finding, the cursor-track rows)
- Upstream pin e1ad0c2b6c1721686928e9ef75fc0447037bd3f2: player.cpp the destination machine
  (CheckNewPath, the destAction execution rows) and the attack adjacency rows; the port's
  internal/game/player path.go the destination machine counterparts

## Open questions for triage

- Upstream's exact conversion point: which check converts the armed ACTION_ATTACKMON into
  StartAttack (distance-to-enemy threshold, IsPlayerAdjacentToObject rows, the action-frame
  timing), at file:line on the pin.
- The port's counterpart (path.go destinationOperate / the attack verb rows) and the exact
  guard that differs (the runDestination clear timing :393-411 was cited by earlier triages).
- Whether the fix is one row (the threshold) or the clear-timing family, and whether the
  census/u3sm guard holds on the corrected trajectory (the divergence at 203 moving to match
  removes the early-tile offset that fed every prior revert).
- The cursor-track consequence: the tick-208 cursor divergence follows the hero divergence;
  re-measure after the fix.
