# Mercurius

Workflow broker for design-agent review loops. Mercurius runs as a local MCP server, snapshots design artifacts, dispatches them to a configured reviewer, validates structured review output, and writes durable round logs.

## project context

See `docs/current/` for documentation that describes the current implementation. Start with `docs/current/README.md` for the current docs index and `docs/current/user-guide.md` for real-world usage.

See `docs/future/` for the roadmap, deferred designs, speculative changes, and notes about behavior that is not implemented yet. Do not document future behavior in `docs/current/` until the code exists and tests cover the behavior.

M1-M4 established the Go scaffold, reviewer interface, structured review schema, Codex subprocess reviewer, broker/session orchestration, prompt assembly, snapshotting, log writing, dummy reviewer test support, configuration loading, MCP stdio tool surface, background review rounds, CLI monitoring, review context, and advisory notes. The model was later simplified to single-shot rounds grouped under a lightweight session container; decisions log carry-forward, the convergence signal, the per-session budget, and the close_session verdict were removed in that pass. Sessions then moved onto disk: the server holds no session state between tool calls, reads `mercurius.yaml` and the user-level config per call rather than at startup, and records each round's inputs, state, and outcome as machine files in the round directory; one round runs at a time per log destination under a kernel lock. Each round runs in its own detached runner process (`mercurius run-round`), which outlives the server, holds the lock, and takes its reviewer down with it when it dies. The reviewer is set once per installation in the user-level config (`~/.config/mercurius/config.yaml`); a project overrides it only through `reviewer_override`, and a plain `reviewer` block in `mercurius.yaml` is an error. Project data is then bound through `dd` throughout: machine files are read strictly, tool arguments are checked against hand-written input schemas and bound strictly, and an unknown key in either config file is an error. Tool results and descriptions then stopped directing the calling agent: Mercurius reports what happened and records the commentary and decisions it is given, and how findings are presented, when to pause, and whether to run another round belong to the calling agent and its operator.

## public repository

This repository is public. Michael's constellation is private, and so are the `terminus-canon` qualities and the review prompts Terminus builds from them. Naming a quality, a finding id, or a review run here is fine, and so is saying what the code does about one.

## tech stack

- **language**: Go 1.26+
- **CLI**: github.com/spf13/cobra
- **binding**: github.com/michaelquigley/df/dd, for all project data: config, the on-disk session and round files, the MCP tool payloads, and the review-output parse
- **logging**: github.com/michaelquigley/df/dl
- **MCP**: github.com/modelcontextprotocol/go-sdk/mcp
- **schema validation**: github.com/santhosh-tekuri/jsonschema/v6
- **build/test**: the `Makefile`; see build and checks below

## package structure

- `cmd/mercurius/` - binary entrypoint
- `internal/broker/` - the six session operations as functions over the session directory; holds no state between calls
- `internal/bootstrap/` - the embedded starter templates for the project and user-level config files
- `internal/config/` - resolution of the project `mercurius.yaml` and the user-level config, path resolution, and validation
- `internal/mcpserver/` - MCP server construction, the `dd` binding adapter and the hand-written tool input schemas, tool registration, and error mapping
- `internal/prompt/` - standard review prompt assembly
- `internal/reviewer/` - Reviewer interface, shared request/response types, and the subprocess helper the reviewers share
- `internal/reviewer/claude/` - Claude Code subprocess reviewer implementation
- `internal/reviewer/codex/` - Codex subprocess reviewer implementation
- `internal/reviewer/dummy/` - in-process reviewer for tests
- `internal/reviewer/jsonout/` - JSON-object extraction shared by the reviewers
- `internal/reviewer/pi/` - pi subprocess reviewer implementation
- `internal/roundlog/` - markdown round log, notes, and session synopsis writers
- `internal/runlock/` - the project-wide runner lock (`flock(2)` on `runner.lock`) and its note
- `internal/runner/` - round execution from a round directory, the `Launcher` seam, the process launcher (production) and in-process launcher (tests), and reviewer construction
- `internal/store/` - on-disk session and round file shapes, atomic writes, paths, and the session id check
- `internal/schema/` - structured review output JSON Schema and validation
- `docs/current/` - complete documentation for the behavior implemented today
- `docs/future/` - the roadmap, one directory per item, beside standalone deferred designs and follow-up notes
- `docs/journal/` - dated project memory: the reasons behind decisions that the code and the docs do not show
- `README.md` - user-facing overview

## build and checks

- `make test` is the gate: `go test ./... -count=1`, then `go vet ./...`. CI runs the same target. Run it before handing work back.
- Live reviewer tests sit behind the `integration` build tag and are not part of the gate; the reviewer READMEs say how to run them. `make test` does not compile them, so run `go vet -tags integration ./...` after changing a reviewer or a type the reviewers share.
- `make` is `go install ./...`, and `make clean` removes every file in `GOBIN`. Both assume a `GOBIN` that belongs to this project alone; check it before running either. `go build ./...` is enough to know the tree compiles.
- The Mercurius tools in an agent's harness run the build that harness was given, not the working tree, so calling them does not test a change. To try one, run the built binary against a temporary project outside the repository; a `dummy` reviewer through `reviewer_override` runs a round without a real review. `mercurius version` says which build a shell has.
- `make push` stages the installed binary for delivery by hand, and CI builds reach hosts through `push feed`; see Installing CI Builds with Push in `docs/current/operations.md`. Delivery, release versions, and tags are Michael's.

## documentation rules

1. `docs/current/` is the source of truth for current behavior. Keep it accurate when changing user-facing tools, config, schema, session behavior, reviewer behavior, logs, or monitor output.

2. `docs/future/` is for planned or possible changes only. Future docs must clearly avoid implying that the behavior exists today.

3. When a future feature is implemented, re-synthesize the relevant `docs/future/` material into the `docs/current/` documentation as part of the implementation. Prefer a holistic merge that updates the current user guide, architecture, config, tool, and operations docs as appropriate; directly moving a future doc is only right when it already matches the current-doc structure and voice. Of the standalone documents in `docs/future/`, leave only what is still deferred.

4. Keep `README.md` concise. It should orient users and link to `docs/current/` and specific high-value guides rather than duplicating full reference material.

5. Record user-visible changes in `CHANGELOG.md` under `## Unreleased`, as prose entries led by `FEATURE:`, `CHANGE:`, or `FIX:` and written for someone using Mercurius. A change that breaks a client or needs a migration opens with a bold sentence saying so.

6. A hazard the design leaves open on purpose is listed under Residuals in `docs/current/operations.md`.

7. `docs/README.md` lists the documents in `docs/current/` and the standalone documents in `docs/future/`, and this file's project context and package structure describe the project as built. Update them in the change that makes them stale.

## project rules

1. in Go code, all comments start with a lowercase letter, unless the first word refers to a Go type that starts with an uppercase letter.

2. all outputs logged or otherwise emitted to a user prefer lowercase, unless they reference a type that requires uppercase letters. dynamic data in outputs appears between single quotes, like "the session 's_xK3p9q' was closed".

3. Go files are named like `dashManager.go`, not `dash_manager.go`. unit tests are named `dashManager_test.go`.

4. never use emoji in code, comments, or output.

5. clean up build artifacts, binaries, and test executables created during development or testing. do not leave compiled binaries in the repository.

6. use mermaid diagrams in markdown documents instead of ASCII art.

7. a struct carries a `dd` tag only where `dd`'s default would be wrong: `+required` on a tool argument that must be present, `+extra` on a config struct's catch-all, `+omitempty` where a zero value would state something false or read as a setting, `+nullable` on a field that is only ever bound and may arrive as null, `+opaque` on a raw value carried through untouched, or a name override. nothing that is written out carries `+nullable`. `dd` converts CamelCase fields to `snake_case` keys automatically, and project-owned structs carry no `json` tags.

## roadmap

The roadmap lives in `docs/future/`, one directory per item, in the [Ranger v2](https://github.com/michaelquigley/ranger/blob/main/docs/current/v2-convention.md) convention. Michael sets the priorities: never edit `docs/future/.ranger/order.yaml`. Standalone documents sit beside the items. From an item, name one in a code span or a reference-style link, because Ranger reads an inline link to one as a missing item.
