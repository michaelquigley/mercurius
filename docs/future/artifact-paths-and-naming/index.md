---
title: artifact paths and naming
state: pending
created: 2026-09-18
tags: [defect]
---

Make it possible to supply a review artifact correctly on the first call to `start_review_round`. Explain the snapshot naming rules where the caller supplies `name`. Consider accepting paths relative to the directory containing `mercurius.yaml` alongside absolute paths.

## why

Agents keep discovering the rules by failing a call. A file called `Review Plan.md` works with its absolute path and the name `review-plan`. Give it the name `review plan` and the only explanation is that the name is unsafe. Give it a relative path and the broker refuses it even when the file is next to the config.

The name becomes a filename in the round directory. The [agent guide][guide] gives the rules, but the tool's input schema describes both fields only as strings. The tool description mentions absolute paths.

Once the snapshot exists, [which path the reviewer sees](../keep-the-live-artifact-path-out-of-the-reviewer-prompt/index.md) is a separate question.

[guide]: ../../current/agent-guide.md#running-a-round
