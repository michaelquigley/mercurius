# Agent Guide

A technical reference for an agent calling Mercurius. Mercurius runs an independent review, reports what happened, and records decisions. How findings are presented, who acts on them, when to pause, and whether to run another round belong to the calling agent and its operator. The full contract is in [MCP tools](mcp-tools.md).

## Sessions and rounds

A session groups rounds. Each round is single-shot: a fresh reviewer reads that round's artifacts with no memory of earlier rounds. Sessions live on disk, so any server process can serve any session by its id.

| Tool | Effect |
| --- | --- |
| `open_session` | creates a session and returns its `session_id` |
| `start_review_round` | snapshots the artifacts and starts a review in the background |
| `collect_round` | returns a round's review, or its stored failure |
| `record_round_notes` | replaces a completed round's commentary and decisions |
| `session_status` | lists the session's rounds and their state |
| `close_session` | writes the session synopsis and closes the session |

## Running a round

- An artifact can be just `{"path": "docs/Review Plan.md"}`. Paths are absolute or relative to the directory containing `mercurius.yaml`.
- The snapshot name defaults to the filename, including any extension. Supply `name` to resolve a duplicate or override an invalid filename. Names must be unique in the round and contain 1 to 64 ASCII letters, digits, periods, underscores, hyphens or internal spaces. The names `.`, `..` and names starting with `_` are reserved.
- The round runs in its own process and survives a server restart. `collect_round` answers `conflict` while it runs, and `monitor_command` watches it from a terminal.
- One round runs at a time per log destination. A second launch answers `conflict`. When the running round can be identified, `details` names its session and round, and `collect_round` on that session returns it once it finishes. A new session does not get around the limit.
- A failed round keeps its number and stays on disk. A retry is the next round.

## Reading a review

The verdict is in each entry of `reviewers`, at `raw.verdict`:

- `ready_to_build`: no blocking findings. It can still carry advisory notes.
- `needs_changes` or `needs_discussion`: at least one blocking concern or question.

The `triage` object arranges the same review:

- `findings`: the blocking concerns and questions, in the reviewer's order.
- `next_finding`: the highest-ranked concern, or a question when there are no concerns. Absent when nothing blocks.
- `total_findings` and `remaining_findings`: the number of blockers, and the number besides `next_finding`. Neither tracks progress.
- `advisory_notes`: non-blocking notes, outside the finding limit.

## Recording decisions

- A decision is `ref` (a concern, question, or advisory note id from the round), `disposition` (`fixed`, `rejected`, or `deferred`), and an optional `note`.
- Each successful call replaces the round's commentary and decisions. A commentary-only call clears earlier decisions.
- Recording is optional. Another round and `close_session` do not require it, and a decision never changes the reviewer's verdict.
- A closed session still accepts notes. They update the notes files and `session_status`, and leave the synopsis written at close unchanged.
- A failed write answers `internal_error` with `details.notes_path`. See [`record_round_notes`](mcp-tools.md#record_round_notes) for what has been saved and how to recover.

## Errors

An error result's text carries the code, the message, and the cause when there is one. Diagnostics such as `monitor_command`, `raw_path`, and `valid_refs` are only in `structuredContent.error.details`.

- `user_error`: the arguments or configuration need fixing.
- `not_found`: no such session or round.
- `conflict`: the current state does not allow the call.
- `reviewer_failed`: the round's review did not produce a usable result.
- `internal_error`: a broker fault, or a file that could not be written or read.

## Configuration

- By default the reviewer comes from the user-level config, set once per installation. `mercurius.yaml` takes no `reviewer` block. When a tool reports one, the fix is to remove it, not to rename it.
- `reviewer.source` says where a round's reviewer came from: `user config` or `project override`.
- `mercurius.yaml` holds `review_context` (the stable framing of the review), `settled_decisions` (decisions the reviewer should not raise again), `review_focus`, `max_findings`, and `log_destination`. All are read at the start of every round. See [Configuration](configuration.md).
