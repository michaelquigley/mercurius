# stage the round log after validation

A reviewer returns one concern and one question in a round limited to one finding. Each fits its own array. Together they exceed the round's limit. The caller should get `reviewer_failed` with the counts even if the runner cannot write a markdown log.

Today the runner stages `_round.md.pending` as soon as the response passes JSON Schema. A failed write can hide the reviewer's error behind `internal_error`. An interruption can also leave a formatted review on disk before anyone knows whether the findings are valid. The final log already waits for validation.

## decision

Finish every review check before touching the pending log. On rejection, keep the existing failure details and try to save the original response in `_raw.txt`. On success, take the verdict from the checked review and render the markdown from the same original bytes, preserving key order. A log write failure for a valid review remains an internal error.

Keep staging so the final log only appears after the machine review is on disk. A reader can continue to rely on the completed state as the signal that both files are available.

## Deferred (and why)

An interruption can still leave part of a validated log on disk. Readers ignore the pending file. Cleaning up interrupted rounds or making publication across files atomic would change recovery behavior without improving the validation guarantee.
