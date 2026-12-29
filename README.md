# Mercurius

_Mediates the design-build duel._

Mercurius is a workflow broker that sits between a design agent and an implementing agent during the iterative review of design documents and work orders.

## The problem

A common pattern when building software with AI collaborators:

1. A design agent helps you think through and document a piece of work.
2. An implementing agent reviews the design before building, and surfaces concerns.
3. You shovel feedback between the two across rounds until the design is buildable.

Step 3 is the tax. Moving feedback from one agent to another is mechanical work, and the human in the loop ends up spending attention on transport when it should be reserved for decisions.

## What Mercurius does

Mercurius runs as an MCP server that the design agent can call. The design agent opens a session (a light grouping of related rounds), then for each review:

1. Runs the implementing agent against the supplied artifacts under a constrained review prompt.
2. Returns structured output — readiness verdict, blocking concerns/questions, advisory notes — rather than free-form prose.
3. Logs the round to a self-contained per-round directory so the audit trail accumulates without effort.

What happens next belongs to the calling agent and its operator: how to present findings, who can act on them, when to pause, and whether to run another round. Mercurius records the commentary and decisions it is given.

Rounds are single-shot and self-contained: artifacts and findings are scoped to one round; nothing carries forward between rounds in the same session. A session can hold as many rounds as the work needs. The config is re-read at the start of each round, so edits to calibration or guards between rounds take effect with no reopen.

Mercurius is reviewer-agnostic by design. Codex, Claude, and pi are implemented today; the interface is built so other implementing agents can be swapped in without touching the orchestration layer.

## Status

Mercurius has a working local MCP server, Codex, Claude, pi, and dummy reviewers, background single-shot review rounds, structured output validation, per-round logs, and CLI monitoring.

- [`docs/current/`](docs/current/README.md) — documentation for the current implementation
- [`docs/current/user-guide.md`](docs/current/user-guide.md) — real-world usage guide
- [`docs/current/agent-guide.md`](docs/current/agent-guide.md) — short technical reference for an agent calling the tools
- [`docs/future/`](docs/future/) — future changes and deferred designs
- `mercurius bootstrap` — write a starter `mercurius.yaml` into the current directory

## Install

From this checkout:

```sh
go install ./cmd/mercurius
```

Initialize a new project with a starter config:

```sh
cd /path/to/your/project
mercurius bootstrap
```

This writes `mercurius.yaml` into the current directory using the embedded template. Pass `--force` to overwrite an existing file.

Then run the MCP server on stdio:

```sh
mercurius --config /absolute/path/to/mercurius.yaml
```

Logs go to stderr because stdout is reserved for MCP transport messages.

## Configuration

By default every project runs on the installation's reviewer, set once in the user-level config `~/.config/mercurius/config.yaml` (`mercurius bootstrap --user` writes a starter):

```yaml
reviewer:
  name: codex
  impl: codex
  model: gpt-6.1-sol
```

Each project's `mercurius.yaml` holds the calibration for that project and ordinarily names no reviewer (`mercurius bootstrap` writes a starter):

```yaml
max_findings: 6
review_context: |
  Calibration only: the stable framing of what kind of review this is
  (deployment model, stakes, scope, simplicity-vs-defensiveness preference).
settled_decisions:
  - id: observability-out-of-scope
    do_not_flag: missing production-grade observability or multi-tenant concerns
review_focus: |
  Add project-specific things to look for that the base review philosophy
  does not already cover.
```

`review_context` (calibration), `settled_decisions` (guards — decisions already made that the reviewer should stop re-raising), and `review_focus` are read from this file; they are not MCP tool inputs. Mercurius re-reads both files at the start of every round, so edits between rounds take effect on the next round with no session reopen. A `reviewer` block in `mercurius.yaml` is an error; a project that needs its own reviewer uses `reviewer_override`. See [Configuration](docs/current/configuration.md).

## MCP Usage

Example MCP client configuration:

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

Tools exposed:

- `open_session`
- `start_review_round`
- `collect_round`
- `record_round_notes`
- `close_session`
- `session_status`

To try a review, connect an MCP client, call `open_session`, then call [`start_review_round`](docs/current/mcp-tools.md#start_review_round) with the session id and an artifact such as `{"path": "docs/design.md"}`. Paths can be absolute or relative to the directory containing `mercurius.yaml`. Monitor the round with the returned command.

```sh
mercurius monitor --config /absolute/path/to/mercurius.yaml --session <session_id> --wait
```

When the round completes, `collect_round` returns the review, `record_round_notes` records any commentary and decisions, and `close_session` writes the session synopsis.

## License

Apache 2.0. See [`LICENSE`](LICENSE).
