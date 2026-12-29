---
title: validate the whole review before staging the round log
status: built
terminus: not_clean d249a9d56d24
---

## stage 1

1. In `internal/broker/broker_test.go`, use `newBlockingReviewer` with `reviewOutputWithRefs()` and `max_findings: 1`. After `waitStarted`, create a directory at `_round.md.pending` in the round directory, then release the reviewer. This blocks just that file write regardless of permissions. Register cleanup to release the reviewer even on test failure.
2. Wait for the outcome and collect through the broker. Expect `reviewer_failed` for exceeding the limit, with two findings and the original response in `_raw.txt`. Check that the directory is untouched and neither `_review.json` nor `_round.md` appeared. Confirm the test first fails with `internal_error` on the old runner.
3. In `internal/runner/runner.go`, call `schema.ValidateReviewOutput` in place of `schema.ReviewVerdict`. Preserve the strict decode, binding, ID and consistency checks, limit check and their error paths. Move the whole staging block, including deferred cleanup, below `ValidateFindingLimit`. Pass `output.Verdict` and the original `resp.Raw` to `roundlog.WriteInitial`. Keep the order of staging, writing `_review.json`, renaming the log and marking the round completed.
4. In `internal/schema/reviewOutput.go`, remove the unused `ReviewVerdict` and fold the private schema check into `ValidateReviewOutput`. Preserve its errors and avoid a second strict decode.
5. Extend the broker lifecycle test to check that the log frontmatter gives the fixture's verdict, `needs_changes`. Keep its checks for original key order and collection from disk.
6. Update the runner sequence in `docs/current/architecture.md` and add an Unreleased fix to `CHANGELOG.md` for the error callers see. Run the regression and `make test`.

## verification

With the pending log blocked, the old runner returned `internal_error` while writing the log. The same test now gets `reviewer_failed`, both findings counted and the original response saved. The limit and lifecycle tests passed 20 times under `-race`. `make test` and `go vet -tags integration ./...` passed. The 2026-12-29 journal records the three vetoes for this stage.
