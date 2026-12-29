---
stages:
  - adapt-claude-schema
mercurius: ready_to_build s_zlac80RED0gF
---

# Claude Code schema compatibility

The runner prepares `ReviewRequest.Schema` with `schema.ReviewOutputSchemaWithMaxFindings`. The prompt includes a separately rendered copy. Both already carry the right constraints. The Claude reviewer can adapt the argument locally without changing the runner, prompt, schema generator, other reviewers or configuration. No migration is needed.

## stage 1

Check the actual argument received by a fake Claude executable, make the change in the Claude adapter and document the difference. As a separate check, exercise the installed CLI with credentials disabled. Getting past schema parsing is enough to confirm the original failure is gone. A successful model review would require authentication.
