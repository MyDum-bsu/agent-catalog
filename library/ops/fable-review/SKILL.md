---
name: fable-review
description: Use an adversarial check to find where a delivery claim exceeds the observed evidence.
---

# Fable review

Freeze the requested outcome, constraints and completion condition. Identify the most consequential claim and a plausible situation in which the supplied proof would pass while that claim fails.

Use the [review method](vendor/SKILL.md) for the current stage. Compare each claim with a concrete observation at the relevant revision. For a handoff or benchmark, check the [comparison criteria](vendor/references/delegated-evidence.md), including failed attempts, input differences and missing receipts.

Report what was observed, what remains inferred and the smallest check that could change the verdict. Choose pass, revise or block and give the decisive reason. Review alone authorizes no repair or publication.
