---
# devilGo-g6la
title: 'engine/assets dead code: removal decision + stale self-referential comments'
status: draft
type: task
priority: normal
created_at: 2026-11-26T17:56:12Z
updated_at: 2027-01-01T12:52:09Z
parent: devilGo-p1t8
---

v1on triage found internal/engine/assets has ZERO production importers (only its own test) and cannot open retail-named archives on Linux (lowercase .mpq probe). Decision owed: delete the package or record its purpose; plus stale comments - internal/assets/palette.go:32 cites *engine/assets.Stack as a satisfier (dead type), engine/assets/mpq.go:145 self-references the path it IS. Evidence: .hermes/lane/gate-parity/v1on-triage.md (corrections table + notes for the parent). Draft; triage owed.


## AUDIT (ledger-audit-campaign, 2027-01-01, HEAD 9ce1c39): STILL-LIVE

internal/engine/assets still exists, sole importer is its own test; lowercase .mpq probe unfindable on case-sensitive Linux; self-ref comments drifted (palette.go:35, mpq.go:175)
