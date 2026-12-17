# Design and Publishing Catalog (`library/design/INDEX.md`)

<!-- catalog-map {"cluster":"design","hint_ru":"дизайн","hint_en":"slides PDF"} -->

Open only the preset and palette needed for the current document, then verify output against `pdf-craft-checklist.md`.

## A4 PDF Presets

| Preset | Best For | Visual Profile | File |
|---|---|---|---|
| Florilegium and Tufte | Academic reports, monographs, printed papers | Archival paper `#FAF6EE`, sage `#486052` botanical rose cover, `114 + 50 mm` margin notes, `EB Garamond` + `SC` + `Lato` | [presets/florilegium-tufte.md](presets/florilegium-tufte.md) |
| Engineering Sketchnote Atlas | Technical lab reports, explainers, architecture sheets | Graph paper `#F7F3E8`, fineliner ink `#231F1B`, pastel wash bands, Okabe-Ito plots, restrained `Caveat` callouts | [presets/engineering-sketchnote.md](presets/engineering-sketchnote.md) |
| Swiss Economist Report | Executive briefings, quantitative summaries | Matte offset `#F6F4F0`, `0px` corners, vermilion `#C1121F` masthead, KPI strip and lead chart on Page 1 | [presets/swiss-economist.md](presets/swiss-economist.md) |
| Dark 3B1B Quant Lab | Screen presentations, projector and tablet walkthroughs | Matte graphite `#14161B` (WCAG >= 4.5:1), sentence-case `Lato`, double-stroke blue and gold curves | [presets/dark-3b1b-quant.md](presets/dark-3b1b-quant.md) |
| Bookkit Ligne-Claire | Illustrated textbooks and long-form study guides | Warm paper `#FBF4E2`, `2.2px` ink frames, chapter color themes, automated layout checks | [presets/bookkit-ligne-claire.md](presets/bookkit-ligne-claire.md) |

## Palettes, Assets, Templates, and Standards

| Resource | Summary | File |
|---|---|---|
| Visual Story | Plan animated slide decks, keynotes and visual narratives. Lint a local deck offline. | [visual-story/INDEX.md](visual-story/INDEX.md) |
| Palette Registry | Comparison table and machine-readable YAML files for 8 light, dark, and chart palettes | [palettes/INDEX.md](palettes/INDEX.md) |
| Florilegium Rose Ornament (PDF) | Vector botanical vignette `17/rose` in `#486052` for LaTeX covers | [assets/florilegium-17-rose.pdf](assets/florilegium-17-rose.pdf) |
| Florilegium Rose Ornament (PNG) | 300 DPI transparent PNG for HTML-to-Chromium PDF covers | [assets/florilegium-17-rose.png](assets/florilegium-17-rose.png) |
| Multi-Theme SVG Module | Standalone stdlib Python `SvgDoc` + `THEMES` helper for Tufte, Economist, Dark 3B1B, and Sketchnote vector charts | [templates/svg_themes.py](templates/svg_themes.py) |
| PDF and Visual Craft Checklist | Static TTF rules (zero Type 3 fonts), offline KaTeX checks, pagination and chart hygiene | [pdf-craft-checklist.md](pdf-craft-checklist.md) |
| Visual Skills (Nano Banana 3 & GPT Image 2.6) | Vendored `smixs/visual-skills` (`45c37ec`, v1.2.0+): Nano Banana 3 native layers/editable SVG/hard masks, GPT Image 2.6, contrastive DNA lock, de-slop, slide & diagram patterns | [visual-skills/INDEX.md](visual-skills/INDEX.md) |
| Engineering Sketchnote | Hand-drawn ink-and-watercolor technical architecture posters + 9 curated style samples + Nano Banana 3 `svg_layering` / Keep Clause / red-box markup guide | [engineering-sketchnote/INDEX.md](engineering-sketchnote/INDEX.md) |
| Frontend Design Craft | Non-slop web UI craft, tactile spring physics, multi-variant prototyping, and headless visual audit checklist | [frontend-design-craft/INDEX.md](frontend-design-craft/INDEX.md) |
| ML CV Architect | 1-page BigTech / AI-lab ML Engineer CV architecture, evidence-first bullets, link verification, and A4 PDF typesetting | [ml-cv-architect/INDEX.md](ml-cv-architect/INDEX.md) |
| External Sources | Public GitHub repositories for typography, botanical ornaments, prose linting, and skill routers | [external-sources.md](external-sources.md) |
