---
title: report the timeout when recovered reviewer output fails validation
state: inbox
created: 2026-12-29
tags: [defect]
source: terminus d249a9d56d24
---

When a reviewer prints a JSON object and then hangs until the deadline, keep a valid review. If that object fails validation, include `details.reason` of `timeout` and `details.timeout` alongside the validation diagnostics so the caller can tell that the reviewer also timed out.

## reproduction

A test reviewer printed a complete response and then slept past its timeout. An invalid verdict and a response over the finding limit each produced `reviewer_failed` with the original response in `_raw.txt`. Neither failure reported the timeout. The same reviewer with a valid response completed the round. This held before and after the log staging change.
