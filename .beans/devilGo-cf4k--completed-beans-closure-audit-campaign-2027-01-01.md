---
# devilGo-cf4k
title: Completed-beans closure audit campaign (2027-01-01)
status: completed
type: task
priority: high
created_at: 2027-01-01T14:45:12Z
updated_at: 2027-01-01T14:46:10Z
parent: devilGo-p1t8
---

## Goal

Closure audit: verify every completed bean's Proof of Work claims against the live tree at HEAD 1d42a22 (152 active completed beans, 22 read-only wave batches of ~7).

## Triage

Deep research: batch contract designed parent-side from the ledger-triage-campaign recipe after the open-bean audit round; verdict vocabulary VERIFIED/CITE-STALE/DRIFTED/FALSE/GATE-INCOMPLETE; children read live bodies (embedded-stale-copy guard), grep named symbols, check cited tests, run targeted package tests. Parent spot-checks non-clean verdicts before disposition. Estimate: 4h human dev.

## Acceptance criteria

- [ ] Every active completed bean carries a dated close-audit verdict write-back
- [ ] FALSE/DRIFTED closures dispositioned (scrap with Reasons or note) and verified from frontmatter
- [ ] GATE-INCOMPLETE PoWs repaired with commands/results/Residual
- [ ] beans-lint exits 0 after the batch; ledger committed + pushed

## Skills for coder

- /home/blaze/.agents/skills/beans/SKILL.md - ledger law for write-backs and scrapping
- /home/blaze/.agents/skills/keep-on-going/SKILL.md - campaign PoW discipline
- /home/blaze/.agents/skills/coding-rules/SKILL.md - read fully before any code-adjacent edit
- /home/blaze/.agents/skills/ponytail/SKILL.md - smallest-change law


## Progress log

Claimed 2027-01-01; 22 wave batches dispatched and returned before claim (all verdicts in hand).


## Proof of Work

- 152 active completed beans audited in 22 read-only wave batches at HEAD 1d42a22; every bean carries a dated CLOSE-AUDIT write-back (152/152 appends verified rc0). Tally: 126 VERIFIED, 15 CITE-STALE (substance true, cites dead/moved - corrected cites recorded), 5 GATE-INCOMPLETE (PoW format gaps repaired with explicit Residual lines or repair blocks), 5 DRIFTED, 1 FALSE.
- Dispositions (frontmatter-verified): scrapped the golden-fixture refresh recipe bean (closure FALSE - commits never merged, goal reached via the goldens-refresher beans); scrapped the 4 coding-rules round-2 batch beans + their parent full-pass bean with Reasons (5/26 verdicts at close, superseded by the two real sweeps).
- Gate repairs: explicit Residual lines appended to the three missing-Residual PoWs; the superseded-pointer PoW got a full repair block naming the resolving sibling's gates.
- Parent spot-checks: lint oracle live-run rc0 canary-pinned; real-archive MPQ decode walk PASS; town/crypt/L1 parity PASS; sqlc no-raw-sql rc0; beans-lint OK.
- Residual: 9 CITE-STALE beans keep the audit note as their cite correction (no status change); archived twins untouched (lint-clean history); DRIFTED-by-design supersessions recorded in note only.
