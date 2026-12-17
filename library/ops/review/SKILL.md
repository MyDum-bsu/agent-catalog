---
name: review
description: Review a pinned change independently for behavior, regressions, tests and project standards.
---

# Parallel blind code review

Pin the base, merge base and head. Share the same diff, commit list and requirements with both reviewers through the project's approved review process. Keep their first reports independent.

- The [behavior reviewer](vendor/skills/engineering/review/references/behavior.md) traces the contract through callers, compares old and new behavior and checks failure paths.
- The [tests and standards reviewer](vendor/skills/engineering/review/references/tests-and-standards.md) checks that a realistic fault would fail the tests and identifies relevant project rules.

Follow the [report format](vendor/skills/engineering/review/SKILL.md). Preserve each distinct failure, its trigger, evidence and impact. Separate tested outcomes from inferences and record gaps in coverage. If an independent pass is missing, say so. This guide provides no agent runtime, approvals or merge authority.
