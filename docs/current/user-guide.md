# User Guide

This guide describes how to use Mercurius with a design agent and a reviewer.

## Mental Model

You stay in the design agent's chat. The design agent calls Mercurius through MCP. Mercurius runs the configured reviewer against the supplied artifacts, returns structured feedback, and records the decisions it is given. How much of the triage you do yourself and how much the agent handles is between the two of you; Mercurius has no setting for it and asks for no pauses.

A **session** is a lightweight grouping of one or more **rounds**. Each round is atomic: it snapshots its artifacts, dispatches one review, returns findings, and accepts notes and decisions. No state from a round flows into the next round in the same session.

Mercurius is a reviewer broker, not an editor. It reads artifacts, snapshots them, asks for review, and records the audit trail. Artifact edits happen outside Mercurius.

## Choose the Reviewer, Once

The installation's reviewer is the default for every project. It is set once, in the user-level config. Write a starter and edit its `reviewer` block:

```sh
mercurius bootstrap --user
```

That writes `~/.config/mercurius/config.yaml` (or `$XDG_CONFIG_HOME/mercurius/config.yaml`):

```yaml
reviewer:
  name: codex
  impl: codex
  model: gpt-6.1-sol
```

`impl` is one of `codex`, `claude`, `pi`, or `dummy`. The block also takes `binary_path`, `extra_args`, and `timeout` (default `20m`); see [Configuration](configuration.md). Edits take effect on the next round in every project that uses this reviewer.

## Prepare a Project

Create a `mercurius.yaml` in the project you want reviewed (`mercurius bootstrap` writes a starter). It holds the calibration for this project and ordinarily names no reviewer:

```yaml
max_findings: 8
review_context: |
  Deployment: personal project, single supervised implementer.
  Preference: simple over highly defensive when both are correct.
settled_decisions:
  - id: observability-out-of-scope
    do_not_flag: missing production-grade observability or multi-tenant concerns
review_focus: |
  Pay particular attention to invariants specific to this project that the
  universal what-to-flag criteria do not already cover.
```

A `reviewer` block in `mercurius.yaml` is an error: every tool answers with a `user_error` telling you to remove it, because the default reviewer belongs in the user-level config. When one project genuinely needs a different reviewer, say for a second opinion on one arc, give it a `reviewer_override` block instead; it supplies the reviewer even when there is no user-level file, and Mercurius reports every round that runs on one. A user-level file that exists but is invalid still fails every call. See [Configuration](configuration.md#overriding-the-reviewer-for-one-project).

`review_context`, `settled_decisions`, and `review_focus` are configuration-only - they are not MCP tool inputs. Mercurius re-reads `mercurius.yaml` at the start of every round, so editing them between rounds takes effect on the next round with no session reopen.

Use `review_context` for calibration only: the stable framing of what kind of review this is - deployment model, stakes, scope, simplicity-vs-defensiveness preference. It is true in round one and still true in round fourteen.

Use `settled_decisions` for guards: decisions already made that the reviewer should stop raising (for example, an out-of-scope concern it keeps re-flagging). Each entry is `{id, do_not_flag}`; the reviewer reads `do_not_flag`, while `id` is your handle for editing or removing the guard. Recording a finding as `rejected` does not create a guard; only a `settled_decisions` entry does.

Use `review_focus` to direct the reviewer at project-specific surfaces that the base review philosophy does not already cover. The base prompt already carries the universal subtle-vs-obvious filter, so `review_focus` is typically just one paragraph naming invariants or risks unique to this project.

## Run the Server

Install or run Mercurius from this repository:

```sh
go install ./cmd/mercurius
```

Configure your MCP client to launch it:

```json
{
  "mcpServers": {
    "mercurius": {
      "command": "mercurius",
      "args": ["--config", "/absolute/path/to/mercurius.yaml"]
    }
  }
}
```

Mercurius speaks MCP over stdio. Logs go to stderr so stdout stays reserved for MCP messages.

The server does not read `mercurius.yaml` when it starts; every tool call does. So the server comes up in a project with no config file, and the first tool call answers with a `user_error` naming the path it looked for. Write the file (`mercurius bootstrap` writes a starter) and call again; the harness does not need to reconnect.

Sessions live on disk, not in the server's memory. If the harness restarts the server, or shuts it down while idle during a long triage, nothing is lost: the next tool call reads the session from its directory. You can even run a round in one harness and record notes and close the session in another.

## Open a Session

Ask the design agent to open a Mercurius session. The session itself takes no inputs: the reviewer and calibration are read from the configuration at the start of each round, and artifacts are passed at round-start time:

```json
{}
```

The response reports the session id and, as information about the configuration at that moment, the configured `max_findings`, the reviewer and where it came from (`user config` or `project override`; none, if no reviewer is configured yet), and `review_context_present` / `review_focus_present` booleans. None of these is bound to the session. The reviewer, `max_findings`, and calibration are resolved again at the start of every round and recorded on that round, so the session's status and synopsis report the reviewer round by round.

## Run a Round

Ask the design agent to start a round, passing the artifacts under review:

```json
{
  "session_id": "s_...",
  "artifacts": [
    { "path": "docs/design.md" },
    { "path": "docs/Review Plan.md" }
  ]
}
```

Mercurius reads relative paths from the directory containing `mercurius.yaml`. Absolute paths also work. Each snapshot takes its source filename by default, so this round gets `design.md` and `Review Plan.md`. The reviewer's prompt includes the snapshot path and contents. The manifest keeps the original location.

If two files share a filename, give one a different snapshot name, for example `{"path": "earlier/design.md", "name": "earlier design.md"}`. The same override works for filenames outside the [snapshot naming rules](mcp-tools.md#start_review_round), including those beginning with `_`.

Real review rounds can take longer than the MCP client's timeout, so Mercurius runs the round in the background and returns immediately with a monitor command, which watches the round from a terminal:

```sh
mercurius monitor --config /absolute/path/to/mercurius.yaml --session s_... --wait
```

Once the monitor reports completion, `collect_round` returns the result.

One round runs at a time per project. If the agent starts a round while another is running, in this session or another, Mercurius refuses with a `conflict`, which names the running round when it can be identified. The running round is unaffected; collect it once it finishes.

Each round has a timeout (`reviewer.timeout`, default `20m`). A round whose reviewer fails, produces invalid output, or runs past its timeout is recorded as failed and stays on disk under its number; `collect_round` reports the failure, and the reviewer's raw output, if any, is kept in the round's `_raw.txt`. The retry is the next round.

## Read the Findings

`collect_round` returns:

- `triage.findings`: blocking concerns and questions, in the reviewer's order.
- `triage.advisory_notes`: non-blocking polish or downstream considerations.
- `triage.next_finding`: the highest-ranked concern (highest severity, ties broken by id), or a question when there are no concerns.
- `triage.total_findings` and `triage.remaining_findings`: how many findings block, and how many besides `next_finding`.

These describe the review as returned. Working through them, in whatever order and with whatever pauses, is up to you and your agent.

## Record Notes and Decisions

`record_round_notes` records commentary and decisions for a completed round. It is optional, and there is no separate close-round step. Each successful call replaces the round's commentary and decisions, so a commentary-only call clears earlier decisions.

```json
{
  "session_id": "s_...",
  "round_number": 1,
  "commentary": "fixes landed for C-1; A-1 deferred.",
  "decisions": [
    { "ref": "C-1", "disposition": "fixed",    "note": "work order now has acceptance test." },
    { "ref": "A-1", "disposition": "deferred", "note": "not worth changing for this scope." }
  ]
}
```

Dispositions are `fixed`, `rejected`, or `deferred`:

- `fixed`: addressed in the artifacts.
- `rejected`: declined, for example as out of scope.
- `deferred`: acknowledged, to be handled later.

Decision refs match a concern, question, or advisory_note id from this round. Decisions are written to `_notes.json` and `_notes.md` inside the round directory; the immutable round log itself is not touched. A failed round takes no notes. Decisions do not carry forward into other rounds in the same session - each round starts cold.

## Another Round, or Close

Another round in the same session takes a fresh snapshot of the artifacts and gets a fresh review. Edits made between rounds, to `mercurius.yaml` (calibration, guards, `max_findings`) or to the user-level reviewer, are picked up automatically, since both files are re-read at the start of each round.

A `ready_to_build` verdict means the reviewer reported no blocking findings under your `review_context`. It can still carry advisory notes, which never block readiness.

Close the session with:

```json
{ "session_id": "s_..." }
```

There is no verdict on `close_session` - outcomes live on individual rounds. Closing a session marks the arc done and writes `<session>/_synopsis.md`, a tidy human-readable summary of every round, failed ones included (state, reviewer, verdicts, findings, decisions, commentary). The path is returned as `synopsis_path` in the close response; open it when you want one durable artifact that describes what happened in this session without walking each round directory. The synopsis is written once, at close. Notes recorded afterward update the round's notes files and `session_status`, and leave it unchanged.
