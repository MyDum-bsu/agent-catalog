---
name: acceptance
description: Run a risk-based acceptance pass on a frozen candidate with independent review lanes, live proof and evidence.
---

# Acceptance runbook

Choose the level by risk, then follow the [runbook](vendor/skills/acceptance/SKILL.md). Freeze a candidate revision before checks begin and keep the author separate from every verifier.

- Write the [spec card](vendor/skills/acceptance/references/spec-card.md) with a finish line, failure table and platform facts.
- Record the gate, live surfaces and machine limits in the [station card](vendor/skills/acceptance/references/station-card.md).
- Hand each role its [brief](vendor/skills/acceptance/references/briefs.md): executor, reviewers, blind QA and repair.
- Run the pending checks and mutants with the [verification techniques](vendor/skills/acceptance/references/techniques.md).
- Record lane results and the evidence-backed [verdict and done table](vendor/skills/acceptance/references/verdict-and-done.md).

Only PASS evidence from the current candidate belongs in the done table; name unverified items. This is read-only guidance and provides no agent runtime, approvals, live access or release authority.
