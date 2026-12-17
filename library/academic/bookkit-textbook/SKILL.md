---
name: bookkit-textbook
description: Typeset an illustrated A4 textbook with Bookkit and check its mathematics, page layout and embedded fonts.
---

# `bookkit-textbook` v2 — Ligne-Claire Illustrated A4 PDF Textbook Publishing System

> **Lineage & Visual Standard:** Distilled from [`pulyavin/agentic-sdlc`](https://github.com/pulyavin/agentic-sdlc) («Методичка профессора Фортрана») and upgraded in `engine-v2/` for Russian/English STEM & mathematics textbooks with offline KaTeX, SymPy verification, and original procedural Ligne-Claire vector worlds.

Use this skill whenever building an illustrated PDF textbook, course handbook, lecture notes book, or technical study guide in `bookkit` style.

---

## 0. Mandatory Anti-Sterile-LaTeX Rule (NON-NEGOTIABLE)

**NEVER generate a flat, sterile `1px`-grey-border LaTeX clone!** Copying only the technical plumbing (`fontTools`, `pyphen`, `paginate.js`) while stripping away the book's visual warmth produces tasteless PDFs that fail the Bookkit v2 standard.

Every Bookkit v2 textbook MUST include **all 10 mandatory visual pillars**:
1. **Tactile Ligne-Claire Palette & Fonts:** Warm cream paper `#FBF4E2`, deep ink `#1D1815`, card cream `#FFFDF6`, `2.2px solid #1D1815` borders + crisp hard offset shadows (`1.4–2.2mm`), 6 distinct saturated chapter accents (`amber #E69300` Ch.1, `coral #FB8371` Ch.2, `blue #3C8AE7` Ch.3, `green #4DB956` Ch.4, `teal #07A4A4` Ch.5, `purple #A169DA` Ch.6) plus `sky #76CEF4` Frontmatter, `lime #99D352` Epilogue, and `yellow #F6C443` Cover & TOC highlights. Real SIL OFL static `.ttf` fonts: **Dela Gothic One**, **Rubik (400–900)**, **PT Serif**, **Balsamiq Sans**, **Caveat**, **JetBrains Mono**, **Comfortaa**, plus offline **KaTeX**.
2. **Original Domain-Specific Procedural Vector Guides (`art/cast.py`):** 4 original Ligne-Claire vector characters (NEVER copy third-party characters!) — `vector` (**Профессор Вектор**), `owl` (**Сова-Аксиома**), `fox` (**Лис-Практик**), and `bot` (**Робот-Вычислитель**, short badge `ВЫЧИСЛИТЕЛЬ`, chest plate `Py>`, legacy alias `sympy -> bot`) — drawn in 4 views: full standing poses, circular medallion portraits (`120×120`), peeking-over-top-edge poses with gripping paws/hands, and tiny standing header sprites.
3. **Full-Bleed Illustrated Cover (`page 1`):** Top coral/pink ribbon with 5 tilted outlined pill badges, warm golden-ochre field, tilted cream course plaque, huge white-outlined `Dela Gothic One` title + tilted pink/coral banner + `Caveat` subtitle, original full-bleed vector landscape with all guides, and teal bottom metadata bar.
4. **Illustrated Frontmatter:** «Как читать» page with tilted lead-in pill + **peeking character holding a tilted checkmark board**, comic dialogue exchange + star-burst «Формальности» callout + Do/Don't cards, **Illustrated TOC («Что внутри»)** with tilted yellow plaque, colored chapter circles, vector star, reading times, dotted leaders & **auto-resolved exact PDF page numbers**, and **«Герои книги» Cast Intro** page with circular portraits & speech bubbles.
5. **Full-Page Illustrated Chapter Openers (`210 × 297 mm`):** 100% full-bleed themed room/world scenes (window, wall clock, wooden shelf with labeled topic jars, themed apparatus, tiled floor, guides, stacked `#FBF4E2` paper-cutout title bands at top-left, central-thesis speech bubble pointing to the guide, bottom-left white-outlined `ГЛАВА N` chevron).
6. **Alive Page Chrome on Every Body Page:** Full-bleed `7.2mm` top colored chapter ribbon, uppercase `Rubik` running header with colored chapter pill + dashed rule + **perched mini character sprite** standing right on the dashed line, **dynamic-height full-bleed scenic bottom footer worlds** (`s: 34mm / m: 48mm / l: 64mm`, varied props & guide pairs per page, growing taller on short/ending pages so no page looks dead!), and alternating recto/verso white-outlined chevron page badges.
7. **Expressive Editorial Vocabulary:** Tilted colored lead-in stickers (`!!Слово!!`), colored chevron `H2` section numbers (`1.1`, `2.1`), vertical accent-bar `H3` headings, comic speech bubbles (`::: speech`), side-floated portrait bubbles (`::: side-speech`) & character spots (`::: spot`) with wrapping prose, and Do/Don't comparison cards (`:::: dodont`).
8. **Thick-Ink Semantic Math Cards:** `2.2px` ink borders + hard offset shadows on `definition`, `theorem`, `lemma`, `proof` (with boxed QED), `example` (with green `Ответ` pill), `algorithm` (numbered colored circles linked by a vertical dashed line), `exercises`, and `warning` («Ловушка на экзамене» with a **peeking character gripping the top-right border**!).
9. **Dark SymPy / Code Verification Monitor Cards (`::: monitor`):** Charcoal `#26221F` bezel with 3 traffic-light dots, `SymPy · Проверено` badge, and syntax-highlighted `JetBrains Mono` snippets (with `pre code { background: none; border: none; }` so inline code styles NEVER leak onto dark monitors!).
10. **Thick-Ink Ligne-Claire Procedural Math Diagrams (`figures.py`):** Custom pure-vector SVGs (`MathCanvas`) styled in the exact `#1D1815` (`2px` ink) + `#FFFDF6` cream card + book accent palette — never pasted raw matplotlib plots and never raster AI slop.

---

## 1. Deterministic Pipeline Contract

```
book.yml + chapters/*.md + figures.py (pure-vector SVGs) + verify_math.py (SymPy)
  ├─► Math protection (indent-preserving $$...$$ & $...$ isolation; short bracketed math in .math-punct, long in .math-lead/.math-trail)
  ├─► markdown-it-py + v2 container plugins + auto per-chapter theorem/lemma/definition numbering (`build/numbering-map.json` + `#dest-{thm|lem|def}-X.Y`) + <ol start="N"> counter-reset + Pygments dark-monitor highlighting
  ├─► Build-time hyphenation (pyphen ru_RU/en_US, min_word=7, left=3, right=3 -> U+00AD; skip speech/code/math/lead-in)
  ├─► Restore KaTeX spans + inline vector SVGs + pre-generate perch/footer world pools + stealth clickable TOC (<a class="toc-link" href="#dest-...">)
  ├─► Slice variable fonts into cached static .ttf (fonts.py) + offline KaTeX + styles.css
  ├─► Headless Playwright Chromium + explicit A4 paginate.js (210×297 mm .page):
  │     - KaTeX render + table-cell relation `.base` grouping (0 breaks after `<`/`=`/`≤`) + host-font-preserving `.math-lead`/`.math-trail` fusion (0 orphan '(' or asymmetric `(` vs `)` in `<th>`/`<strong>`/`<em>`)
  │     - full-bleed cover & chapter openers (with semantic sr-only <h1> for full PDF outline)
  │     - dynamic s/m/l scenic footers + alternating chevron badges
  │     - orphan-heading + intro-colon keep-with-next guard, KaTeX-safe split-card & mid-`<ol>`/`<ul>` continuations
  │       (preserves `start` & `counter-reset: item/step`, splits cards/lists when >= 30% free height would remain,
  │       anti-answer-only-tail on BOTH `.answer-box` AND `.exercises` `Ответы:`, min-head/tail guards), & smart table pagination
  │       (tables <= 7 body rows stay whole; larger tables clone <thead>, lock column widths & require >= 2 rows/side)
  │     - automatic in-place TOC page-number resolution + unique #dest-<key> anchors (sections + numbered boxes)
  │     - remove #source from DOM post-pagination (0 duplicate SVG IDs!)
  ├─► page.pdf(prefer_css_page_size=True, print_background=True, outline=True, tagged=True)
  ├─► Strip invisible U+00AD glyphs from PDF streams (pdftext.py) for clean search/copy
  └─► Automated DOM + PDF Layout Gate (layout_gate.py: 12 hard 0-tolerance gates incl. `code_inv_calls=0` & pypdf TOC /Link verification + `mid_chapter_low_fill` reporting) + SymPy check + 150 DPI PNG audit
```

### Worker build and inspection

Resolve both [the design template](references/design-system-template.md) and [the layout checks](references/layout-gate-contract.md) from this guide's directory. From any working directory use `catalog show bookkit-textbook --resource references/design-system-template.md` or `catalog show bookkit-textbook --resource references/layout-gate-contract.md`.

Use the worker's private, digest-checked `bookkit-build` and `bookkit-layout-gate` bindings to the v2 engine. Without the engine, local fonts, KaTeX, Chromium, Python environment and Poppler, stop before building. Never fetch dependencies or include a draft in the catalog.

Build in a writable project copy with reviewed local inputs. Check its math independently with SymPy. The build consumes a project directory and writes a PDF, previews and `build/book.html`. Check that HTML and the corresponding PDF together. Review `build/layout-gate-report.json` and the rendered pages before delivery. Do not execute a project-supplied script just because it is present.

---

## 2. Chromium 0-Type-3 Font & Apple-PDF Safety Rules (Battle-Tested!)

Every rule below prevents a real production defect encountered in Chromium/Skia PDF rendering:

1. **Static `.ttf` Slicing (`fonts.py`):** Headless Chromium prints variable `.ttf` fonts (`fvar`) as coarse Type 3 glyph paths. Always slice every required weight (`Rubik 400–900`, `JetBrainsMono 400–700`, `Caveat 500–700`, `Comfortaa 700`) via `fontTools.varLib.instancer` and set unique PostScript names (`nameID=6` -> `{family}-W{weight}`).
2. **NEVER Use `-webkit-text-stroke` in Chromium Print CSS:** Skia converts stroked glyphs into **Type 3 fonts** even on static `.ttf` files! For white cartoon cover headlines with thick ink outlines, use a crisp 8-direction solid `text-shadow` ring (`-2px -2px 0 var(--ink), ..., 4.2px 4.2px 0 var(--ink)`) — visually identical and **100% CID TrueType (0 Type 3)**.
3. **NEVER Let SVG `<text>` Fall Back to System `DejaVuSans`:** Missing math/symbol glyphs (`∀ ∇ ∩ ∈ τ π δ λ ᵀ ≪ → ★ ✓ ✕`) trigger `DejaVuSans Type 3` fallback!
   - Route `∀ ∇ ∩ ∈ Δ ≪ →` explicitly into `<tspan font-family="KaTeX_Main" font-weight="400">`.
   - Route `τ π δ λ` explicitly into `<tspan font-family="KaTeX_Math" font-style="italic" font-weight="400">`.
   - Render `ᵀ` as `<tspan font-size="70%" baseline-shift="super">T</tspan>`.
   - Draw UI icons (`★`, `∀` badge, `✓`, `✕`) as pure vector `<path>` / `<polygon>` shapes.
4. **Zero `<mask>`, Zero `<filter>`, Zero Transparent Gradients:** Chromium rasterizes transparent gradients and masks at 72 dpi with soft masks that tear in Apple Preview/iOS/Telegram. Fade scenic footers into `#FBF4E2` using **opaque stepped hex bands** computed via `mix(PAPER, sky, t)`.
5. **Remove `#source` After Pagination & Avoid Fragile `url(#...)` Clips:** Call `source.remove()` at the end of `paginate.js` so Chromium never resolves duplicate SVG IDs into hidden staging nodes.
6. **Preserve KaTeX, Tables & Character Readability:**
   - When appending `(продолжение)` to split card headers in `paginate.js`, use `titleEl.append(" (продолжение)")` — NEVER overwrite `.textContent` (which flattens KaTeX `<annotation>` into raw LaTeX leaks!).
   - When horizontally flipping a character containing text (like **Робот-Вычислитель**'s `Py>` chest plate), counter-flip its `<text>` group with `scale(-1 1)` so text is NEVER mirrored backwards!
   - **Smart Table, Card & List Pagination (`paginate.js` + `styles.css`):** NEVER split a table with `<= 7` body rows (unless taller than a full page); move it whole to the next page. For larger tables, lock column widths via `<colgroup>`, clone `<thead>` onto the continuation page, and enforce `>= 2` body rows before the break AND `>= 2` body rows on the continuation (zero 1-row orphan table tails!). For splittable `.math-card`s (`example`, `proof`, `exercises`, `algorithm` — including 1-child `<ol>` cards) and top-level `<ol>`/`<ul>` lists, split cleanly at `<li>` boundaries (preserving `start` and `counter-reset: item/step`, hiding `.kind-algorithm ol::before` on single-step tails) whenever `>= 30%` free height (including pull-back projection) would otherwise be left empty, while enforcing real `.cont-mark` measurement, keep-with-next on intro paragraphs ending in `:`, anti-answer-only-tail on BOTH `.answer-box` AND `.kind-exercises` (`Ответ:`/`Ответы:`), and meaningful head (`>= 18mm` & `>= 2` units or `>= 28mm`) / tail guards.
   - **Auto-Numbering of Theorems, Lemmas & Definitions (`build.py` + `paginate.js`):** Inside numbered chapters (`kind: "chapter"` with numeric `number`), `build.py` automatically numbers `::: definition`, `::: lemma`, and `::: theorem` per chapter (`Определение <ch>.<k> · <Заголовок>`, `Лемма <ch>.<k> · <Заголовок>`, `Теорема <ch>.<k> · <Заголовок>`, or `<Тип> <ch>.<k>` without title; detects and never duplicates explicit author numbers; skips frontmatter/epilogue), assigns `#dest-{def|lem|thm}-<ch>.<k>` anchors, and emits `build/numbering-map.json` enriched with resolved PDF page numbers.
   - **KaTeX Punctuation, Host-Font Bracket Symmetry & Table Relation Grouping (`build.py` + `paginate.js` + `styles.css`):** Chromium ignores Unicode Word Joiner (`U+2060`) at inline `.katex` boundaries. Keep short bracketed inline math (`<= 26` chars with trailing punct, `<= 18` chars lead-only) native inside `.math-punct` (`white-space: nowrap`) so `(` and `)` never enter `.katex`; for longer wrappable inline math tagged `.math-lead`/`.math-trail`, copy the host element's exact computed `fontFamily`/`fontWeight`/`fontStyle`/`fontSize`/`letterSpacing` onto `.math-glue-prose` before fusing into KaTeX's first/last `.base` (guaranteeing 0 asymmetric thin `(` vs bold `)` inside `<th>`/`<strong>`/`<em>` and 0 orphan brackets). Inside `<td>`/`<th>`, split `.katex-html > .base` at top-level `,`/`;` (`parenDepth === 0`) and fuse comparison/equality relations (`= < > ≤ ≥ ≠ …`) with short RHS operands so formulas like `g_i(\hat x) < 0, h_j(\hat x) = 0` break cleanly after commas instead of after `<`, while keeping `formula_overflow=0`. Use opaque rounded `<rect>` halos (`halo=True` in `MathCanvas.label`) instead of SVG `<text stroke>` (which risks Type 3 outlines).
   - **Stealth Clickable PDF TOC (`build.py` + `paginate.js` + `styles.css`):** Wrap active `.toc-1`/`.toc-2` entries in `<a class="toc-link" href="#dest-...">` with `color: inherit; text-decoration: none;`, assign unique `id="dest-..."` onto placed pages/headings inside `#book` (after `#source` removal), and verify every `/Link` annotation resolves to its printed `.toc-pg` via `pypdf` in `layout_gate.py`.
   - **Cyrillic Uppercase Diacritic Headroom (`Й`/`Ё` in `Rubik`, `styles.css` + `layout_gate.py`):** In `Rubik`, uppercase `Й` (`uni0419`, `yMax=903–920`, breve starts at `741` UPM) and `Ё` (`uni0401`, `yMax=924–945`) rise well above the `700` UPM cap-height; pairing `line-height: 1` with `overflow: hidden` clips the entire breve/dieresis at `~732` UPM. Always give `.rh` `line-height >= 1.4` + vertical padding on `.rh-text`, keep `line-height >= 1.12–1.25` on uppercase plaques/badges/pills, and enforce `rhText.clientHeight >= fontSize * 1.28` in `layout_gate.py`.

---

## 3. Mandatory Verification & Visual Audit Checklist

Never ship a Bookkit v2 PDF until **ALL 4 gates pass**:
1. **SymPy Math Verification (`verify_math.py`):** 100% PASS (`0` assertion errors across every worked example, derivative, Hessian, ODE, boundary condition, and exercise answer).
2. **Automated DOM + PDF Layout Gate (`layout_gate.py`):** Exit `0` with all **12 hard zero-tolerance gates** equal to `0` (`overlaps=0`, `orphan_headings=0`, `katex_err=0`, `clipped_svg=0`, `overflow_blocks=0`, `formula_overflow=0`, `type3_fonts=0`, `colon_orphans=0`, `broken_ol=0`, `awkward_splits=0`, `code_inv_calls=0`, and `toc_links` 100% verified with `err=0`) plus inspect `mid_chapter_low_fill` (`< 60%` default threshold) for any mid-chapter fill regressions (see [layout-gate-contract.md](references/layout-gate-contract.md)).
3. **`pdffonts` Audit:** Every embedded font reports `CID TrueType` / `TrueType`, `emb=yes`, `sub=yes`, **0 Type 3**.
4. **Mandatory Side-by-Side 150 DPI PNG Visual Audit:** Render all pages via `pdftoppm -png -r 150` and visually inspect via `read_file`:
   - Cover (headline contrast, stickers, character proportions, footer bar)
   - Frontmatter (peeking board hands gripping border, TOC real page numbers & leaders, Cast portraits)
   - Full-Page Chapter Openers (cutout title bands, shelf jar labels, thesis bubble tail pointing to guide, `ГЛАВА N` chevron)
   - Body Spreads (tilted lead-ins, dark monitors with NO cream inline-code bleed, Do/Don't bullet padding, SVG label spacing, non-mirrored sprites, varied scenic footers)

See [design-system-template.md](references/design-system-template.md) for the complete `book.yml` schema, tokens, and v2 Markdown container syntax.
