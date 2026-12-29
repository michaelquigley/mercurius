---
stages:
  - validate-before-staging
mercurius: ready_to_build s_iib9MHZ0DD3w
---

# stage the round log after validation

One stage covers the runner, its schema helper and the behavior callers observe through the broker. The response already stays in memory through validation, so the change needs no new storage or dependencies. Existing sessions, configuration and tool payloads need no migration.

## stage 1

Use the broker's in-process runner to reproduce a staging failure that masks the last validation check. Move staging, verify error reporting and the successful log format, and update the description of the write order.
