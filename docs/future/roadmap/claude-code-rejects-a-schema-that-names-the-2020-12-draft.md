---
title: claude code rejects a schema that names the 2020-12 draft
state: horizon
created: 2026-11-24
tags: [defect]
source: narratus stage 3; narratus docs/journal/2026-11-24.md
---

Remove the `$schema` line from `internal/schema/reviewOutputSchema.json`, or strip it before the schema is handed to `claude --json-schema`, and add a test that keeps it out.

## why

Claude Code 2.1.326 refuses a schema whose `$schema` is `https://json-schema.org/draft/2020-12/schema`. Run as `claude -p --json-schema`, it exits with `--json-schema is not a valid JSON Schema: no schema with key or ref "https://json-schema.org/draft/2020-12/schema"`. The same schema without that line is accepted. Seen first in narratus, whose Claude narrator failed at once, and then reproduced on its own with a one-property schema, on 2026-11-24.

A round run with the `claude` reviewer is expected to fail at launch. That was not run to confirm: the installation reviews with Codex, which accepts the line, and that is why nothing has failed.
