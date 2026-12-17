---
name: blast-radius
description: Analyze the blast radius of a change across callers, data formats and deployment boundaries.
---

# Change impact analysis

Identify the behavior the change relies on. Express it as a claim that a real caller could disprove. Follow the value across boundaries missed by a symbol search, such as a serialized field, cached record, background job or older client.

Use the [evidence scale](vendor/skills/engineering/blast-radius/SKILL.md) to distinguish an inspected source line from a reproduced outcome. Choose the smallest check that exercises the actual dependency and compare the same input at both revisions.

Report each affected consumer, the failure trigger and impact, the evidence that clears a risk and any claim still unproven. Use only authorized checkouts and test surfaces. This guide supplies no runner or deployment capability.
