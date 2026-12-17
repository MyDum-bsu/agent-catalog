---
name: sparring
description: Seek an independent second opinion on an architectural decision and test the disputed assumptions.
---

# Cross-family sparring

Write down the decision, constraints and the evidence that would change it. For a cross-family second opinion, give an authorized independent reviewer the same facts without your preferred conclusion. Ask for the strongest alternative and a case that would defeat the proposal.

Use the [sparring protocol](vendor/sparring/SKILL.md) to compare claims against evidence. Follow up only on disagreements that could change the decision. Summarize what changed, which objections were resolved and what remains uncertain. Identify a missing independent opinion explicitly.

## Runtime boundary

This package contains review prose only. The upstream `sparctl` runtime, provider drivers and session management are separate and disabled here. Reading this guide never starts a model, opens a terminal or sends project data.
