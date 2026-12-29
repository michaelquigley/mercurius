---
title: claude code rejects a schema that names the 2020-12 draft
state: evaluating
since: 2026-12-29
created: 2026-11-24
tags: [defect]
source: narratus stage 3; narratus docs/journal/2026-11-24.md
---

Keep the draft declaration out of the schema passed to `claude --json-schema`. Test the Claude arguments with the actual review schema, including the finding limits.

## why

Claude Code 2.1.326 refuses a schema whose `$schema` is `https://json-schema.org/draft/2020-12/schema`. Run as `claude -p --json-schema`, it exits with `--json-schema is not a valid JSON Schema: no schema with key or ref "https://json-schema.org/draft/2020-12/schema"`. The same schema without that line is accepted. Seen first in narratus, whose Claude narrator failed at once, and then reproduced on its own with a one-property schema, on 2026-11-24.

Confirmed through Mercurius on 2026-12-28 with Claude Code 2.1.358. The round starts, then `collect_round` returns `reviewer_failed` with exit status 1. The schema error is in `_raw.txt`. In a separate check, removing only `$schema` from the review schema with the default finding limits got past argument validation. Neither check called a model.

## evaluation

On 2026-12-29, the original build reproduced the schema rejection through MCP with Claude Code 2.1.358. With the change confined to the Claude adapter, the CLI passed argument validation and reached the expected login check with credentials disabled. The captured argument matched the round schema with only its top-level `$schema` removed, both at the default finding limit of 6 and at a limit of 2. The prompt retained the declaration. No model was called.
