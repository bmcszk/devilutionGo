---
# devilGo-l9lj
title: 'persist: DeleteHero transaction + migration atomicity nits (PR11 N1+N2)'
status: completed
type: task
priority: normal
created_at: 2026-11-01T22:21:12Z
updated_at: 2027-01-01T14:45:30Z
parent: devilGo-6xu2
---

Wrap DeleteHero 4 sequential deletes (store_sqlite.go:152-173) in db.BeginTx; make applyMigration DDL+version stamp atomic or pin the IF-NOT-EXISTS invariant with a comment (migrate.go:51-64). PR11 brainer nits N1+N2, robustness only, no parity impact.

## Proof of Work

- BeginTx wraps all four deletes; migration replay invariant pinned; regression-test follow-up devilGo-ym0r.


## CLOSE-AUDIT (closure-audit-campaign, 2027-01-01, HEAD 1d42a22): VERIFIED

Wave batch re-verified the PoW claims against the live tree: named symbols/files present, cited tests exist, targeted package tests green.
