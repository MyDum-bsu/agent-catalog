# Preset: Florilegium and Tufte Monograph

Best for academic reports, statistical monographs, and printed papers where typography carries the page without heavy boxes.

## Visual Layout

- Cover uses a single sage-green botanical vignette (`../assets/florilegium-17-rose.png` or `.pdf`) in the top-right corner; interior pages stay clean and typographic.
- Asymmetric A4 grid (`210 x 297 mm`, top/bottom `18 mm`, inner `18 mm`, outer `16 mm`): main prose column `114 mm` (~65 characters per line), gutter `10 mm`, right margin-note rail `50 mm`.
- Keep margin notes (`aside.sidenote`) indivisible (`break-inside: avoid`) and use left alignment inside the `114 mm` column to prevent justification rivers.
- Span summary tables (`booktabs`, no vertical rules, `1.2pt` top/bottom lines) and multi-panel figures across the full `174 mm` measure.

## Color Tokens

| Role | Hex | Usage |
|---|---|---|
| Archival paper | `#FAF6EE` | Full-bleed `@page` background |
| Table and code fill | `#F2ECE0` | Subtle tonal panel without drop shadows |
| Primary ink | `#1E1915` | Body text and primary table rules |
| Secondary ink | `#5E5449` | Running headers, captions, sidenotes |
| Botanical accent | `#486052` | Cover rose, section numbers, selected-row marker |
| Primary data curve | `#1E4B7A` | Observed series and primary model line |
| Alert and rejected accent | `#A64632` | Bounds and rejected alternatives |
| Hairline rules | `#D5CBB8` | `0.5pt` header rules and interior row dividers |
| Selected row wash | `#EEF2EE` | Soft tint on winner table row |

## Typography (Static TTF Only)

- Headings, prose, and small caps: `EB Garamond` (`EBGaramond12-Regular.ttf`, `Italic`, `Bold`, `EBGaramondSC12-Regular.ttf` for small caps in headers, `EBGaramond08-Regular.ttf` for `8.5pt` sidenotes).
- Chromium PDF note: `EB Garamond` lacks a static `700 italic` `.ttf`. Map `PTSerif-BoldItalic.ttf` to `font-weight: 700; font-style: italic` under `EB Garamond` so Skia does not fall back to Type 3 fonts.
- Chart labels and micro-tags: `Lato` (`Regular`, `Bold`).
- Code and numeric columns: `JetBrains Mono` (`tabular-nums`, ligatures disabled).
- Math: offline KaTeX (HTML to Chromium) or `STIX Math` / `Latin Modern Math` (LuaLaTeX).
- Charts (`../templates/svg_themes.py`, `tufte` theme): frameless range-frame axes with `1.4px` strokes and direct curve labels.
