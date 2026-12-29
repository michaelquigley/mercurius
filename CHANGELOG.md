# CHANGELOG

## Unreleased

## v0.3.1

CHANGE: **CI no longer uploads artifacts for pull requests or pushes to branches other than `main`.** It still tests, builds and checks the archive on those runs. Pushes to `main` and `v*` tags upload the Linux amd64 archive with a `build.json` record so `push feed` can verify and distribute Mercurius. On a tag, CI attaches the same archive to a draft release.

FEATURE: `start_review_round` accepts artifact paths relative to the directory containing `mercurius.yaml`. Each artifact needs only a `path` when its filename works as a snapshot name. Names can contain internal spaces. Use `name` to override a duplicate or reserved filename. Existing absolute paths and explicit names still work.

FIX: The reviewer prompt now points to the snapshot alone, so it no longer directs the reviewer to a live file that may have changed since the round started. The manifest and round log still give the source path.

FIX: Mercurius refuses snapshot names that collide on the log filesystem, including case variants on case-insensitive volumes. Artifact errors from the broker now identify the name, path and reason in `details`. Other failures writing a snapshot return `internal_error` with `details.snapshot_path`.

FIX: `collect_round` now reports `reviewer_failed` for invalid reviewer output even when the round log cannot be written. Mercurius finishes validation before starting the log, so a write error can no longer hide the finding counts when a review exceeds `max_findings`.

FIX: Claude Code reviews no longer fail at startup when the CLI rejects the JSON Schema draft 2020-12 declaration. Mercurius omits the declaration only from `--json-schema` and keeps the review constraints and finding limits.

## v0.3.0

CHANGE: **Tool results no longer tell the calling agent what to do next.** `next_action` is gone from the `start_review_round`, `collect_round`, and `record_round_notes` results and from the `details` of a launch `conflict`, and `triage.guidance` is gone from `collect_round`. A client that requires any of these fields breaks. The facts stay: state, reviewer and source, `monitor_command`, the running round's details, and the structured triage. A launch refused while the lock's note cannot be read now has empty `details`. How to present findings, when to pause, and whether to run another round are for the agent and its operator. Existing sessions, logs, notes, and synopses need no migration.

CHANGE: **`mercurius monitor --wait` prints different outcome lines.** It reports the outcome of a round it waited for as `session '<id>' round <n> completed` (or `failed`, or `lost`) and no longer prints a `next:` line. A round that had already finished when the monitor started is shown in the session view only, as before. Anything that matches the old lines needs updating.

CHANGE: Tool and argument descriptions cover inputs, effects, constraints, and recovery, and no longer script the conversation. `record_round_notes` now says that each call replaces the round's commentary and decisions.

CHANGE: The `needs_discussion` definition sent to the reviewer no longer says who settles the question.

CHANGE: The agent guide is now a short technical reference. `mercurius bootstrap` prints its published address, and the starter `mercurius.yaml` no longer advises when to add a guard.

## v0.2.1

CHANGE: **Tool results and session files change shape.** A field with nothing to report is now left out where it used to be `null`, an empty list is `[]`, and timestamps in tool results carry fractional seconds. Field names are unchanged.

CHANGE: **Tool arguments are checked strictly.** `session_id` is required wherever a tool needs one, and leaving it out answers `user_error` where it used to answer `not_found`. `round_number` must be a whole number of at least 1; leave it out of `collect_round` to get the latest round. Unknown arguments are refused.

CHANGE: **An unknown key in `mercurius.yaml` or the user-level config is an error.** The error names the key and the file, so a mistyped `review_focus` or `do_not_flag` no longer loads silently and runs a round without it.

FIX: A finding with an empty `id` is now refused. Two findings with empty ids used to pass as a valid review, and decisions recorded against them could not be told apart.

FIX: A reviewer name containing YAML punctuation, such as a colon, no longer corrupts the frontmatter of a round log.

CHANGE: Updated `github.com/michaelquigley/df` from `v0.3.12` to `v1.0.6`.

## v0.2.0

CHANGE: **The reviewer moves out of `mercurius.yaml` into a user-level config, `~/.config/mercurius/config.yaml`.** It is set once per installation and every project uses it. Run `mercurius bootstrap --user` to write a starter, then remove the `reviewer` block from each project file; a project file that still has one is refused. A project that needs its own reviewer uses a `reviewer_override` block, and each round reports which of the two it ran on.

CHANGE: **Session directories written by earlier versions are not read, and `status.json` is gone.** Sessions now live entirely on disk, so a session survives a server restart and any server process can collect, note, or close it. `session_status` reports the reviewer, finding limit, state, and failure per round instead of per session.

FEATURE: A review round runs in its own detached process, so a harness restart or idle shutdown mid-round no longer costs the review; the next server collects it as usual. The synopsis marks each round that outlived its server.

FEATURE: Only one round runs at a time per project. A second `start_review_round`, from any session, answers `conflict` naming the round that is running, so a lost session id no longer turns into a duplicate review.

FEATURE: Rounds have a timeout, `reviewer.timeout`, defaulting to 20 minutes. A reviewer that hangs is killed and its round fails, unless it had already produced a valid review, which is kept.

CHANGE: The server starts without a `mercurius.yaml`. A missing or broken config comes back from the tool call as a `user_error` naming the file, instead of a server that exits at launch and shows only a closed connection.

CHANGE: The reviewer and `max_findings` are read fresh for every round, like the calibration, so an edit takes effect on the next round without restarting the server.

CHANGE: Failed rounds stay on disk under their own number, and the retry is the next round. `collect_round` returns the stored failure, and the reviewer's raw output is kept in the round directory for troubleshooting.

CHANGE: `mercurius monitor` shows every round with its state and reviewer, and reports a round whose runner has died as lost.

CHANGE: The pi reviewer is sealed off from the host's own pi configuration during a review. Extensions, skills, prompt templates, directory trust, and startup network operations are all disabled, so a project's `.pi/` setup cannot run inside a review.

## v0.1.1

FEATURE: Now includes release build infrastructure for linux/amd64.

## v0.1.0

Initial release.
