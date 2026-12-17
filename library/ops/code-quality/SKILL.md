---
name: code-quality
description: Audit changed code against project standards for complexity, coverage and test integrity.
---

# Code quality audit

Fix the base and candidate revisions. Identify the project's standards, changed functions and tests that exercise them. Read the [rule families](vendor/skills/code-quality/SKILL.md) as diagnostic examples. Use project thresholds for decisions.

Check first for weakened assertions, skipped tests, changes to the baseline and exposed private data. Compare complexity and [coverage of changed code](vendor/skills/code-quality/references/checks.md) with the evidence from the same revision. Flag stale or unavailable coverage and distinguish pre-existing debt from new findings.

For each finding, cite the location, affected behavior and a check that would verify the correction. Name any tests that did not run. This is an advisory guide. No quality runner, hook, adapter or external classifier is installed or invoked.
