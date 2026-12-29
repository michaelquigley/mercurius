# pass the review schema to Claude Code

Claude Code can reject the review before a model reads the prompt. Its `--json-schema` parser rejects the declaration that selects JSON Schema draft 2020-12. With that one field removed, the same review schema passes argument validation.

## decision

Omit the top-level `$schema` only when the Claude reviewer prepares its `--json-schema` argument. Start with the schema supplied for this round. Preserve every other member, including `$id`, the required fields and the limits on concerns and questions. Leave a schema that lacks the declaration alone.

Keep the draft declaration in the canonical schema and in the prompt. The runner still validates the returned review against the canonical schema and checks the combined finding limit. Claude's own schema enforcement stays on. Only its argument parser needs this accommodation.

## Deferred (and why)

Version detection and translation between schema drafts would add maintenance for a single rejected declaration. The current schema passes the CLI check without it. If a future schema relies on a draft-specific keyword, check its meaning in Claude Code before adopting it. The broker remains responsible for deciding which reviews it accepts.
