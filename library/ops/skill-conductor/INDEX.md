# Skill Conductor

- [Catalog guide](SKILL.md)
- [Catalog metadata](catalog.json)

## Origin and reference material

- [MIT license and attribution](vendor/LICENSE)
- [Design and validation excerpts](vendor/skills/skill-conductor/SKILL.md)
- [Workflow patterns](vendor/skills/skill-conductor/references/patterns.md)
- [Evaluation records](vendor/skills/skill-conductor/references/schemas.md)
- [Procedure design excerpts](vendor/skills/skill-conductor/references/sop-practices.md)

## Rubrics

- [Grade an artifact against assertions](vendor/skills/skill-conductor/agents/grader.md)
- [Compare anonymized outputs](vendor/skills/skill-conductor/agents/comparator.md)
- [Analyze the causes of differences](vendor/skills/skill-conductor/agents/analyzer.md)

## Offline review

- [Local query set editor](vendor/skills/skill-conductor/assets/eval_review.html)
- [Static review generator for text examples](vendor/skills/skill-conductor/eval-viewer/generate_review.py)
- [Standalone review template](vendor/skills/skill-conductor/eval-viewer/viewer.html)

## Source files for local checks

- [Summarize existing measurements](vendor/skills/skill-conductor/scripts/aggregate_benchmark.py)
- [Evaluate structure and metadata](vendor/skills/skill-conductor/scripts/eval_skill.py)
- [Render a saved evaluation as HTML](vendor/skills/skill-conductor/scripts/generate_report.py)
- [Classify activation errors from recorded results](vendor/skills/skill-conductor/scripts/improve_description.py)
- [Create a draft in a new directory](vendor/skills/skill-conductor/scripts/init_skill.py)
- [Create a local archive from a reviewed copy](vendor/skills/skill-conductor/scripts/package_skill.py)
- [Check a skill header](vendor/skills/skill-conductor/scripts/quick_validate.py)
- [Score previously recorded trigger observations](vendor/skills/skill-conductor/scripts/run_eval.py)
- [Make a stratified holdout split](vendor/skills/skill-conductor/scripts/run_loop.py)
- [Run the nine offline smoke tests](vendor/skills/skill-conductor/scripts/test_smoke.py)
- [Read a skill description](vendor/skills/skill-conductor/scripts/utils.py)
