# Operations and Troubleshooting

## Installing CI Builds with Push

[GitHub CI](../../.github/workflows/ci.yml) runs `make test`, builds Mercurius for Linux amd64 and checks the executable's version, commit and target. On pushes to `main` and `v*` tags it uploads `mercurius-linux-amd64`. The artifact holds `mercurius-linux-amd64.tar.gz`, containing `mercurius`, `build.json`, `README.md`, `CHANGELOG.md` and `LICENSE`.

On a tag, CI also attaches the same archive as `mercurius-<tag>-linux-amd64.tar.gz` to a draft release. A rerun replaces the asset on a draft and refuses a release it finds published. Wait for the job to finish before publishing.

After the first successful upload with `build.json`, add this entry under `feeds` in the [`push feed` config](https://github.com/michaelquigley/push/blob/v0.2.2/docs/current/feed.md).

```yaml
- repository: michaelquigley/mercurius
  workflow: ci.yml
  binary: mercurius
  ci: mercurius-ci
```

The CI source follows the highest numbered successful run with an eligible artifact. A tag build qualifies while its release is still a draft. For published releases, add `release: mercurius-release` to that entry once the release marked Latest includes `build.json`. The v0.3.0 workflow omitted that record.

On each client, follow one of `mercurius-ci`, `mercurius-release` or the manual `make push` entry `mercurius` per install directory. All three install the same filename. Run `mercurius version` at the path your MCP client launches and restart the server between sessions after an update.

## Monitor a Running Round

`start_review_round` returns a `monitor_command`. Run it in a terminal:

```sh
mercurius monitor --config /abs/path/to/mercurius.yaml --session s_... --wait
```

`--wait` prints the session view and, when the latest round is running, polls its `_state.json` once per second until it completes or fails, or the monitor finds it lost. It then prints the outcome. A round it saw complete prints something like:

```text
session 's_...' round 1 completed
log: '/abs/path/to/reviews/s_.../round-01/_round.md'
```

A failed or lost round prints the same first line with `failed` or `lost`, followed by the stored error or a note that the runner is gone. If the latest round has already completed, failed, or been lost when the monitor starts, there is nothing to wait for: the session view is the whole output, with no outcome line.

Without `--wait`, monitor prints the session and every round in it, with each round's state and reviewer, and exits:

```sh
mercurius monitor --config /abs/path/to/mercurius.yaml --session s_...
```

List known sessions:

```sh
mercurius monitor --config /abs/path/to/mercurius.yaml --all
```

The monitor only reads. It reads `session.json` and the round states directly, never writes, and never creates the log destination or the lock file, so it is safe against a read-only log destination. A round marked running whose runner is gone is printed as `lost`; the monitor does not record it, and the next server call on that session does.

## Iterating on `review_context` / `review_focus`

`mercurius.yaml` is the only source for these fields. To preview how the assembled prompt looks before running a real round against the configured reviewer, give the project a `dummy` reviewer through `reviewer_override` (and remove it afterward), open a session, and run a round. The dummy reviewer returns instantly, and the assembled prompt is written to `<session>/round-01/_prompt.md` for inspection.

## Long Reviews and MCP Timeouts

Real reviewer runs can outlive an MCP client's tool timeout. Use `start_review_round` and the returned monitor command rather than expecting a synchronous response. While the round is running, `collect_round` answers `conflict` with `session_id`, `round_number`, `status_path`, and `monitor_command` in its details.

Every round is bounded by `reviewer.timeout` (default `20m`; see [Configuration](configuration.md)). A round whose reviewer is still running at the deadline has the reviewer's whole process group killed, its own children included, and is recorded as failed with `details.reason: timeout`, unless the reviewer had already produced a valid review, in which case the round completes with it.

## Server Restarts

Sessions live on disk, so a server restart loses nothing that was recorded. A harness that restarts the server, or shuts it down while idle, during triage leaves the session intact: the next tool call, in a fresh process, reads the session directory and carries on. A session can be opened under one harness and triaged and closed under another.

A round runs in its own process, detached from the server, so a server that dies mid-round does not take the round with it. The runner finishes the review, writes the outcome, and marks the round `outlived_server`; `collect_round` from the next server returns it as usual. `session_status` and the synopsis show the mark per round.

If the runner itself dies (killed, or the machine goes down), the kernel kills its reviewer with it. The round's state still says `running`, and the lock is free; the next `collect_round`, `session_status`, `close_session`, or `start_review_round` records it as failed with `reviewer_failed` and `details.reason: runner_lost`, and the next round starts normally. The round directory, its inputs, its prompt, and `_runner.log` stay on disk.

## The Runner's Log

Each round's runner writes its own log to `<session>/round-NN/_runner.log`: when the round started running, the runner's and the reviewer's pids, and how the round ended, including whether it outlived its server. A runner that could not start the round at all, or could not write its final state, says why here. It is the first place to look when a round failed in a way `collect_round` does not explain.

## Killing a Round by Hand

The timeout bounds every round, so a hung review ends on its own. To end one sooner, read the pids the round recorded: `runner_pid` and `reviewer_pid` in its `_state.json`, also given as `runner_pid` in the details of a launch `conflict`. Kill the runner:

```sh
kill -KILL <runner_pid>
```

The kernel takes the reviewer down with it, and the next server call records the round as `runner_lost`. Check the pid before you use it: the pids are recorded for you to read, and a round found dead long after the fact may name a pid that now belongs to something else. Mercurius itself never signals a recorded pid.

## A `conflict` on Launch

One round runs at a time per log destination. A `start_review_round` while another round is running, in this session or any other, answers `conflict`. When the lock's note can be read, the details name the running round (`running_session_id`, `running_round_number`), when it started (`started_at`), how long it has been running (`running_for`), its runner's pid (`runner_pid`, once the runner has recorded it), whether it was started by the server now answering (`started_by_this_server`), and the monitor command for that session; otherwise they are empty. A round started by another server usually means an earlier server died and its round carried on, or another harness is reviewing in this project. The round is not lost: wait for it to finish, then `collect_round` on that session. Opening a new session does not get around the guard, and is not meant to.

A server or monitor checking for a dead round holds the lock for a moment. `start_review_round` retries a held lock briefly before refusing, so this rarely shows; a launch that still loses that race answers `conflict` and succeeds when repeated.

## Session Files

Each session directory holds `session.json` (the session's id, when it opened, and whether and when it closed) and one directory per round. Each round directory holds `_state.json` (running, completed, or failed, with timings, the runner's and reviewer's pids, whether the round outlived its server, and the stored error), `_run.json` (the reviewer, `max_findings`, calibration presence, and artifact manifest the round ran with), `_runner.log`, and the round's prompt, config snapshot, artifacts, outcome, and notes. See [Architecture and storage](architecture.md#session-directory-layout) for the full layout. There is no `status.json`.

## Session Synopsis

When `close_session` succeeds, the broker writes `<session>/_synopsis.md`: one durable, human-readable summary of the entire session, rendered from the session directory. It opens with a skimmable summary (round count, failed rounds, reviewers, latest verdict, decision tallies) and continues with a round-by-round detail block that restates each round's state, reviewer, calibration presence, the reviewer's findings, decisions recorded via `record_round_notes`, and any commentary. Failed rounds are listed with their stored error, and rounds that outlived their server are marked. The per-round files remain the record of each round's raw reviewer output and human notes.

The synopsis is written once, at close. A closed session still accepts `record_round_notes`, which updates the round's notes files and `session_status` and leaves the synopsis unchanged.

## Error Codes

Five stable codes cover the operational surface:

- `user_error`: caller-fixable. A missing or unparseable `mercurius.yaml`, or a `reviewer` block in it; an invalid user-level config; no reviewer configured in either file; artifact validation; decision validation; a bad log destination.
- `not_found`: the addressed entity does not exist (unknown or malformed session id, a directory that is not a session in this layout, unknown round).
- `conflict`: the operation can't run in the current state (session closed, another round running in the project, round still running, notes on a failed round, session already closed).
- `reviewer_failed`: a round's reviewer subprocess failed, its output failed validation, it timed out (`details.reason: timeout`), or its runner was lost (`details.reason: runner_lost`). Retryable; the retry is the next round.
- `internal_error`: a broker bug, a file Mercurius could not write, or a session or round file that exists and cannot be parsed (the error names the file).

The `details` map on each error response carries context (session id, round number, state path, raw output path, etc.). It is in `structuredContent`; the error's text carries only the code, message, and cause. The agent reads `code` for branching and `message` for the human-readable reason. An `internal_error` from `record_round_notes` can leave the commentary and decisions already replaced; see [`record_round_notes`](mcp-tools.md#record_round_notes).

Refusals (a `conflict`, a `user_error`) go back to the caller and are not stored anywhere. A round's failure is stored with the round, in its `_state.json`, and `collect_round` returns it for as long as the round directory exists. The stored error caps `details.cause` at 8 KiB. For reviewer or validation failures, `details.raw_path` points to any output saved in `_raw.txt`. If saving it fails, `details.raw_write_error` records why.

## Cleanup

Mercurius does not delete session directories, failed rounds included. They are the audit trail. Delete old session directories manually when you no longer need the logs or snapshots; `runner.lock` in the log destination can be left in place or deleted while no round is running.

## Residuals

Hazards the current design leaves open on purpose:

- **A snapshot can double as reviewer instructions.** A reviewer that loads `AGENTS.md` or `CLAUDE.md` from its working directory may pick up a snapshot by that name. Override the snapshot name when reviewing an instruction file. See [reviewer context](architecture.md#working-directory-and-project-context-files).
- **A close and a start can cross.** `close_session` checks that no round is running and then writes `closed`, without holding the runner lock. A `start_review_round` on the same session from another process in that gap produces a round in a closed session, which the synopsis already written will not list. It takes two agents acting on one session in the same instant.
- **A reviewer's own children can outlive it.** The timeout kills the reviewer's whole process group. Two other paths do not: when the runner dies, the parent-death signal reaches the reviewer and not the processes it started; and when the reviewer exits on its own leaving a child behind, the wait delay closes the output pipes and moves on without killing anything.
- **A harness that kills by control group still kills the runner.** The runner's own session and process group escape a group kill and a hangup aimed at the server. They do not escape a cgroup being torn down, as a service manager does when it stops a unit.
- **A dead runner leaves reviewer scratch behind.** The codex reviewer's temporary `CODEX_HOME` in the round directory (`.codex-home-*`) is removed on a normal return and not when the runner is killed. It holds symlinks, not copies.
- **An interrupted write can leave a partial log.** If the runner dies after validation, `_round.md.pending` can remain in the round directory. Mercurius ignores it. Check `_state.json` for `completed` before relying on the published review and log.
- **An update can mix builds in one session.** Replacing the executable leaves a running server and any active round on their original builds. The server starts the next round from the same path, which can now point at a newer build. Session and round files are read strictly, so a field the reader does not know causes an `internal_error` naming the file. If a change affects those files, update between sessions and restart the server before opening another.
- **The stored reviewer output changes layout.** `_review.json` and `collect_round` hold the reviewer's object decoded and written back with sorted keys. Its content is exact, numbers and nulls included. `_round.md` indents the original JSON and preserves the reviewer's key order.
- **A config key meant for another tool is refused.** An unknown key in either config file is an error, with no way to mark one as deliberate.
- **A launch can be refused for a moment by a check.** A server marking a dead round, or a monitor looking at one, holds the lock briefly. The retry covers it; a launch that still loses says `conflict` and succeeds when repeated.
