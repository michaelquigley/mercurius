# Agent-owned review workflow implementation plan

One proposed stage for the [design](agent-owned-review-workflow.md). The change spans the broker, the MCP interface and the guidance shipped with them.

## Stage 1. Separate review results from workflow instructions

1. In `internal/broker` remove the launch action field and its builder, including the special message for a project override. Remove the action from both branches of `runningConflict`. Preserve reviewer provenance, the lock and all available diagnostics.
2. In `internal/mcpserver` remove the corresponding result fields and guidance builders. Leave triage selection and counting intact. Revise the registered tool descriptions and the notes input descriptions in `schemas.go`. Explain whole-record replacement, keep the disposition enum and remove assumptions about who decides. Keep reviewer configuration advice accurate without teaching agents how to override the installation's reviewer.
3. In `internal/prompt` change only the assignment of responsibility in `needs_discussion`. In `cmd/mercurius` keep the session id and round number in all three `monitor --wait` outcomes and remove the scripted handoff. Have bootstrap print the [agent guide's repository URL](https://github.com/michaelquigley/mercurius/blob/main/docs/current/agent-guide.md) so it works outside a checkout. Remove advice on when to adopt a guard from the starter's comments while retaining its configuration example.
4. Rewrite `docs/current/agent-guide.md` as a short technical reference. Align the README, current docs index, user guide, MCP reference, operations, configuration and architecture with the implemented behavior. Explain `error.details.notes_path` in the MCP reference. A write failure at `_notes.json` leaves the replacement unapplied. A failure at `_notes.md` comes after the replacement. Document the removed keys and client impact under `Unreleased` in `CHANGELOG.md`.

### Verification

- Replace assertions that require the old instructions. Exercise `tools/list`, including the notes schema, and inspect the actual descriptions. Check both reviewer sources, a launch conflict with and without a usable lock note, and a still-running collection.
- Compare the wire fixtures against the design's table. Expect only the listed deletions in the launch, conflict, two collection and notes fixtures, plus description edits in the notes input schema. Keep all file fixtures unchanged. Cover advisory-only results as well as mixed and empty reviews.
- Check success text against the structured JSON. Check both error representations for a failed review with raw output and an unknown decision ref. Verify `raw_path` and `valid_refs` respectively in structured details. Keep the text format unchanged.
- Extend the existing notes replacement test. A commentary-only rewrite clears decisions. Force a Markdown write failure with a directory at `_notes.md` and verify `internal_error`, `notes_path` pointing to that file and updated JSON. Restore the path, retry the complete record and close the session. Check both notes files and the synopsis against the final record and confirm that the original log and verdict survive. Retain invalid disposition coverage.
- Check completed, failed and lost monitor output, the bootstrap message and the rendered verdict definition. Run `make test`. Exercise a session through MCP with the dummy reviewer and inspect the results as an agent would see them. Use the existing fixed reviewer tests for findings the default dummy doesn't produce.

The stage is complete when the design's acceptance criteria hold and the project checks pass.
