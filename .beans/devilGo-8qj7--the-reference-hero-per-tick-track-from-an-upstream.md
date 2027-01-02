---
# devilGo-8qj7
title: the reference hero per-tick track from an upstream reference-tape run
status: draft
type: task
priority: high
created_at: 2027-01-02T15:59:40Z
updated_at: 2027-01-02T15:59:40Z
parent: devilGo-nxxo
---

# The reference hero per-tick track from an upstream reference-tape run

## Problem (measured, three waves of reverts)

The fidelity campaign's guard keeps failing the same way: every combat-wiring
piece (and the pickup pieces) moves the hero's trajectory, the recorded press
resolves the object-0 sarcophagus lid cell, id 4 activates, and the u3sm subset
leg fails. The id4 census now measures the divergence per unit (arming press
tick, hero tile, cursor tile), but nothing measures the REFERENCE's own
per-tick hero trajectory, so every next piece is a guess-measure-revert round.
The id4 triage's residual states it: the reference hero's per-tile track is not
in any committed artifact (only the end state); only an upstream reference-tape
run can produce it, and the parent decides whether to spend the run.

## What this bean owns (instrument, test-side)

A measurement instrument that runs the upstream devilutionX clone at pin
e1ad0c2b6c against the same retail MPQs + the reference save + the live-boot
demo tape and records the hero tile (and the monster target/activation rows it
takes to bisect) per tick into a committed census manifest. The port then diffs
its own per-tick track against the reference's and the first divergence tick
becomes the next wave's directed target instead of a guess. Shape: upstream-run
side produces a dump; the port side gets a fixture-loading test that asserts its
replay's track against it (test-only, like the census).

## Evidence

- .hermes/lane/goal7/herocombat-result.md (the per-unit divergence rows: t3314
  hero {45,69}, t3438 hero {43,70}; the census's variant row t3405 hero {47,71})
- .hermes/lane/goal7/combat-result.md, pickup-result.md (three waves of guard
  reverts, all trajectory-coupled)
- The id4 triage residual (.hermes/lane/goal7/triage-bodies/devilGo-hij1.md)
- Upstream clone: ~/github/bmcszk/devilutionX at pin
  e1ad0c2b6c1721686928e9ef75fc0447037bd3f2 (clean)

## Open questions for triage

- Upstream demo playback at the pin: the CLI flags for demo replay + save dir +
  data dir, and whether it runs headless (SDL_VIDEODRIVER=dummy or a --dump-* /
  --record mode) without a window; what per-tick output upstream can emit
  (a logging patch is ADR-legal? it lives in the UPSTREAM clone, never imported
  by the game) - a logging build of the upstream clone is the likely shape.
- The retail asset env for the run (the lane logs carry DG_ASSET_ARCHIVES=).
- Which rows the dump carries to make the FIRST-divergence tick bisectable (hero
  tile + mode + the tile of the press the cursor resolved).
