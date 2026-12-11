---
name: engineering-sketchnote
description: "Creates hand-drawn technical diagrams, architecture sheets, and visual explainers in the owner's ink-and-watercolor engineering sketchnote style without cloning reference layouts."
---

# Engineering Sketchnote Style

Applies the owner's signature hand-drawn technical illustration language (warm graph/sketchbook paper, fineliner ink boxes, soft marker/watercolor domain coding, hand-sketched icons, crisp Russian typography, and honest engineering scope notes) to image prompts, generated diagrams, and companion HTML pages.

## Core Rule: Transfer Style, Never Clone Layout

Reference images define **material language** (paper, ink weight, marker washes, iconography, typography, calm daylight tone). They do **not** define the box grid.

- **Always build the layout from the subject's own structure** (state machine, before/after migration, layered stack, dependency graph, causal loop, or lifecycle).
- **Never copy a reference's exact panel count, hero metaphor, or decorative frame 1-to-1** (for example, do not force a Blackbox/Prism/Whitebox row or watercolor skyline onto a workflow diagram that does not call for it).
- When passing a reference image to an image generator, explicitly instruct: *"Match ONLY the drawing medium, paper texture, ink linework, and watercolor/marker palette of the reference. Invent a fresh layout tailored to the blocks below."*

## Choose One of 3 Sub-Modes Before Prompting

Load [references/style-dna.md](references/style-dna.md) before writing any image prompt or companion HTML theme. Pick the sub-mode that matches the task:

1. **`grid-blueprint` (Default for architecture, state machines, boundaries, migrations)**
   - Faint cream engineering graph paper (`#F7F3E8`), hand-drawn black fineliner rectangles, soft pastel highlighter bands (sky blue, mint green, warm amber, soft lavender, pale coral), solid vs dashed arrow semantics, honest scope footnote at bottom.
   - Sample refs in `references/samples/`: `01`, `05`, `06`, `07`.
2. **`concept-whiteboard` (System overviews, task graphs, lifecycles, comparisons)**
   - Warm rag sketchbook paper (`#F6F1E4`), hand-drawn rounded boxes, custom miniature technical icons (git branches, grids, robots, checklists), watercolor fill accents per subsystem.
   - Sample refs in `references/samples/`: `02`, `03`, `04`.
3. **`editorial-poster` (Flagship explainers, manifesto sheets, learning guides)**
   - Richer hand-drawn watercolor vignette or central editorial scene integrated with structured blocks. Use only when the user asks for a poster/cover/manifesto, not for everyday architecture schematics.
   - Sample refs in `references/samples/`: `00`, `08`.

## Workflow

1. **Map real facts first.** Pull every label, limit, status, and arrow from verified source code or user-provided facts. Mark unimplemented or observe-only parts explicitly (like the `05`/`07` reference footers: *"Это карта исходников, не факт включения"*).
2. **De-slop the copy.** Short Russian phrases, concrete nouns and verbs, zero marketing filler, zero invented numbers.
3. **Design a custom layout** for this specific topic (2–4 visual zones max so text stays large and legible).
4. **Read [references/style-dna.md](references/style-dna.md)** for exact hex palette, typography cues, prompt phrasing (Nano Banana vs GPT Image), and the Reject Checklist.
5. **Inspect the generated image** pixel-by-pixel for Cyrillic spelling, factual accuracy, and layout originality before delivering. If a localized edit degrades surrounding letters, keep the cleanest pass and report any tiny glyph flaw honestly.

## Reference Library

All 9 curated owner style references live in `references/samples/`:
- `00-mind-glass-illuminated-poster.jpg` (`editorial-poster`)
- `01-experience-to-thought-grid-sketch.jpg` (`grid-blueprint`)
- `02-beads-task-graph-sheet.jpg` (`concept-whiteboard`)
- `03-colony-architecture-overview.jpg` (`concept-whiteboard`)
- `04-agent-harness-full-cycle.jpg` (`concept-whiteboard`)
- `05-colony-runtime-rust-migration.jpg` (`grid-blueprint`)
- `06-dynamic-swe-trackwave-summary.jpg` (`grid-blueprint`)
- `07-trackwave-swe-real-boundaries.jpg` (`grid-blueprint`)
- `08-go-mentor-illustrated-poster.jpg` (`editorial-poster`)
