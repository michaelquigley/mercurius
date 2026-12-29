---
title: implementation divergence review
state: pending
created: 2026-08-18
tags: [feature, spike]
---

Compare an implementation with its plan and the intent in its design. Surface a departure while there is still time to change the code or correct the plan.

## background

The [fidelity gate sketch][gate] gives an example. A plan said to attach a tunnel once at startup. It nearly left out why doing that work on each connection would bring back a delay and a teardown bug. A review can ask both whether the change honored that constraint and whether the plan explained it well enough.

A useful first trial would take one stage and its diff. Which departures were deliberate, which exposed a gap in the plan, and what did the comparison catch that an ordinary code review missed? Whether this needs its own Mercurius mode is open.

[gate]: ../fidelity-gate.md
