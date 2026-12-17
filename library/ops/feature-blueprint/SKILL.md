---
name: feature-blueprint
description: Turn a feature idea into a spec and implementation plan with explicit failure cases.
---

# Feature blueprint

Start with the user's goal and a concrete measure of success. Record how the task works today. Separate confirmed requirements, assumptions and non-goals so the implementer can see which choices remain open.

1. Use the [design questions](vendor/feature-blueprint/SKILL.md) to compare viable options at the expected scale. Describe the cost or failure that would justify a more complex option.
2. Trace one ordinary request and one failure through the system. For each state, record what the user sees, what persists and what happens after a retry. The [checklists](vendor/feature-blueprint/references/checklists.md) distinguish interface and background work.
3. Use the relevant sections of the [specification template](vendor/feature-blueprint/references/document-template.md). Give each implementation step a boundary, an observable test and a recovery path.

Close with the decisions that still change scope or risk. This package supplies planning material only.
