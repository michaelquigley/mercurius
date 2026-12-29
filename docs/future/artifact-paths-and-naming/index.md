---
title: artifact paths and naming
state: evaluating
since: 2026-12-29
created: 2026-09-18
tags: [defect]
---

Let callers supply just `{"path": "docs/Review Plan.md"}` to `start_review_round`. Resolve relative paths from the directory containing `mercurius.yaml`, default the snapshot name to the filename and explain the naming rules where the caller supplies `name`.

## why

Agents had to discover the rules by failing a call. A file called `Review Plan.md` worked with its absolute path and the name `review-plan`. The broker called `review plan` unsafe and refused a relative path even when the file was next to the config.

The name becomes a filename in the round directory. A duplicate could overwrite another snapshot, so the caller can supply a distinct name. The [agent guide][guide] gives the rules.

The same change [keeps the live path out of the reviewer prompt](../keep-the-live-artifact-path-out-of-the-reviewer-prompt/index.md).

[guide]: ../../current/agent-guide.md#running-a-round
