# Engineering Sketchnote — Style DNA & Reject Checklist

## 1. Style DNA (Four Pillars)

1. **Core look:** A hand-drawn senior engineer's technical poster sketched in black fineliner ink and soft pastel watercolor/highlighter washes on warm cream graph or sketchbook paper — tactile, calm, daylight-lit, dense with honest mechanics, zero corporate SaaS gloss.
2. **Material language:**
   - Warm off-white / cream paper tooth (`#F7F3E8` for graph paper, `#F5EFE0` for rag sketchbook paper) with either a faint 4–6 mm drafting grid (`#E4DCCB`) or subtle paper grain.
   - Crisp hand-drawn sepia-black fineliner outlines (`#231F1B`) with slight human organic imperfection (never razor-sterile corporate vector curves, never messy illegible scribble).
   - Translucent watercolor or chisel-tip highlighter marker washes used strictly for **semantic grouping**, not random decoration.
   - Hand-sketched miniature technical glyphs (git worktree fork, lock, clock, terminal window, database cylinder, checklist boxes, solid vs dashed flow arrows).
3. **Structural rule:**
   - **Content dictates layout.** Never clone a previous poster's grid.
   - Use **arrow semantics consistently** and state them when helpful (e.g., solid ink arrow = direct call / mandatory transition; dashed colored arrow = conditional branch / child workflow / async fallback).
   - Include a quiet, brutally honest footer line stating what the diagram is grounded in (e.g., commit hash, source-code map vs live-run measurement, plan vs implemented).
4. **Color direction (Semantic Marker Palette):**
   - Paper ground: `#F7F3E8` (graph) / `#F5EFE0` (sketchbook)
   - Ink & primary text: `#231F1B`, secondary pencil note `#5B5247`
   - **Sky / Slate Blue wash `#DCEBF3` (accent `#2E668D`):** Core orchestration, runtime, primary control plane
   - **Sage / Mint Green wash `#DFF0E1` (accent `#3A7A4C`):** Verified execution, passing gates, receipts, target outcomes
   - **Warm Amber / Highlighter Yellow wash `#F8E9C1` (accent `#B3741E`):** Human approvals, wait states, mutable plans, warnings
   - **Soft Lavender wash `#EAE2F5` (accent `#6B4E9B`):** Child workflows, isolated sandboxes, evaluation sub-loops
   - **Muted Coral / Brick wash `#F6DFDA` (accent `#B04438`):** Legacy/before state, rejections, hard blocks, migration delta
   - **Rule:** Use at most 3–4 wash colors per diagram so color encodes subsystem boundaries instead of creating a rainbow.

## 2. Typography & Language Rules

- **Headings:** Bold slightly hand-lettered dark ink display sans or clean editorial serif (`#231F1B`), often underlined or backed by a soft pastel marker swipe.
- **Body & boxes:** Clean legible hand-printed humanist sans-serif for Russian descriptions + crisp monospaced/typewriter style for code identifiers (`[WF]`, `[A]`, `SHA-256`, `allowed_paths`, `attempt.json`).
- **Quote every Russian string verbatim** inside `"..."` in the generation prompt.
- **Keep density readable:** At 3:2 landscape (`1.5K–2K`), target 2–4 major zones and short phrases (3–9 words per bullet/box). If a diagram needs >25 boxes, split into an overview sheet + companion detail sheet or interactive HTML page.
- **De-slop:** No hype words ("уникальный", "мощный", "бесшовный", "ключевой"), no invented stats, no "не X, а Y" slogans.

## 3. Prompting Recipe

### For Nano Banana 3 (`gemini-nano-banana-3` — Default; NB2.1 / NB2 / NBP fallback)
- Write natural prose paragraphs + explicit numbered spatial zones tailored to THIS topic (narrative cause-and-effect beats tag piles).
- If passing 1–2 style samples from `references/samples/`, explicitly name their role:
  `Use the attached image ONLY as a medium and palette reference (cream graph paper, black fineliner linework, soft pastel marker/watercolor washes). Design an original layout specifically for the zones described below — do not copy the reference's composition.`
- Specify aspect ratio (`Format: 3:2 landscape` for dense technical maps; `4:3` for balanced 2-column explainers; `16:9` for presentation slides).
- Request `"natural daylight flat-lay scan contrast, crisp legible Russian Cyrillic lettering, clean margins inside every hand-drawn box"`.
- **Nano Banana 3 production workflows (see `../visual-skills/references/nano-banana.md` & `layers-and-assets.md`):**
  - **Editable Cyrillic via Layered SVG (`task: "svg_layering"`):** Dual-reinforce in API config AND prompt (`"layered editorial diagram with editable vector text layers"`) so any rare Cyrillic typo can be fixed directly in `<text>` nodes without re-rolling the whole poster.
  - **Keep Clause on every iterative edit:** End every refinement prompt with an explicit lock (`"Keep the exact layout grid, margins, paper grain, lighting, and all unchanged boxes identical. Change nothing else."`) and repeat the exact wording across multi-turn edits.
  - **Two-image red-box markup for surgical fixes:** Pass the clean approved master + a copy with red circles/arrows pointing to the target box so edits land accurately without ink bleed; branch 1–2 hops from a sharp 1K/2K master and run `task: "upscale"` (no text prompt!) only as the final step.
  - **Transparent icon/vignette sprites (`background: "transparent"`):** Dual-reinforce `"isolated on a transparent background"` and ban backdrop words (`"white background"`, `"checkerboard"`, `"plinth"`). When computing tight sprite bounds, treat `alpha < 16` as empty to ignore faint edge-trace pixels.

### For Companion Interactive HTML Pages
- Mirror the exact same material palette (`#F5EFE0` / `#F7F3E8` paper, `#231F1B` ink, hairline rules `#C9BCA4`, semantic watercolor washes `#DCEBF3` / `#F8E9C1` / `#DFF0E1` / `#F6DFDA`).
- Avoid SaaS card bloat, dark/neon drift, ALL-CAPS eyebrows, and decorative `→` on buttons.
- Let users drill from Surface (map) → Mechanics (flows & boundaries) → Metal (files, limits, rejection codes).

## 4. Reject Checklist (Inspect Every Output Before Delivering)

Reject or refine if ANY of the following occurs:
- **Cloned layout:** The output copied a reference image's panel skeleton, hero prism, or decorative skyline instead of reflecting the new topic's structure.
- **Wrong sub-mode:** A strict engineering state-machine got cluttered with fantasy castles, or a flagship poster looks dry and cramped.
- **Garbled Cyrillic or corrupted code tokens:** Broken Russian letters, fake pseudo-words, or mutated constants (`Ed2SS19`, missing letters).
- **Invented facts:** Unrequested percentages, fake logos, or claimed capabilities not present in the brief.
- **Corporate vector or dark-mode drift:** Sterile glossy SaaS gradients, heavy drop shadows, neon glow, or muddy overcooked HDR contrast.
- **Color chaos:** Every box has a different loud color with no semantic grouping.
- **Missing honesty cue:** A planned or proposed architecture is presented as already live without a clear label.
