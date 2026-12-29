---
title: omit the draft declaration from the Claude schema argument
status: built
terminus: clean 1b466efaafd9
---

## stage 1

1. Reuse the fake executable in `internal/reviewer/claude/claudeReviewer_test.go`. Call `Review` with `schema.ReviewOutputSchemaWithMaxFindings(2)`. Check that the original declares the draft and both arrays have `maxItems` of 2. Compare the captured `--json-schema` argument as JSON with that schema minus only its top-level `$schema`. Verify that the request bytes are unchanged. Confirm the regression fails on the original code. Keep the existing coverage for an input without the declaration.
2. In `internal/reviewer/claude/claudeReviewer.go`, prepare the argument before launching the process. Read the top-level object into a fresh `map[string]json.RawMessage`. If `$schema` is absent, pass the original bytes through. Give the existing no-declaration fixture some spacing that a re-encode would change and check the exact argument. Otherwise remove `$schema` and marshal the remaining members. This edits a schema document while preserving its nested values. Avoid reconstructing the schema from defaults or manipulating JSON as text. Leave the caller's bytes intact.
3. If the supplied schema cannot be read as an object or encoded, return a descriptive error before launching Claude. Cover malformed input and JSON `null` with a test that detects a process launch. Keep the existing checks for an empty schema, the prompt on stdin, other flags, process handling and response parsing.
4. Document the argument in the Claude section of `docs/current/architecture.md` and add an Unreleased fix in `CHANGELOG.md`. Run the Claude package tests, `make test` and `go vet -tags integration ./...`. The automated regression must run without Claude Code or credentials.
