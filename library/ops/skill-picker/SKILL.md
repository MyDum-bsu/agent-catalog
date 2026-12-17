---
name: skill-picker
description: Select relevant skills for a task by checking project dependencies, coverage and risk.
---

# Skill selection

Before starting a task, identify the affected [project layers](vendor/skill-picker/references/layers.md) from the manifests, lockfiles and project rules. Note which installed versions or external contracts could invalidate a suggestion.

Search for the intent in the local catalog. Read promising guides in full and check their audience, version assumptions, runtime needs and permission boundaries. Use the [selection criteria](vendor/skill-picker/SKILL.md) to distinguish a maintained guide for users from instructions for contributors.

Return a short list pairing each risk with a relevant skill or a gap. Explain which guide to read first and why. Selection leaves installations, project files and agent registrations untouched.
