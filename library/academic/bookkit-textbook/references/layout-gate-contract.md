# Automated DOM + PDF Layout Gate Contract (`engine-v2/layout_gate.py`)

Every Bookkit v2 textbook build MUST pass `engine-v2/layout_gate.py` with exit code `0` and write `build/layout-gate-report.json`.

## Hard Zero-Tolerance Gates
| Metric | Required Value | What Is Measured in Real Chromium DOM / PDF |
|---|---|---|
| `overlaps` | `0` | Sibling flow-block collisions, body vs `.p-head`/`.p-foot` collisions, AND intra-SVG `<text>`-to-`<text>` label collisions inside every `figure.math-figure`. |
| `orphan_headings` | `0` | Any `h1`–`h4` / `.page-hero-title` stranded as the last block on a page (prevented by look-ahead + pull-back guard in `paginate.js`). |
| `katex_err` | `0` | Any `.katex-error` element OR raw unrendered LaTeX delimiters/commands (`$$`, `\frac`, `\int`, `\nabla`, `\partial`, `\sum`, `\mathbb`) in prose (also catches flattened split-card titles!). |
| `clipped_svg` | `0` | `#source` still present in DOM post-pagination, duplicate SVG `id` attributes across pages, or zero-size / right-overflowing math SVGs. |
| `overflow_blocks` | `0` | Dark monitors or running headers overflowing their container width OR `.rh-text` clipped vertically (`clientHeight < fontSize * 1.28`, protecting uppercase Cyrillic `Й`/`Ё` diacritics); 1-row orphan split tables (`split-head`/`split-tail` with `< 2` body rows); unresolved TOC page placeholders (`00` / `??`); or blank pages. |
| `formula_overflow` | `0` | Every `.katex-display` (including inner `.katex-html > .base` & `scrollWidth`), inline `.katex`, `table`, `td`, `th`, `.tb-box`, `.callout`, and `.callout-box` strictly inside its parent container (`right <= parent.right + 1.5px` and `left >= parent.left - 1.5px`), plus `0` orphan punctuation-only paragraphs after display math. |
| `type3_fonts` | `0` | Parsed directly from `pdffonts <output.pdf>`: strictly `0` Type 3 fonts (every font embedded as static `CID TrueType` / `TrueType`, `emb=yes`, `sub=yes`). |
| `colon_orphans` | `0` | Any introductory paragraph/item ending in `:` stranded at the bottom of a page or `.split-head` card while its dependent display math/table/list jumps to the next page. |
| `broken_ol` | `0` | Any `<ol>` (outside `.kind-algorithm`) missing `.book-ol` styling (e.g., shattered by unindented display math or unstyled `<ol start="N">`). |
| `awkward_splits` | `0` | Any answer-only `.split-tail` card (`.answer-box` OR `.kind-exercises` paragraph starting with `Ответ:`/`Ответы:` orphaned alone on continuation) or tiny `.split-head` card (`< 14mm` body height). |
| `code_inv_calls` | `0` | Any forbidden explicit matrix-inversion call `.inv(` inside embedded code blocks / dark SymPy monitors (`<pre>`), enforcing the SLAU / `LUsolve` discipline across every printed code sample. |
| `toc_links` (`err`) | `0` errors (`>= 35` links for full books) | Verified directly on the compiled PDF via `pypdf`: every TOC entry has a native `/Subtype /Link` annotation whose resolved destination page matches the printed `.toc-pg` page number. |

## Advisory Page-Balance Telemetry
| Metric | Default Threshold | What Is Reported in `layout-gate-report.json` & stdout |
|---|---|---|
| `mid_chapter_low_fill` | `< 60%` (`--low-fill-threshold`) | Lists every non-final body page of a numbered chapter (`midChapter: true`, `fullBleed: false`) whose `fillPct` falls below threshold (`mid_chapter_low_fill_count`, `mid_chapter_low_fill: [{page, chapter, fillPct}]`). Advisory by default (so legitimate indivisible full-width figures never cause false CI breaks); pass `--strict-low-fill` to enforce as a hard fail. |

## Rapid Triage When a Gate Fails
1. **`type3_fonts > 0`:** Run `pdffonts <book.pdf>`.
   - If `DelaGothicOne` / `Rubik` shows Type 3 → remove any CSS `-webkit-text-stroke` and replace with layered solid `text-shadow` outline rings.
   - If `DejaVuSans` shows Type 3 → locate the unrouted Unicode math/icon glyph inside SVG `<text>` or UI badges and route it to `KaTeX_Main`/`KaTeX_Math` `<tspan>` or draw as a pure vector `<path>`.
2. **`overlaps > 0` (intra-SVG label collision):** Reposition colliding title badges or axis/point labels in `figures.py` (or enable `halo=True` opaque rounded badge behind labels), regenerate SVGs, rebuild.
3. **`katex_err > 0` on split card `(продолжение)`:** Ensure `paginate.js` uses `titleEl.append(" (продолжение)")` rather than overwriting `titleEl.textContent`.
4. **`formula_overflow > 0` on display math or tables:** Split wide equations with `\begin{aligned}...\end{aligned}`; ensure table cells allow wrapping (`overflow-wrap: break-word`) and never force `white-space: nowrap` on wide formula columns; attach trailing punctuation directly inside `$$...$$` rather than on a separate line.
5. **`colon_orphans > 0` or `broken_ol > 0`:** Keep display math indented inside Markdown list items (3 spaces) so `extract_math` preserves list nesting; verify `isKeepWithNext` covers the dependent block class.
6. **`code_inv_calls > 0`:** Replace explicit matrix inversions (`.inv()`) inside every `::: monitor` or fenced code block with linear system solves (`A.LUsolve(b)`).
7. **`mid_chapter_low_fill > 0`:** Check whether a tall `.math-card` or `<ol>`/`<ul>` following a short block refused to split; verify `data-splittable="true"` and that `paginate.js`'s list/card splitting wasn't blocked by an overly tall indivisible child (or reposition an adjacent indivisible figure).
8. **`toc_links` errors > 0:** Ensure `#source` is removed before `page.pdf()`, every TOC target assigns a unique `id="dest-<key>"` on its final placed element in `#book`, and pulled-back orphan headings strip `id` before re-placement.
9. **Mandatory Visual Audit After Exit 0:** Even with all 12 hard gates at `0`, visually inspect 150 DPI rendered PNGs via `read_file` to catch subtle aesthetic glitches (mirrored sprites, inline-code bleed inside dark monitors, path-over-text SVG crossings, tight label margins, split-table header alignment, bracket font symmetry in `<th>`/`<strong>`, sparse page balance).
