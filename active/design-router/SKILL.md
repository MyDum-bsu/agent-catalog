---
name: design-router
description: Document, PDF, chart, and color-palette standards stored in agent-catalog. Use when designing, typesetting, or reviewing an A4 PDF report, monograph, technical explainer, or SVG chart.
---

# Design Router

Load only the preset and palette needed for the current document.

1. Inspect available presets, palettes, and assets:
   ```bash
   catalog list design
   ```
2. Resolve the catalog root with `catalog path`, then open the single matching preset under `library/design/presets/` and its paired palette under `library/design/palettes/`.
3. Before delivering final PDF, HTML, or SVG output, read `library/design/pdf-craft-checklist.md` and check every item (static TTF fonts with zero Type 3 fallbacks, offline math rendering, no overlapping elements, and one source data file for all reported numbers).
