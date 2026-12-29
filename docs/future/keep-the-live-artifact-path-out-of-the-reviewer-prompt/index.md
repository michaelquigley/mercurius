---
title: keep the live artifact path out of the reviewer prompt
state: evaluating
since: 2026-12-29
created: 2026-12-27
tags: [defect]
log:
  - stamp: 2026-12-27
    note: terminus finding `live-artifact-path-in-prompt`, run 2127a6cc29d9 — docs/journal/2026-12-27.md
---

remove the live source path from the artifact block the reviewer prompt renders (`writeArtifact` in `internal/prompt`), keeping the snapshot path. the manifest already records the source path for provenance.

## why

a reviewer with file tools can follow the live path after the caller has edited the artifact, and then the round's snapshot no longer shows what was reviewed.
