---
title: quorums
state: pending
created: 2026-08-18
tags: [epic, spike]
---

Explore running several independent review passes on one snapshot to catch issues a single reader misses. Reviewers could share a brief or concentrate on different aspects of the design.

The design agent proposes how many passes would help, what each should examine and why. The agent and operator discuss the proposal and settle on an approach together. Mercurius would run and record the agreed passes.

## background

In practice, another reader often turns up something new. A problem that only one reader spots can be the reason the extra pass was worthwhile. The [panel sketch][panel] keeps each review separate. Today each round resolves one reviewer and takes a fresh snapshot. Two rounds can review different drafts.

## what to try

On the same draft, compare three general reviews with one general review and two focused passes. For a change to how rounds run, one reader might trace what survives a crash and another what a caller can learn from each error. Give every reader the whole draft and keep the other reviews out of sight.

Which additional findings changed the design? How much repeated material did the caller have to read to find them?

Two passes can both return a finding called `C-1`, even with the same reviewer and model. How would the caller record a decision about just one of them?

[panel]: ../review-round-modes.md#panel-mode
