---
title: tell a running round from a failed one in a notes conflict
state: inbox
created: 2026-12-27
tags: [enhancement]
log:
  - stamp: 2026-12-27
    note: terminus finding `notes-conflicts-lack-round-state`, run e3d74fcad055 — docs/journal/2026-12-27.md
---

add the round's `state` to the details of the two `conflict` errors `record_round_notes` returns. a running round will accept notes later and a failed one never will, and today only the message tells them apart.
