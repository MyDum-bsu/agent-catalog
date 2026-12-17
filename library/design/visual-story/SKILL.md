---
name: visual-story
description: Plan animated slide decks, live keynotes and interactive visual narratives. Check local deck files on the worker.
---

# Visual Story

Start with the audience, the decision they face and the evidence for it. Choose a slide deck for a sequenced argument, a keynote for a speaker-led talk or a scroll story for self-paced reading.

Write one claim per scene. Read the headlines in sequence to check the argument, then decide what changes on screen to make each transition clear. Make the final frame readable without motion. Check narrow screens, keyboard navigation and the static fallback.

## Offline deck check

On the worker, set `source` to the [pinned repository](catalog.json) root. Prepare the package if needed, then read the format guide. For a keynote use `references/keynote.md`. Consult `references/qa.md` for visual checks.

```sh
catalog prepare visual-story --source-dir "$source"
catalog show visual-story --resource references/deck.md
catalog run visual-story lint -- --mode deck ./deck
```

Require exit 0, `PASS`, a positive file count and `mode=deck`. An empty directory can exit successfully with a warning. Inspect the rendered slides separately for overlaps, contrast and pacing. Only lint is enabled. Deployment, uploads and plugin installation are disabled.

## Credit

[Visual Story](https://github.com/smixs/visual-story/tree/963accd6eb37888e54adfbe8ea211a4c0ed80565) © 2025–2026 [Serge Shima](https://sergeshima.com), [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/). This catalog provides a separate local guide. The pinned source is unchanged. Retain credit and identify adaptations when reusing the material.
