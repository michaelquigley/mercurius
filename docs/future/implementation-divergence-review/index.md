---
title: implementation divergence review
state: pending
created: 2026-08-18
tags: [feature, spike]
---

Explore an optional second opinion on whether an implementation fulfills its design and plan. Let a design agent ask a fresh reviewer, possibly using a different model, to examine the change and return a short account of material departures with evidence. The caller should be able to request the review without loading the whole diff into its own context.

## background

The [fidelity gate sketch][gate] gives an example. A plan said to attach a tunnel once at startup. It nearly left out why doing that work on each connection would bring back a delay and a teardown bug. A review can ask both whether the change honored that constraint and whether the plan explained it well enough.

## what to try

Take one stage and its diff. What does an independent reader catch that the people and agents involved in the work missed?

One promising first pass would give the reviewer the design, plan and stage as handed off, withholding decisions made during implementation. Compare the findings with those decisions afterward. Did the fresh read uncover a missed constraint, or mostly rediscover changes everyone had agreed to? Try supplying the decisions up front as well before choosing a default.

[gate]: ../fidelity-gate.md
