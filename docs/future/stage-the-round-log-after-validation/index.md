---
title: stage the round log after validation
state: evaluating
since: 2026-12-29
created: 2026-12-28
tags: [defect]
log:
  - stamp: 2026-12-28
    note: terminus finding `log-written-before-validation`, first in run 2127a6cc29d9, latest in e60b78060fed — docs/journal/2026-12-28.md
  - stamp: 2026-12-29
    note: staging finding resolved, three vetoes in run d249a9d56d24 — docs/journal/2026-12-29.md
---

move the round log staging in `execute` (`internal/runner/runner.go`) below the finding-limit check, so `_round.md.pending` is only ever written from output that has passed every check. take the verdict from the validated output and keep rendering the log from the original reviewer bytes. add a test that tells the two orders apart: output that passes the schema and fails a later check fails the round as `reviewer_failed` even when the pending log cannot be written.

## why

the runner used to stage the log after the schema check and before the strict decode, the id and readiness checks, and the finding limit. a runner killed in that window could leave a formatted review on disk with unchecked findings. a failed staging write could hide a validation error from the caller.
