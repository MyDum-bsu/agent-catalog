---
name: design-router
description: Find PDF, chart, and palette standards.
---

# Design router

For a report, monograph, slide deck, or chart, start with the intended format and audience.

1. Run `catalog search "<intent>" --cluster design --limit 3`. Use `catalog list design` to compare presets and assets.
2. Read the matching guide in full with `catalog show <id>`. For a preset, open its paired palette by cluster-relative path, for example `catalog show design/palettes/swiss.yaml`.
3. For PDF, HTML, or SVG output, read `catalog show design/pdf-craft-checklist.md` and check the rendered result. Verify embedded fonts, offline math, label spacing, and figures against the source data.
