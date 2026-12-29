---
title: notes recorded after close do not reach the synopsis
state: horizon
since: 2026-12-29
created: 2026-12-27
tags: [enhancement]
log:
  - stamp: 2026-12-27
    note: found building the agent-owned review workflow; behavior kept and documented — docs/journal/2026-12-27.md
---

decide whether a closed session's synopsis should pick up notes recorded after it was written. `record_round_notes` accepts them and updates the notes files and `session_status`; `_synopsis.md` keeps what was true at close, and a second `close_session` answers `conflict`.

## background

the tools no longer put an order on the caller, so recording after close is an ordinary thing to do. refreshing the synopsis would keep it that way; refusing the notes would not.
