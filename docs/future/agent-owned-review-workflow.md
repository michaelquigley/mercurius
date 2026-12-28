# Agent-owned review workflow

Proposed change to Mercurius. See the [implementation plan](agent-owned-review-workflow-work-order.md).

## Who decides

Two agents can use the same review differently. One might work through every finding with an operator. Another might handle routine findings, record its decisions and ask for help on a question of intent. Today Mercurius tells both agents to stop twice per finding, even though the broker has no such requirement.

Mercurius should run an independent review, report what happened and record decisions. The calling agent and its operator decide how to present findings, who can act, when to pause and whether to run another round. The same tools should serve both agents without a workflow setting or a dependency on any particular agent practice.

## What changes on the wire

Remove these fields entirely. This is a breaking change for clients that require them. Clients can use the existing facts below and supply their own workflow.

| Response | Remove | Still available |
| --- | --- | --- |
| `start_review_round` | `next_action` | Session and round, state, reviewer and source, timing, status path and monitor command |
| Launch `conflict` while the lock is held | `error.details.next_action` | Error code and message, plus the existing running-round details when available |
| `collect_round` success | `next_action` and `triage.guidance` | Manifest, log path, reviewer output, usage and all structured triage data |
| `record_round_notes` success | `next_action` | Round, notes path, commentary flag and decision count |

An unreadable or invalid lock note still yields a conflict, with empty `details`. All other response fields, tool arguments, validation and error codes stay as they are.

Success text and `structuredContent` carry the same JSON. On a tool error, text retains the code, message and optional cause. Clients need `structuredContent.error.details` for the full diagnostics, such as a monitor command, raw output path or valid decision refs.

`triage.findings` keeps its order. `next_finding` still identifies the highest-ranked concern, or a question if there are no concerns. It is absent without blockers. `remaining_findings` counts the other blockers. Neither field tracks progress through a conversation. Advisory notes stay separate. A recorded decision never changes the reviewer's verdict.

## What the tools explain

Tool and argument descriptions explain inputs, effects, constraints and recovery. For example, each successful `record_round_notes` call replaces the round's entire commentary and decisions. A commentary-only rewrite clears earlier decisions. Recording notes is optional and imposes no new condition on starting another round or closing the session. The existing `ref`, `disposition` and optional `note` work regardless of who made the decision.

The broker writes `_notes.json` first. Status and the synopsis at close read that file. If writing `_notes.md` then fails, the replacement already counts, even though the tool returns `internal_error`. After correcting the write problem, resubmitting the complete intended record refreshes both files.

Keep reviewer selection visible through `reviewer.source`, including `project override`. Drop instructions to announce it or hand monitoring to the operator. Keep configuration diagnostics and the one-round-per-log-destination constraint. The monitor can identify the session and round for `collect_round` without assigning anyone the next turn.

Keep the independent reviewer's criteria, calibration, guards and output schema. Describe `needs_discussion` as an unresolved readiness-blocking question without naming who must resolve it. Only Mercurius's own workflow instructions are in scope. Leave reviewer output and caller-supplied text untouched, even when they recommend an action.

## Acceptance

Both agents can discover and use all six tools, collect a review with or without blockers, record or replace decisions and proceed under their own instructions. Neither encounters a prescribed conversation in tool metadata, results, errors, CLI output or the supplied guides. Existing sessions, review logs, notes and synopses require no migration.
