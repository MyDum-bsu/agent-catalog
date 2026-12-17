---
name: skill-conductor
description: Design and evaluate reusable skills with positive and negative trigger cases, grading rubrics and offline review.
---

# Build and evaluate a skill

Collect a few real requests the skill should handle and nearby requests it should leave alone. Define the observable result, missing inputs, permitted actions and a baseline before editing. Use the [design patterns](vendor/skills/skill-conductor/references/patterns.md) and [authoring checklist](vendor/skills/skill-conductor/SKILL.md) to keep the description focused on discovery and the body focused on decisions.

## Validate the guide

1. Check its name, description, resource links and entry path. Read every included file before packaging. Check the target catalog's schema separately. The upstream structural checks cannot establish catalog compatibility.
2. Hold out both positive and negative cases. Compare like-for-like outcomes and distinguish a missed trigger from an incorrect result after activation. Keep failed or incomplete runs visible.
3. Use the [evaluation formats](vendor/skills/skill-conductor/references/schemas.md) to record assertions, measurements and rationale. The [rubrics](INDEX.md) describe grading, blind comparison and analysis. They do not start agents.
4. Revise the smallest instruction that explains a failure. Recheck the original example, the held-out cases and nearby tasks. List remaining gaps before recommending adoption.

## Optional local checks

**Run benchmarks only on explicit request.** Agree on the inputs, budget, environment and outputs first. No live model client, provider loop, installation or deployment is enabled. The catalog serves this material as text and never executes its resources.

For an authorized offline check, use a clean disposable copy of `vendor/skills/skill-conductor/` with Python 3.10 or later and PyYAML already installed. The viewer smoke test also uses Node.js with no extra packages. Use only reviewed, public fixtures without links, secrets or transcripts. Keep outputs outside the skill. The local smoke tests create temporary examples and an archive.

```sh
python3 scripts/test_smoke.py
python3 eval-viewer/generate_review.py runs --static review.html
```

The second command requires an existing `runs/` workspace with one `outputs/` directory per run. To compare trigger behavior, use at least two distinct positive and two distinct negative examples so both splits contain both classes. The viewer embeds the selected text in a new local HTML file. Use the download button to keep feedback before closing the tab. Review every file in a proposed archive before sharing it. This package cannot publish or install it.
