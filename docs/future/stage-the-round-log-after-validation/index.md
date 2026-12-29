---
title: stage the round log after validation
state: pending
since: 2026-12-29
created: 2026-12-28
tags: [defect]
log:
  - stamp: 2026-12-28
    note: terminus finding `log-written-before-validation`, first in run 2127a6cc29d9, latest in e60b78060fed — docs/journal/2026-12-28.md
---

move the round log staging in `execute` (`internal/runner/runner.go`) below the finding-limit check, so `_round.md.pending` is only ever written from output that has passed every check. take the verdict from the validated output and keep rendering the log from the original reviewer bytes. add a test that tells the two orders apart: output that passes the schema and fails a later check fails the round as `reviewer_failed` even when the pending log cannot be written.

## why

the log is staged after the schema check and before the strict decode, the id and readiness checks, and the finding limit. a runner killed in that window leaves a file formatted as a review, holding findings that never validated, in the round directory. nothing reads that file and the order has no recorded reason, so the fix is the move. until it lands, every terminus run that reaches the runner returns this finding as blocking.
