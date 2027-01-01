---
# devilGo-u3sm
title: 'Post-kill RNG stream order: the itemgen draw chain is measured-and-reverted; the residual is the next RNG-consumer order after the kill''s item setup'
status: todo
type: task
priority: normal
created_at: 2026-12-29T13:25:30Z
updated_at: 2027-01-01T12:52:08Z
parent: devilGo-nxxo
---

## Triage (2026-12-29, brainer triage wave "the 9 reconciliation drafts")

Session: the goal7 drafts triage (brainer, read-only on code; bean writes via CLI by the
parent). Evidence: `.hermes/lane/goal7/reconciliation-2026-12-29.md` finding B-6,
`.hermes/lane/goal7/itemgen-result.md` slices 1-4, `.hermes/lane/goal7/clickpick-result.md`
slices 2-4, and the oracle bean's 2026-12-29 progress-log line. Every cite re-read from disk at
master `180968c` and PR #119 `67e9d72`.

### Root cause — the draft's premise is PARTLY STALE; corrected here

The draft body says "the corrected SetupAllItems/GetItemAttrs/drop order regresses the oracle
21→17→10 … measured and reverted". That was TRUE at the itemgen wave (itemgen-result.md:232-236):
the corrected draw chain alone regressed kills, so it was reverted. It is NO LONGER the state
of the tree: the click-pickup wave (PR #119, `67e9d72`) landed the corrected chain TOGETHER
with the corrected LOOT order — `Session.Loot` = PlanDrop → Allocate → Place(rnd 15) →
AdvanceRndSeed → Reseed(item seed) → SetupAllItems → recordUnique — and the oracle HELD
(kills 22 on the PR vs 21 on master; the reference item rows reproduce on their exact seeds:
id88 scroll seed 1461120781, id19 bow seed 267118136 dur 19/30, gold 6/11/11). The oracle
bean's 2026-12-29 log records it: "the corrected SetupAllItems draw order holds WITH the
corrected loot order — the objop regression was the loot order".

So the itemgen draw chain is LANDED (OPEN-PR). The residual this bean owns is exactly the
draft's second clause: **the next RNG-consumer order AFTER a kill's item setup** — once
`SetupAllItems`/`recordUnique` have run for the drop, which consumer draws next from the
vanilla stream, in what order. The candidates on the kill path, each a vanilla-stream consumer:
the per-tick monster AI re-anchor (`aiSeed`, Multiplayer-gated, monster.cpp:4273-4278), the
click-cursor item selection (`TrySelectItem`/`CheckCursorActions`), the `AutoPickup` hook at
`DoWalk` arrival, and the NEXT kill's re-anchor to its `rndItemSeed` (monster.cpp:4013-4015).
A wrong ORDER among these keeps every individual draw correct while moving the stream for all
later consumers — which is exactly the observable: the reference item rows match and the
trajectory still collapses (10 reference-killed seeds alive on the PR: ids 48, 49, 50, 53, 57,
61, 62, 64, 81, 97).

### Local research

- MASTER `internal/integration/liveboot_fixture_test.go:64` `liveBootKills = 21`; PR
  `liveboot_fixture_test.go:64` `liveBootKills = 22`. The reference has 31.
- MASTER `internal/integration/aitick_ai_test.go:32` `liveBootOverkilledSurvivorSeeds =
  {987078610, 1428992627}`; PR `:32` `{987078610, 1061422183}` — exact-set pins.
- `liveboot_oracle_test.go:20-56` the three hero-entry byte classes (4 / 13 / 33 = 50/1266)
  with owner strings naming the 10 reference-killed ids and the walk-arrival chain.
- The RNG law (AGENTS.md §6 "RNG streams", ADR-015 amendment 2026-12-03): ONE vanilla Borland
  LCG, `Reseed` = `SetRndSeed`, every vanilla consumer draws in upstream order; the save
  carries no RNG word.
- itemgen-result.md slice 1 (lines 1-120) is the ORDER-FIRST upstream map at the pin — the
  authoritative draw list this bean's probe replays against.

### Online research

None needed — the pinned upstream `e1ad0c2b6` is the source; no external fact is load-bearing.

### Scope — ONE worker chunk (6h): PROBE FIRST, then land under guard

This bean is the NEXT WAVE's headline owner together with the walk-arrival/re-aim chain (the
oracle bean's 2026-12-29 "Remaining owners" line names both). Its ACs are the wave contract's
spec. Shape:

1. **Slice 0 — the draw-order-first probe (2h).** A throwaway integration test (never
   committed) that instruments the vanilla stream: every `Reseed` and every draw with its
   consumer name and tick, across the 4853-tick live replay. Output: the post-kill consumer
   sequence for each of the 21/22 kills, diffed BY KILL against itemgen-result.md slice 1's
   upstream order. The probe's FIRST divergence after each kill's `recordUnique` is the
   finding. No production edit before the probe output is in the lane log.
2. **Slice 1 — land the corrected consumer order (4h)** under the regression guard, one
   consumer at a time, each RED-proven by the probe and GREEN only if the guard holds.

**Regression guard (binding, the wave contract cites this line):** every landed piece must
keep `liveBootKills >= 21` (the master floor; the PR's 22 is the working floor on the PR base)
and must not enlarge `liveBootOverkilledSurvivorSeeds`. A piece that regresses kills below the
floor is REVERTED with its probe output recorded — the itemgen wave's law, restated as the
spec.

**Not in scope:** the walk-arrival/re-aim chain's own mechanics (the co-owner — the hero's
click re-aim on arrival); this bean consumes its event ORDER only as it appears in the probe.

### Acceptance criteria

- [ ] TDD/probe first: the lane log carries the draw-order probe's per-kill consumer table
      BEFORE any production edit, with the first post-`recordUnique` divergence per kill named
      by consumer. Check: the lane log section "slice 0" exists with ≥21 kill rows and cites
      the first divergent consumer for at least one kill id.
- [ ] The probe is run against BOTH floors: master's 21 kills and the PR #119 base's 22.
      Check: the log carries both tables and names which base slice 1 lands on.
- [ ] Each landed consumer-order piece is RED-proven: removing it re-runs the probe and the
      divergence returns. Check: one mutation row per piece in the PoW with the RED tail.
- [ ] **The guard holds after every piece:** `go test -count=1 ./internal/integration -run
      'TestLiveBootOracle|TestLiveBootSurvivorsMatchReferenceExceptTwoTiles'` → ok, with
      `liveBootKills >= 21` asserted by the existing pin (raise the constant only with the
      probe's measured reason; never lower it).
- [ ] `liveBootOverkilledSurvivorSeeds` does not grow: the exact-set pin stays at its
      committed set or shrinks, never gains an id. Check: the same test run.
- [ ] Any piece that regresses the guard is reverted with its probe output recorded under a
      "reverted" row naming the consumer and the kills it cost. Check: the PoW's table has a
      row per attempted piece with landed/reverted.
- [ ] The trace-hash protocol: the live-boot trace hash moves with every landed piece; each
      hop is recorded OLD→NEW with the consumer reason. Check: the PoW table has one hop row
      per landed piece; the tape pin (`tapePinTraceHash`) is untouched unless the piece moves
      it, and then OLD→NEW with the reason.
- [ ] Sim-pure; `gofmt -l` empty; `go vet` rc 0; `golangci-lint` 0 issues;
      `go test -count=1 ./internal/...` all ok; `just parity` ok.
- [ ] `Estimate: 6h human dev` (probe 2h + land-under-guard 4h).

## Skills for coder

- `/home/blaze/.agents/skills/coding-rules/SKILL.md` — the probe is a mechanism; the consumer
  order is intent; keep them in separate functions.
- `/home/blaze/.agents/skills/ponytail/SKILL.md` — measure, change ONE consumer order at a
  time; no stream-order refactor without a probe row.
- `/home/blaze/.agents/skills/go-dev/SKILL.md` — the stream instrumentation is a test seam,
  injected, never a global.
- `/home/blaze/.agents/skills/go-tests/SKILL.md` — the probe is a throwaway integration test;
  the landed pins are the existing oracle tests, not new mocks.
- `/home/blaze/.agents/skills/port-parity-testing/SKILL.md` — order IS the parity fact here;
  diff by kill id set, never by position.

## Libraries

Go stdlib only. ebiten untouched.

## Acceptance criteria

- [ ] Slice 0: the draw-order-first probe (the next RNG-consumer order after each kill's recordUnique) recorded in the wave log BEFORE any production edit
- [ ] Every landed piece holds kills >= 21 with no overkill growth, re-measured after each piece; a regressing piece is reverted and recorded
- [ ] RED-first committed test per divergent branch; the trace hashes move only with a protocol row
- [ ] gofmt + vet + the touched packages' slice tests green (ulimit-wrapped); no comparator weakened


## AUDIT (ledger-audit-campaign, 2027-01-01, HEAD 9ce1c39): STILL-LIVE

corrected loot order on master (8cdeb7c drop.go PlanDrop); liveboot oracle still records 9 reference-killed ids alive + diverging hero bytes; premise numbers moved: kills 22 (liveboot_fixture_test.go:64), survivor set {987078610}
